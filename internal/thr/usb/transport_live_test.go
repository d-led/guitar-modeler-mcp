//go:build darwin && cgo

package usb

import (
	"bytes"
	"context"
	"os"
	"testing"
	"time"
)

// TestLiveTHRIdentity checks the CoreMIDI transport against a connected THR-II
// without requiring its control interface to be free: the universal identity
// request is answered even while THR Remote holds the amp. Run it with
// THR_LIVE=1.
func TestLiveTHRIdentity(t *testing.T) {
	if os.Getenv("THR_LIVE") != "1" {
		t.Skip("set THR_LIVE=1 to probe a connected THR-II")
	}
	tr, err := openTransport("")
	if err != nil {
		t.Fatalf("openTransport: %v", err)
	}
	defer func() { _ = tr.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := tr.Send(identityRequest); err != nil {
		t.Fatalf("send identity request: %v", err)
	}
	for {
		msg, err := tr.Receive(ctx)
		if err != nil {
			t.Fatalf("no identity reply: %v", err)
		}
		if bytes.HasPrefix(msg, []byte{0xf0, 0x7e, 0x7f, 0x06, 0x02}) {
			t.Logf("identity reply: %x", msg)
			return
		}
	}
}
