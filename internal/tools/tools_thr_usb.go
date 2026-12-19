package tools

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/d-led/guitar-modeler-mcp/internal/mcp"
	"github.com/d-led/guitar-modeler-mcp/internal/thr"
	"github.com/d-led/guitar-modeler-mcp/internal/thr/usb"
)

const thrUSBTimeout = 15 * time.Second

func (r *Registrar) registerThrUSBTool(s *mcp.Server) {
	s.Register(mcp.Tool{
		Name:        "thr_usb",
		Description: "Control a connected THR-II over USB-MIDI (CoreMIDI): upload or recall a .thrl6p; ask first and set confirm:true. macOS/cgo.",
		InputSchema: objectSchema(map[string]any{
			"command":     stringSchema("status, upload or select."),
			"preset_file": stringSchema("Path to the .thrl6p file (for upload)."),
			"slot":        numberSchema("Upload target: 0 = active settings (default), 1..5 = user memory."),
			"setting":     numberSchema("User memory to recall (1..5, for select)."),
			"device":      stringSchema("Optional CoreMIDI endpoint name; default picks the USB THR endpoint."),
			"confirm":     boolSchema("Set true only after the user has confirmed live USB control."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.thrUSB(args)
		},
	})
}

// thrUSBRequest is a validated call, parsed before the MIDI device is opened.
type thrUSBRequest struct {
	command string
	ep      thr.EnginePreset
	setting int
	slot    int
	path    string
}

func (r *Registrar) thrUSB(args map[string]any) (string, error) {
	if !argBool(args, "confirm", false) {
		return "", fmt.Errorf("live USB control can change the device: ask the user first (USB-connected THR-II, THR Remote disconnected), then call again with confirm: true")
	}
	req, err := parseThrUSBRequest(args)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), thrUSBTimeout)
	defer cancel()
	client, err := usb.Open(ctx, argString(args, "device"))
	if err != nil {
		return "", err
	}
	defer func() { _ = client.Close() }()
	return runThrUSB(ctx, client, req)
}

func parseThrUSBRequest(args map[string]any) (thrUSBRequest, error) {
	req := thrUSBRequest{command: strings.ToLower(strings.TrimSpace(argString(args, "command")))}
	switch req.command {
	case "status":
		return req, nil
	case "select":
		return parseThrUSBSelect(args, req)
	case "upload":
		return parseThrUSBUpload(args, req)
	default:
		return req, fmt.Errorf("unknown command %q (status, upload or select)", req.command)
	}
}

func parseThrUSBSelect(args map[string]any, req thrUSBRequest) (thrUSBRequest, error) {
	req.setting = argInt(args, "setting", 0)
	if req.setting < 1 || req.setting > 5 {
		return req, fmt.Errorf("setting must be 1..5, got %d", req.setting)
	}
	return req, nil
}

func parseThrUSBUpload(args map[string]any, req thrUSBRequest) (thrUSBRequest, error) {
	req.path = argString(args, "preset_file")
	if req.path == "" {
		return req, fmt.Errorf("preset_file is required for upload")
	}
	req.slot = argInt(args, "slot", 0)
	if req.slot < 0 || req.slot > 5 {
		return req, fmt.Errorf("slot must be 0 (active settings) or 1..5 (user memory), got %d", req.slot)
	}
	ep, err := readEnginePreset(req.path)
	if err != nil {
		return req, err
	}
	req.ep = ep
	return req, nil
}

func readEnginePreset(path string) (thr.EnginePreset, error) {
	data, err := os.ReadFile(path) // #nosec G304 -- the caller names the preset file
	if err != nil {
		return thr.EnginePreset{}, err
	}
	return thr.UnmarshalThrl6pEngine(data)
}

func runThrUSB(ctx context.Context, client *usb.Client, req thrUSBRequest) (string, error) {
	switch req.command {
	case "status":
		return marshal(map[string]any{"command": "status", "status": client.Status()})
	case "select":
		if err := client.SelectUserSetting(ctx, req.setting); err != nil {
			return "", err
		}
		return marshal(map[string]any{"command": "select", "setting": req.setting, "status": client.Status()})
	default: // upload
		if err := client.UploadPatch(ctx, req.ep, req.slot); err != nil {
			return "", err
		}
		return marshal(map[string]any{
			"command":     "upload",
			"preset_file": req.path,
			"name":        req.ep.Name,
			"slot":        req.slot,
			"status":      client.Status(),
		})
	}
}
