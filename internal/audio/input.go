package audio

import (
	"fmt"
	"strings"
)

// InputKind is how a sample was captured. It decides what the analysis may
// claim: pitch and pickup position need a single instrument, so a band mix
// yields tone, dynamics and effects only.
type InputKind string

const (
	// InputUnknown is a caller that did not say; it is analysed as a single
	// instrument, the stricter case.
	InputUnknown InputKind = ""
	InputDI      InputKind = "di"
	InputAmp     InputKind = "amp"
	InputMic     InputKind = "mic"
	// InputMix is a full band mix. Pitch, pickup and instrument class are
	// skipped because no single f0 or pickup comb exists in it.
	InputMix InputKind = "mix"
)

// Monophonic reports whether the input can carry pitch and pickup analysis.
func (k InputKind) Monophonic() bool { return k != InputMix }

// Valid reports whether the kind is one this package understands, including
// the empty kind for a caller that did not say.
func (k InputKind) Valid() bool {
	switch k {
	case InputUnknown, InputDI, InputAmp, InputMic, InputMix:
		return true
	}
	return false
}

// ParseInputKind parses a user-supplied capture kind, case-insensitively.
func ParseInputKind(value string) (InputKind, error) {
	kind := InputKind(strings.ToLower(strings.TrimSpace(value)))
	if !kind.Valid() {
		return InputUnknown, fmt.Errorf("audio: unknown input kind %q (use di, amp, mic or mix)", value)
	}
	return kind, nil
}
