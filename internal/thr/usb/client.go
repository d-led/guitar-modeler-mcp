// Package usb speaks the THR-II's USB-MIDI SysEx protocol: it activates the
// amp's control interface with the symbol table's CRC-32 key, uploads a
// .thrl6p patch dump, and selects one of the five user settings.
package usb

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/d-led/guitar-modeler-mcp/internal/thr"
)

// Transport is the MIDI transport underneath the protocol. The CoreMIDI
// implementation lives in transport_darwin.go; tests supply a fake.
type Transport interface {
	Send(msg []byte) error
	Receive(ctx context.Context) ([]byte, error)
	Close() error
}

// Protocol errors returned when the amp rejects a command.
var (
	ErrNotAck   = errors.New("the THR answered not-acknowledge")
	ErrWrongKey = errors.New("the THR rejected the symbol-table activation key")
)

const (
	symbolDownloadTimeout = 2 * time.Second
	requestWrite          = 0
	requestRead           = 1
	activationHeaderID    = 0x01
	activationKeyID       = 0x02
	symbolTableRequestID  = 0x03
)

// knownMagicKeys are the activation keys for firmware whose symbol table is
// not available from THR Remote's cache.
var knownMagicKeys = map[uint32]uint32{
	0x01300063: 0x686FBEEB,
	0x0131006B: 0x9809EB24,
	0x01400061: 0x7986615C,
	0x01420067: 0xDD54CD72,
	0x01430062: 0xDD54CD72,
	0x01440061: 0xDD54CD72,
	0x01500062: 0xDD54CD72,
}

// Client drives one THR-II over a Transport.
type Client struct {
	tr               Transport
	symbolTableCache func() ([]byte, error)
	model            byte
	requestCounter   byte
	firmware         uint32
	imageVersion     string
	sym              *SymbolTable
	magicKey         uint32
	activated        bool
}

// NewClient wraps a transport.
func NewClient(tr Transport) *Client {
	return &Client{tr: tr, symbolTableCache: cachedSymbolTable}
}

// Open connects to the named MIDI endpoint (empty picks the USB THR endpoint)
// and activates the protocol.
func Open(ctx context.Context, name string) (*Client, error) {
	tr, err := openTransport(name)
	if err != nil {
		return nil, err
	}
	c := NewClient(tr)
	if err := c.Activate(ctx); err != nil {
		_ = tr.Close()
		return nil, err
	}
	return c, nil
}

// Close releases the transport.
func (c *Client) Close() error { return c.tr.Close() }

// Status is what the client learned during activation.
type Status struct {
	Firmware     string `json:"firmware"`
	FirmwareCode string `json:"firmware_code"`
	Symbols      int    `json:"symbols"`
	MagicKey     string `json:"magic_key"`
	Activated    bool   `json:"activated"`
}

// Status returns the firmware and symbol-table facts from the handshake.
func (c *Client) Status() Status {
	fw := c.imageVersion
	if fw == "" {
		fw = fmt.Sprintf("0x%08X", c.firmware)
	}
	symbols := 0
	if c.sym != nil {
		symbols = c.sym.Count()
	}
	return Status{
		Firmware:     fw,
		FirmwareCode: fmt.Sprintf("0x%08X", c.firmware),
		Symbols:      symbols,
		MagicKey:     fmt.Sprintf("0x%08X", c.magicKey),
		Activated:    c.activated,
	}
}

// Activate performs the identity exchange, firmware queries, magic-key
// activation and symbol-table download. It is safe to call more than once.
func (c *Client) Activate(ctx context.Context) error {
	if c.activated {
		return nil
	}
	if err := c.identify(ctx); err != nil {
		return err
	}
	fw, err := c.queryFirmware(ctx, requestWrite)
	if err != nil {
		return err
	}
	c.firmware = fw

	key, sym, err := c.activationKey(fw)
	if err != nil {
		return err
	}
	c.magicKey = key
	c.sym = sym

	if err := c.sendActivation(ctx); err != nil {
		return err
	}
	if _, err := c.queryFirmware(ctx, requestRead); err != nil {
		return err
	}
	if c.sym == nil {
		if raw, err := c.symbolTableBytes(ctx); err == nil {
			if parsed, parseErr := ParseSymbolTable(raw); parseErr == nil {
				c.sym = parsed
				c.magicKey = MagicKey(raw)
			}
		}
	}
	c.activated = true
	return nil
}

// identify sends the universal inquiry and waits for both replies: the
// identity reply carrying the model byte and the image-version reply.
func (c *Client) identify(ctx context.Context) error {
	if err := c.tr.Send(identityRequest); err != nil {
		return fmt.Errorf("send identity request: %w", err)
	}
	var gotModel, gotImage bool
	for !gotModel || !gotImage {
		msg, err := c.tr.Receive(ctx)
		if err != nil {
			return fmt.Errorf("wait for identity reply: %w", err)
		}
		if model, ok := identityModel(msg); ok {
			c.model = model
			gotModel = true
		}
		if isImageVersionReply(msg) {
			c.noteIdentity(msg)
			gotImage = true
		}
	}
	return nil
}

var (
	identityReplyPrefix = []byte{0xf0, 0x7e, 0x7f, 0x06, 0x02}
	imageReplyPrefix    = []byte{0xf0, 0x00, 0x01, 0x0c, 0x24}
)

// identityModel extracts the model byte from the THR's universal identity
// reply (0x00 for THR10II, 0x02 for THR30II).
func identityModel(msg []byte) (byte, bool) {
	if len(msg) < 12 || !bytes.HasPrefix(msg, identityReplyPrefix) {
		return 0, false
	}
	return msg[10], true
}

func isImageVersionReply(msg []byte) bool {
	return len(msg) >= 10 && bytes.HasPrefix(msg, imageReplyPrefix) &&
		msg[6] == 0x7e && msg[7] == 0x7f && msg[8] == 0x06 && msg[9] == 0x02
}

// activationKey uses THR Remote's cached symbol table (whose CRC-32 is the
// magic key), falling back to a key known for the firmware.
func (c *Client) activationKey(fw uint32) (uint32, *SymbolTable, error) {
	if raw, err := c.cachedSymbols(); err == nil {
		if sym, parseErr := ParseSymbolTable(raw); parseErr == nil {
			return MagicKey(raw), sym, nil
		}
	}
	if key, ok := knownMagicKeys[fw]; ok {
		return key, nil, nil
	}
	return 0, nil, fmt.Errorf("no symbol table or known activation key for firmware 0x%08X", fw)
}

func (c *Client) cachedSymbols() ([]byte, error) {
	if c.symbolTableCache != nil {
		return c.symbolTableCache()
	}
	return cachedSymbolTable()
}

func (c *Client) queryFirmware(ctx context.Context, request byte) (uint32, error) {
	frame := encodeFrame(c.model, familyQuery, request, 0, 0, headPayload(0x01, 0))
	if err := c.tr.Send(frame); err != nil {
		return 0, fmt.Errorf("send firmware query: %w", err)
	}
	for {
		f, err := c.receiveFrame(ctx)
		if err != nil {
			return 0, fmt.Errorf("wait for firmware answer: %w", err)
		}
		if v, ok := firmwareCode(f.payload); ok && v != 0 {
			return v, nil
		}
	}
}

// receiveFrame returns the next THR frame, recording identity replies on the
// way and skipping non-frame SysEx.
func (c *Client) receiveFrame(ctx context.Context) (inFrame, error) {
	for {
		msg, err := c.tr.Receive(ctx)
		if err != nil {
			return inFrame{}, err
		}
		c.noteIdentity(msg)
		if f, ok := parseFrame(msg); ok {
			return f, nil
		}
	}
}

// symbolTableBytes downloads the symbol table; if the device sends a partial
// dump (a known firmware defect), it falls back to the copy THR Remote caches.
func (c *Client) symbolTableBytes(ctx context.Context) ([]byte, error) {
	sub, cancel := context.WithTimeout(ctx, symbolDownloadTimeout)
	defer cancel()
	raw, err := c.downloadSymbolTable(sub)
	if err == nil {
		return raw, nil
	}
	cached, cacheErr := c.cachedSymbols()
	if cacheErr == nil {
		return cached, nil
	}
	return nil, err
}

func (c *Client) downloadSymbolTable(ctx context.Context) ([]byte, error) {
	frame := encodeFrame(c.model, familyCommand, requestWrite, symbolTableRequestID, 0, headPayload(0x03, 0))
	if err := c.tr.Send(frame); err != nil {
		return nil, fmt.Errorf("send symbol-table request: %w", err)
	}
	var dump tableDump
	for {
		f, err := c.receiveFrame(ctx)
		if err != nil {
			return nil, fmt.Errorf("wait for symbol table: %w", err)
		}
		done, err := dump.add(f)
		if err != nil {
			return nil, err
		}
		if done {
			return dump.bytes(), nil
		}
	}
}

// tableDump reassembles the multi-frame symbol-table download.
type tableDump struct {
	buf   []byte
	total int
	next  byte
}

func (d *tableDump) add(f inFrame) (done bool, err error) {
	if len(f.payload) < 8 || binary.LittleEndian.Uint32(f.payload[0:4]) != 0x01 {
		return false, nil
	}
	if d.total == 0 {
		return d.start(f)
	}
	if f.index != d.next {
		return false, nil
	}
	d.buf = append(d.buf, f.payload...)
	d.next++
	return len(d.buf) >= d.total, nil
}

func (d *tableDump) start(f inFrame) (bool, error) {
	if f.index != 0 {
		return false, nil
	}
	total := int(binary.LittleEndian.Uint32(f.payload[4:8]))
	if total <= 8 || total > 1<<20 {
		return false, fmt.Errorf("symbol table length %d out of range", total)
	}
	d.total = total
	d.next = 1
	d.buf = append(d.buf, f.payload[8:]...)
	return len(d.buf) >= d.total, nil
}

func (d *tableDump) bytes() []byte { return d.buf[:d.total] }

func (c *Client) sendActivation(ctx context.Context) error {
	header := encodeFrame(c.model, familyCommand, requestWrite, activationHeaderID, 0, headPayload(0x04, 4))
	body := encodeFrame(c.model, familyCommand, requestWrite, activationKeyID, 0, rawWord(c.magicKey))
	if err := c.tr.Send(header); err != nil {
		return fmt.Errorf("send activation header: %w", err)
	}
	if err := c.tr.Send(body); err != nil {
		return fmt.Errorf("send activation key: %w", err)
	}
	if err := c.waitConfirmation(ctx); err != nil {
		return fmt.Errorf("activate: %w", err)
	}
	return nil
}

// SelectUserSetting recalls one of the amp's five user memories (1..5).
func (c *Client) SelectUserSetting(ctx context.Context, setting int) error {
	if setting < 1 || setting > 5 {
		return fmt.Errorf("user setting must be 1..5, got %d", setting)
	}
	if err := c.Activate(ctx); err != nil {
		return err
	}
	payload := wordPayload(0x0e, 4, uint32(setting-1))
	frame := encodeFrame(c.model, familyCommand, requestRead, c.nextRequest(), 0, payload)
	if err := c.tr.Send(frame); err != nil {
		return fmt.Errorf("send select-setting: %w", err)
	}
	if err := c.waitConfirmation(ctx); err != nil {
		return fmt.Errorf("select setting %d: %w", setting, err)
	}
	return nil
}

// UploadPatch sends a .thrl6p to the amp. slot 0 writes the active settings;
// slots 1..5 overwrite that user memory. See thr.EnginePreset.
func (c *Client) UploadPatch(ctx context.Context, ep thr.EnginePreset, slot int) error {
	target, err := patchSlot(slot)
	if err != nil {
		return err
	}
	if err := c.Activate(ctx); err != nil {
		return err
	}
	if c.sym == nil {
		return errors.New("THR symbol table is unavailable; cannot build the patch dump")
	}
	dump, err := BuildPatchDump(ep, c.sym)
	if err != nil {
		return err
	}
	for _, frame := range patchUploadFrames(dump, target, c.model) {
		if err := c.tr.Send(frame); err != nil {
			return fmt.Errorf("send patch frame: %w", err)
		}
	}
	if err := c.waitConfirmation(ctx); err != nil {
		return fmt.Errorf("upload patch: %w", err)
	}
	return nil
}

func patchSlot(slot int) (uint32, error) {
	switch {
	case slot == 0:
		return 0xffffffff, nil
	case slot >= 1 && slot <= 5:
		return uint32(slot - 1), nil
	default:
		return 0, fmt.Errorf("slot must be 0 (active settings) or 1..5 (user memory), got %d", slot)
	}
}

// waitConfirmation waits for the amp's ack (or a user-setting report, which is
// how it confirms a recalled/uploaded preset).
func (c *Client) waitConfirmation(ctx context.Context) error {
	for {
		f, err := c.receiveFrame(ctx)
		if err != nil {
			return err
		}
		handled, err := confirmation(f.payload)
		if err != nil {
			return err
		}
		if handled {
			return nil
		}
	}
}

// confirmation interprets one frame's payload as an ack, nack or setting
// report; handled is false for unrelated frames.
func confirmation(payload []byte) (handled bool, err error) {
	if len(payload) < 4 {
		return false, nil
	}
	switch binary.LittleEndian.Uint32(payload[0:4]) {
	case 0x01:
		return answerConfirmation(payload)
	case 0x02:
		return true, nil
	default:
		return false, nil
	}
}

func answerConfirmation(payload []byte) (bool, error) {
	v, ok := answerValue(payload)
	if !ok {
		return false, nil
	}
	switch v {
	case 0:
		return true, nil
	case notAck:
		return true, ErrNotAck
	case wrongKeyNack:
		return true, ErrWrongKey
	default:
		return true, fmt.Errorf("unexpected THR answer 0x%08x", v)
	}
}

// noteIdentity records the human-readable version in the Line 6 identity
// reply ("L6ImageVersion:1.5.0.0.b").
func (c *Client) noteIdentity(msg []byte) {
	if !strings.Contains(string(msg), "L6ImageVersion:") {
		return
	}
	rest := string(msg)
	idx := strings.Index(rest, "L6ImageVersion:")
	rest = rest[idx+len("L6ImageVersion:"):]
	if end := strings.IndexByte(rest, 0); end >= 0 {
		rest = rest[:end]
	}
	c.imageVersion = strings.TrimSpace(rest)
}

func (c *Client) nextRequest() byte {
	v := c.requestCounter
	c.requestCounter = (v + 1) & 0x7f
	return v
}
