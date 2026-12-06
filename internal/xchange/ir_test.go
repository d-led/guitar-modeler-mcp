package xchange

import "testing"

func TestPositionIsTheDialFraction(t *testing.T) {
	// given a knob stored halfway up a linear 0..50 scale
	param := Param{
		Unit: UnitRaw, Value: 25,
		Raw: RawValue{Value: 25, Min: 0, Max: 50, Curve: CurveLinear},
	}

	// then its position is the middle of the dial
	position, ok := param.Position()
	if !ok || position != 0.5 {
		t.Fatalf("Position() = %v, %v; want 0.5, true", position, ok)
	}
}

func TestPositionIsClampedToTheDial(t *testing.T) {
	// given a stored value beyond the knob's own scale
	param := Param{
		Unit: UnitRaw, Value: 80,
		Raw: RawValue{Value: 80, Min: 0, Max: 50, Curve: CurveLinear},
	}

	// then the position stops at the end of the dial
	if position, ok := param.Position(); !ok || position != 1 {
		t.Fatalf("Position() = %v, %v; want 1, true", position, ok)
	}
}

func TestPositionIsRefusedForATaperedScale(t *testing.T) {
	// given a knob on a taper whose exponent the IR does not carry
	param := Param{
		Unit: UnitRaw, Value: 25,
		Raw: RawValue{Value: 25, Min: 0, Max: 50, Curve: CurveAudio},
	}

	// then no honest position can be reported
	if position, ok := param.Position(); ok {
		t.Fatalf("Position() = %v, want no position for a tapered scale", position)
	}
}
