//go:build darwin && cgo

package usb

/*
#cgo LDFLAGS: -framework CoreMIDI -framework CoreFoundation
#include <stdlib.h>
#include "midi_darwin.h"
*/
import "C"

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"unsafe"
)

type coreMIDITransport struct {
	id     int
	handle *C.thrMIDI

	msgs chan []byte
	done chan struct{}

	mu      sync.Mutex
	closed  bool
	pending []byte

	sendMu sync.Mutex
}

var (
	midiRegistryMu sync.Mutex
	midiRegistry   = make(map[int]*coreMIDITransport)
	nextMIDIID     atomic.Int64
)

// openTransport opens the named CoreMIDI endpoint; an empty name picks the
// USB THR endpoint rather than the Bluetooth LE advertisement.
func openTransport(name string) (Transport, error) {
	id := int(nextMIDIID.Add(1))
	t := &coreMIDITransport{
		id:   id,
		msgs: make(chan []byte, 128),
		done: make(chan struct{}),
	}
	midiRegistryMu.Lock()
	midiRegistry[id] = t
	midiRegistryMu.Unlock()

	wanted := C.CString(name)
	defer C.free(unsafe.Pointer(wanted))
	errbuf := make([]byte, 256)
	handle := C.thrMIDIOpen(C.int(id), wanted, (*C.char)(unsafe.Pointer(&errbuf[0])), C.size_t(len(errbuf)))
	if handle == nil {
		midiRegistryMu.Lock()
		delete(midiRegistry, id)
		midiRegistryMu.Unlock()
		msg := strings.TrimRight(string(errbuf), "\x00")
		if msg == "" {
			msg = "could not open the THR MIDI endpoints"
		}
		return nil, errors.New(msg)
	}
	t.handle = handle
	return t, nil
}

//export goMIDIReceive
func goMIDIReceive(id C.int, data unsafe.Pointer, n C.int) {
	midiRegistryMu.Lock()
	t := midiRegistry[int(id)]
	midiRegistryMu.Unlock()
	if t == nil || n <= 0 {
		return
	}
	t.onPacket(C.GoBytes(data, n))
}

// onPacket reassembles complete SysEx messages across CoreMIDI packets and
// callbacks, ignoring any non-SysEx bytes.
func (t *coreMIDITransport) onPacket(data []byte) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return
	}
	for _, b := range data {
		if b == sysexStart {
			t.pending = append(t.pending[:0], b)
			continue
		}
		if len(t.pending) == 0 {
			continue
		}
		t.pending = append(t.pending, b)
		if b != sysexEnd {
			continue
		}
		msg := append([]byte(nil), t.pending...)
		t.pending = t.pending[:0]
		select {
		case t.msgs <- msg:
		default:
		}
	}
}

func (t *coreMIDITransport) Send(msg []byte) error {
	if len(msg) == 0 {
		return errors.New("empty MIDI message")
	}
	if len(msg) > 256 {
		return fmt.Errorf("SysEx frame too long for one CoreMIDI packet (%d bytes)", len(msg))
	}
	t.sendMu.Lock()
	defer t.sendMu.Unlock()
	t.mu.Lock()
	handle, closed := t.handle, t.closed
	t.mu.Unlock()
	if closed || handle == nil {
		return errors.New("MIDI transport closed")
	}
	if rc := C.thrMIDISend(handle, (*C.uchar)(unsafe.Pointer(&msg[0])), C.int(len(msg))); rc != 0 {
		return fmt.Errorf("CoreMIDI send failed (status %d)", int(rc))
	}
	return nil
}

func (t *coreMIDITransport) Receive(ctx context.Context) ([]byte, error) {
	select {
	case msg := <-t.msgs:
		return msg, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-t.done:
		return nil, io.EOF
	}
}

func (t *coreMIDITransport) Close() error {
	midiRegistryMu.Lock()
	delete(midiRegistry, t.id)
	midiRegistryMu.Unlock()

	t.sendMu.Lock()
	defer t.sendMu.Unlock()
	t.mu.Lock()
	if t.closed {
		t.mu.Unlock()
		return nil
	}
	t.closed = true
	close(t.done)
	handle := t.handle
	t.handle = nil
	t.mu.Unlock()
	C.thrMIDIClose(handle)
	return nil
}
