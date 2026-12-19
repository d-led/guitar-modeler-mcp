//go:build !darwin || !cgo

package usb

import "errors"

func openTransport(string) (Transport, error) {
	return nil, errors.New("THR USB control requires macOS with CoreMIDI (cgo enabled)")
}
