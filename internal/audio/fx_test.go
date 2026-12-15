package audio

import (
	"context"
	"math"
	"math/rand/v2"
	"testing"
)

const testRate = 44100

func TestEstimateDelayFindsTheRepeatSpacing(t *testing.T) {
	signal := signalAt(testRate, echoSignal(testRate))

	delay, feedback, mix := EstimateDelay(signal)
	if !delay.Valid() {
		t.Fatal("a three-repeat signal must yield a delay")
	}
	if math.Abs(delay.Value-300) > 20 {
		t.Fatalf("delay = %.1f ms, want 300 ms within 20 ms", delay.Value)
	}
	if !feedback.Valid() {
		t.Fatal("feedback must be measurable from two repeats")
	}
	if feedback.Value < -12 || feedback.Value > -2 {
		t.Fatalf("feedback = %.1f dB, want about -6 dB", feedback.Value)
	}
	if !mix.Valid() {
		t.Fatal("the wet mix must be measurable from the first repeat")
	}
}

func TestEstimateDelayMeasuresFeedbackBetweenRepeats(t *testing.T) {
	// The first repeat arrives at half the dry level, then each repeat is a
	// quarter of the one before: a -6 dB wet mix and -12 dB feedback.
	delay, feedback, mix := EstimateDelay(signalAt(testRate, repeatingBursts(testRate, 0.3, 1, 0.5, 0.125, 0.03125)))

	if !delay.Valid() {
		t.Fatal("four decaying bursts must yield a delay")
	}
	if math.Abs(feedback.Value+12) > 1.5 {
		t.Fatalf("feedback = %.1f dB, want -12 dB between repeats", feedback.Value)
	}
	if math.Abs(mix.Value+6) > 1.5 {
		t.Fatalf("wet mix = %.1f dB, want -6 dB for the first repeat", mix.Value)
	}
}

func TestEstimateDelayFeedbackDoesNotDependOnTheWetMix(t *testing.T) {
	// The same -8 dB repeat-to-repeat drop, a -4 dB mix against a -8 dB mix.
	_, loud, _ := EstimateDelay(signalAt(testRate, repeatingBursts(testRate, 0.3, 1, 0.6, 0.24)))
	_, quiet, _ := EstimateDelay(signalAt(testRate, repeatingBursts(testRate, 0.3, 1, 0.4, 0.16)))

	if !loud.Valid() || !quiet.Valid() {
		t.Fatalf("loud = %+v quiet = %+v, want both measured", loud, quiet)
	}
	if math.Abs(loud.Value-quiet.Value) > 1 {
		t.Fatalf("feedback = %.1f dB and %.1f dB, want the same for the same repeat-to-repeat drop",
			loud.Value, quiet.Value)
	}
}

func TestEstimateDelayIgnoresRepeatsPlayedAtTheSameLevel(t *testing.T) {
	// Four plucks 300 ms apart. An onset autocorrelation calls this a 300 ms
	// delay; a phrase has no echo, so nothing is measured.
	delay, feedback, mix := EstimateDelay(signalAt(testRate, repeatingBursts(testRate, 0.3, 1, 1, 1, 1)))
	if delay.Valid() || feedback.Valid() || mix.Valid() {
		t.Fatalf("delay = %+v feedback = %+v mix = %+v, want unmeasured for played repeats", delay, feedback, mix)
	}
}

// repeatingBursts is one 150 ms harmonic burst per gain, spaced evenly.
func repeatingBursts(sampleRate int, spacingSeconds float64, gains ...float64) []float64 {
	burst := harmonicTone(220, 0.15, sampleRate, func(h int) float64 { return 1 / float64(h) })
	samples := make([]float64, int(spacingSeconds*float64(sampleRate)*(float64(len(gains))+1)))
	step := int(spacingSeconds * float64(sampleRate))
	for i, gain := range gains {
		addScaled(samples, burst, i*step, gain)
	}
	return samples
}

func TestEstimateDelayIsSilentOnASustainedNote(t *testing.T) {
	delay, feedback, mix := EstimateDelay(signalAt(testRate, sine(220, 1, testRate)))
	if delay.Valid() || feedback.Valid() || mix.Valid() {
		t.Fatalf("delay = %+v feedback = %+v mix = %+v, want unmeasured for a steady note", delay, feedback, mix)
	}
}

func TestEstimateDelayIsSilentOnASmoothDecay(t *testing.T) {
	delay, _, _ := EstimateDelay(signalAt(testRate, decayingSignal(testRate, 0.15)))
	if delay.Valid() {
		t.Fatalf("delay = %+v, want unmeasured for a smooth decay", delay)
	}
}

func TestEstimateReverbTailMeasuresTheDecay(t *testing.T) {
	const decay = 0.15
	rt60, drr := EstimateReverbTail(signalAt(testRate, reverbSignal(testRate, decay)))

	if !rt60.Valid() {
		t.Fatal("a decaying note must yield an RT60")
	}
	// For e^(-t/decay) the time to fall 60 dB is 60/8.686 * decay, 1.04 s here.
	want := 60 / 8.686 * decay
	if math.Abs(rt60.Value-want) > 0.3 {
		t.Fatalf("RT60 = %.2f s, want %.2f s within 0.3 s", rt60.Value, want)
	}
	if !drr.Valid() || drr.Value <= 0 {
		t.Fatalf("DRR = %+v, want a positive direct-to-reverb ratio", drr)
	}
}

func TestATailLongerThanTheTakeStillHasARate(t *testing.T) {
	// The sixty-decibel extrapolation needs a tail that spans fifteen decibels,
	// and a hall longer than the take never does. How fast it fell is still
	// measurable, and it is the number a room time would have come from:
	// 60 dB over 120 s is half a decibel a second.
	fx, err := fxFrom(context.Background(),
		signalAt(testRate, tailOutlivingTake(testRate, 8, 120)), 0)
	if err != nil {
		t.Fatal(err)
	}

	if fx.ReverbRT60S.Valid() {
		t.Fatalf("RT60 = %+v, want unmeasured for a tail the take ends in", fx.ReverbRT60S)
	}
	if !fx.TailDecayDBPerS.Valid() {
		t.Fatal("no tail decay, want the fall the refused RT60 could not be extrapolated from")
	}
	if math.Abs(fx.TailDecayDBPerS.Value-0.5) > 0.1 {
		t.Fatalf("tail decay = %.2f dB/s, want about 0.5 dB/s", fx.TailDecayDBPerS.Value)
	}
}

func TestAMeasuredRoomReadsTheSameRateAsItsRoomTime(t *testing.T) {
	// A room the fit accepts and the rate agree: sixty decibels over the room
	// time is the slope in dB per second.
	fx, err := fxFrom(context.Background(), signalAt(testRate, reverbSignal(testRate, 0.15)), 0)
	if err != nil {
		t.Fatal(err)
	}

	if !fx.ReverbRT60S.Valid() || !fx.TailDecayDBPerS.Valid() {
		t.Fatalf("RT60 = %+v tail decay = %+v, want both measured", fx.ReverbRT60S, fx.TailDecayDBPerS)
	}
	want := 60 / fx.ReverbRT60S.Value
	if math.Abs(fx.TailDecayDBPerS.Value-want) > 0.1*want {
		t.Fatalf("tail decay = %.1f dB/s, want %.1f dB/s from RT60 %.2f s",
			fx.TailDecayDBPerS.Value, want, fx.ReverbRT60S.Value)
	}
}

func TestADryTakeHasNoTailToRate(t *testing.T) {
	fx, err := fxFrom(context.Background(), signalAt(testRate, dryNoteThenFloor(testRate)), 0)
	if err != nil {
		t.Fatal(err)
	}

	if fx.TailDecayDBPerS.Valid() {
		t.Fatalf("tail decay = %+v, want unmeasured: the take stops dead onto its floor", fx.TailDecayDBPerS)
	}
}

func TestEstimateReverbTailFindsATailBeforeTheLoudestPoint(t *testing.T) {
	// A quiet note with room behind it, then the riff: the only exposed tail sits
	// before the loudest point, and it is still the room.
	quiet := reverbSignal(testRate, 0.15)
	loud := make([]float64, testRate*2)
	for i := range loud {
		loud[i] = 2 * math.Sin(2*math.Pi*110*float64(i)/float64(testRate))
	}
	rt60, _ := EstimateReverbTail(signalAt(testRate, append(quiet, loud...)))

	if !rt60.Valid() {
		t.Fatal("no RT60, want the quiet opening's tail measured")
	}
	want := 60 / 8.686 * 0.15
	if math.Abs(rt60.Value-want) > 0.3 {
		t.Fatalf("RT60 = %.2f s, want %.2f s within 0.3 s", rt60.Value, want)
	}
}

func TestEstimateReverbTailIsSilentOnASustainedNote(t *testing.T) {
	rt60, drr := EstimateReverbTail(signalAt(testRate, sine(440, 1, testRate)))
	if rt60.Valid() || drr.Valid() {
		t.Fatalf("RT60 = %+v DRR = %+v, want unmeasured for a steady note", rt60, drr)
	}
}

func TestEstimateReverbTailIgnoresASmoothStringDecay(t *testing.T) {
	rt60, _ := EstimateReverbTail(signalAt(testRate, decayingSignal(testRate, 0.3)))
	if rt60.Valid() {
		t.Fatalf("RT60 = %+v, want unmeasured without a note-off", rt60)
	}
}

func TestEstimateReverbTailIgnoresEchoRepeats(t *testing.T) {
	// Repeats are discrete events, not a diffuse tail: a delay must not be read
	// as a reverb, and a reverb must not be read from a delay.
	rt60, drr := EstimateReverbTail(signalAt(testRate, echoSignal(testRate)))
	if rt60.Valid() || drr.Valid() {
		t.Fatalf("RT60 = %+v DRR = %+v, want unmeasured for repeats", rt60, drr)
	}
}

func TestEstimateSustainSeparatesDecayFromSustain(t *testing.T) {
	decaying := EstimateSustain(signalAt(testRate, decayingSignal(testRate, 0.3)))
	if !decaying.Valid() {
		t.Fatal("a decaying note must yield a sustain ratio")
	}
	if decaying.Value < 0.1 || decaying.Value > 0.4 {
		t.Fatalf("sustain ratio = %.2f, want between 0.1 and 0.4", decaying.Value)
	}

	sustained := EstimateSustain(signalAt(testRate, sine(220, 1, testRate)))
	if !sustained.Valid() {
		t.Fatal("a steady note must yield a sustain ratio")
	}
	if math.Abs(sustained.Value-1) > 0.15 {
		t.Fatalf("sustain ratio = %.2f, want about 1", sustained.Value)
	}
}

// echoSignal is a 150 ms burst repeated at 300 ms and 600 ms with falling
// levels.
func echoSignal(sampleRate int) []float64 {
	burst := harmonicTone(220, 0.15, sampleRate, func(h int) float64 { return 1 / float64(h) })
	samples := make([]float64, sampleRate)
	addScaled(samples, burst, 0, 1)
	addScaled(samples, burst, int(0.3*float64(sampleRate)), 0.5)
	addScaled(samples, burst, int(0.6*float64(sampleRate)), 0.25)
	return samples
}

// reverbSignal is a 300 ms dry note that stops abruptly, leaving a quieter
// exponential tail.
func reverbSignal(sampleRate int, decaySeconds float64) []float64 {
	samples := make([]float64, sampleRate)
	for i := range samples {
		t := float64(i) / float64(sampleRate)
		level := 1.0
		if t > 0.3 {
			level = 0.25 * math.Exp(-(t-0.3)/decaySeconds)
		}
		samples[i] = level * math.Sin(2*math.Pi*440*t)
	}
	normalize(samples, 0.8)
	return samples
}

func TestEstimateReverbTailRefusesARecordingsFadeToSilence(t *testing.T) {
	// A phone recorder that fades the take out reaches exact digital silence,
	// and no room does. Fitting sixty decibels onto that fade reads the
	// recorder's gain ramp as a long hall.
	rt60, drr := EstimateReverbTail(signalAt(testRate, faderSignal(testRate)))
	if rt60.Valid() || drr.Valid() {
		t.Fatalf("RT60 = %+v DRR = %+v, want unmeasured for a fade to silence", rt60, drr)
	}
}

// faderSignal is a 300 ms note that stops, then a two-second fade into exact
// zeros: what a recorder leaves at the end of a take.
func faderSignal(sampleRate int) []float64 {
	const noteSeconds, fadeSeconds = 0.3, 2.0
	noteEnd := int(noteSeconds * float64(sampleRate))
	fade := int(fadeSeconds * float64(sampleRate))
	silence := sampleRate / 10
	samples := make([]float64, noteEnd+fade+silence)
	for i := range samples {
		level := 1.0
		if i > noteEnd {
			remaining := float64(noteEnd+fade-i) / float64(fade)
			level = 0.3 * math.Max(0, remaining)
		}
		t := float64(i) / float64(sampleRate)
		samples[i] = level * math.Sin(2*math.Pi*220*t)
	}
	normalize(samples, 0.8)
	return samples
}

// decayingSignal is a tone that decays exponentially from its onset.
func decayingSignal(sampleRate int, decaySeconds float64) []float64 {
	samples := make([]float64, sampleRate)
	for i := range samples {
		t := float64(i) / float64(sampleRate)
		samples[i] = math.Exp(-t/decaySeconds) * math.Sin(2*math.Pi*220*t)
	}
	normalize(samples, 0.8)
	return samples
}

// addScaled adds source into destination at an offset with a gain.
func addScaled(destination, source []float64, offset int, gain float64) {
	for i, value := range source {
		if offset+i >= len(destination) {
			return
		}
		destination[offset+i] += gain * value
	}
}

func TestEstimateReverbTailFollowsAHandMuteNotOnlyAGate(t *testing.T) {
	// Nobody stops a chord in twenty milliseconds: a hand damps it over a tenth
	// of a second while the room already answers, and the tail behind that mute
	// is still the room.
	rt60, _ := EstimateReverbTail(signalAt(testRate, handMutedTail(testRate, 1.0)))

	if !rt60.Valid() {
		t.Fatal("no RT60, want the tail behind a mute that took a tenth of a second")
	}
	if math.Abs(rt60.Value-1.0) > 0.25 {
		t.Fatalf("RT60 = %.2f s, want about 1.0 s", rt60.Value)
	}
}

// handMutedTail is a note held for a second, damped over a tenth of a second
// and followed by a room of the given RT60.
func handMutedTail(sampleRate int, rt60 float64) []float64 {
	const noteSeconds, muteSeconds = 1.0, 0.1
	samples := make([]float64, int((noteSeconds+muteSeconds+1.5*rt60)*float64(sampleRate)))
	noteEnd := int(noteSeconds * float64(sampleRate))
	muteEnd := noteEnd + int(muteSeconds*float64(sampleRate))
	tau := rt60 / 6.907755
	for i := range samples {
		t := float64(i) / float64(sampleRate)
		level := 1.0
		switch {
		case i >= muteEnd:
			level = 0.25 * math.Exp(-float64(i-muteEnd)/float64(sampleRate)/tau)
		case i >= noteEnd:
			level = math.Pow(0.25, float64(i-noteEnd)/float64(muteEnd-noteEnd))
		}
		samples[i] = level * math.Sin(2*math.Pi*220*t)
	}
	normalize(samples, 0.8)
	return samples
}

func TestTheTailsPartialsAreTheNoteThatWasPlayed(t *testing.T) {
	// What a tail is made of tells a room from a hum or a howl: behind a two-note
	// chord the tail is those two frequencies, not one new source.
	fx, err := fxFrom(context.Background(), signalAt(testRate, twoToneTail(testRate)), 0)
	if err != nil {
		t.Fatal(err)
	}

	if len(fx.TailPartials) < 2 {
		t.Fatalf("tail partials = %+v, want the two frequencies still ringing", fx.TailPartials)
	}
	for _, want := range []float64{220, 330} {
		if !hasPartialNear(fx.TailPartials, want, 15) {
			t.Fatalf("tail partials = %+v, want one near %.0f Hz", fx.TailPartials, want)
		}
	}
	if hasPartialNear(fx.TailPartials, 660, 15) {
		t.Fatalf("tail partials = %+v, want no partial where the signal has none", fx.TailPartials)
	}
}

func TestADryTakeHasNoTailPartials(t *testing.T) {
	fx, err := fxFrom(context.Background(), signalAt(testRate, dryNoteThenFloor(testRate)), 0)
	if err != nil {
		t.Fatal(err)
	}

	if len(fx.TailPartials) != 0 {
		t.Fatalf("tail partials = %+v, want none: the take stops dead onto its floor", fx.TailPartials)
	}
}

// twoToneTail is two partials held for a second and a room behind them.
func twoToneTail(sampleRate int) []float64 {
	const noteSeconds, tailSeconds = 1.0, 2.0
	samples := make([]float64, int((noteSeconds+tailSeconds)*float64(sampleRate)))
	noteEnd := int(noteSeconds * float64(sampleRate))
	for i := range samples {
		t := float64(i) / float64(sampleRate)
		level := 1.0
		if i >= noteEnd {
			level = 0.25 * math.Exp(-float64(i-noteEnd)/float64(sampleRate)/0.1)
		}
		samples[i] = level * (math.Sin(2*math.Pi*220*t) + 0.5*math.Sin(2*math.Pi*330*t))
	}
	normalize(samples, 0.8)
	return samples
}

// hasPartialNear reports whether the partials hold one within the frequency.
func hasPartialNear(partials []TailPartial, hz, tolerance float64) bool {
	for _, partial := range partials {
		if math.Abs(partial.Hz-hz) <= tolerance {
			return true
		}
	}
	return false
}

// hissWithDips is what an idle amp leaves on a take: the recorder's own noise,
// with dips far sharper (in dB) than any note-off but 50 dB below a note.
func hissWithDips(sampleRate int, seconds float64) []float64 {
	samples := make([]float64, int(seconds*float64(sampleRate)))
	source := rand.New(rand.NewPCG(7, 9))
	dip := sampleRate / 5
	for i := range samples {
		level := 0.002
		if i/dip%2 == 1 {
			level = 0.00002
		}
		samples[i] = level * (2*source.Float64() - 1)
	}
	return samples
}

func TestEstimateReverbTailFitsTheStopAfterTheNoteNotTheNoise(t *testing.T) {
	// The lead-in hiss dips harder than the mute does, so a stop taken by drop
	// size alone is a dip in the noise and the note's own tail is never seen.
	// The stop to fit is the one a note fell from.
	note := reverbSignal(testRate, 0.15)
	rt60, _ := EstimateReverbTail(signalAt(testRate, append(hissWithDips(testRate, 4), note...)))

	if !rt60.Valid() {
		t.Fatal("no RT60, want the tail behind the note-off fitted")
	}
	want := 60 / 8.686 * 0.15
	if math.Abs(rt60.Value-want) > 0.3 {
		t.Fatalf("RT60 = %.2f s, want %.2f s within 0.3 s", rt60.Value, want)
	}
}

func TestEstimateReverbTailMeasuresATailThatMeetsTheNoiseFloor(t *testing.T) {
	// A real recording stops falling at its own noise floor, ~30 dB down, and
	// then the next note arrives. The tail still has to be measured.
	s := signalAt(testRate, tailIntoFloor(testRate, 0.4, 0.5, 0.03))
	rt60, drr := EstimateReverbTail(s)

	if !rt60.Valid() {
		t.Fatal("a tail that flattens at a noise floor must still yield an RT60")
	}
	if math.Abs(rt60.Value-0.5) > 0.2 {
		t.Fatalf("RT60 = %.2f s, want about 0.5 s", rt60.Value)
	}
	if !drr.Valid() {
		t.Fatalf("DRR = %+v, want a direct-to-tail ratio", drr)
	}
}

// tailIntoFloor is a note that stops dead, a tail at the rt60 slope, and a
// steady noise floor underneath both.
func tailIntoFloor(sampleRate int, noteSeconds, rt60, floorLevel float64) []float64 {
	length := int((noteSeconds + 2*rt60) * float64(sampleRate))
	samples := make([]float64, length)
	addScaled(samples, harmonicTone(220, noteSeconds, sampleRate, func(h int) float64 { return 1 / float64(h) }), 0, 1)

	start := int(noteSeconds * float64(sampleRate))
	tau := rt60 / 6.907755
	source := rand.New(rand.NewPCG(3, 5))
	for i := start; i < length; i++ {
		elapsed := float64(i-start) / float64(sampleRate)
		noise := (2*source.Float64() - 1) * floorLevel
		samples[i] += 0.3*math.Exp(-elapsed/tau)*(2*source.Float64()-1) + noise
	}
	return samples
}

func TestEstimateDelayNeedsTwoRepeatsNotOne(t *testing.T) {
	// One repeat is indistinguishable from a second player taking the next
	// note, so a two-event train is not an echo.
	delay, feedback, mix := EstimateDelay(signalAt(testRate, repeatingBursts(testRate, 0.3, 1, 0.5)))
	if delay.Valid() || feedback.Valid() || mix.Valid() {
		t.Fatalf("delay = %+v feedback = %+v mix = %+v for a single repeat, want unmeasured", delay, feedback, mix)
	}
}

// TestAnEchoUnderTheGateIsModulationNotAnEcho: two repeats forty milliseconds
// apart is a flutter, not an echo, and the corpus showed a clean single note
// reporting one - real plates and real strings beat, and a rippling envelope
// can be read as a train of events. The gate that keeps events apart has to
// hold for the spacing that is reported, not only for where the events peak.
func TestAnEchoUnderTheGateIsModulationNotAnEcho(t *testing.T) {
	samples := echoSignalAt(testRate, 0.15, 0.15, 0.15)

	delay, feedback, wet := EstimateDelay(signalAt(testRate, samples))
	if delay.Valid() || feedback.Valid() || wet.Valid() {
		t.Fatalf("a 40 ms echo reported delay %+v / %+v / %+v, want unmeasured",
			delay, feedback, wet)
	}
}

// echoSignalAt is echoSignal with the repeat spacing chosen.
func echoSignalAt(sampleRate int, gap1, gap2, spacing float64) []float64 {
	burst := harmonicTone(220, spacing, sampleRate, func(h int) float64 { return 1 / float64(h) })
	samples := make([]float64, sampleRate)
	addScaled(samples, burst, 0, 1)
	addScaled(samples, burst, int(gap1*float64(sampleRate)), 0.5)
	addScaled(samples, burst, int(gap2*float64(sampleRate)), 0.25)
	return samples
}

// TestADryNoteIsNotItsOwnEcho: a note's own harmonics space its spectrum like a
// comb, so the ripple search finds one on a single clean note - a 329 Hz tone
// reported 24.3 ms, which is eight times its own 3.03 ms harmonic period. A peak
// that sits on a multiple of that period is the note, not an echo.
func TestADryNoteIsNotItsOwnEcho(t *testing.T) {
	samples := harmonicTone(329.6, 2, testRate, func(h int) float64 { return 1 / float64(h*h) })

	if delay := EstimateDelayFromRipple(signalAt(testRate, samples), 329.6); delay.Valid() {
		t.Fatalf("a dry note reported a %.1f ms delay, want unmeasured", delay.Value)
	}
}

// TestAReportedDelayIsNeverUnderTheGate: the gate keeps events 50 ms apart, and
// the spacing that is reported has to clear the same bar - events are timed at
// their half-level crossings, which can pull the reported spacing back under the
// gate. A 33 ms "delay" on the corpus was a long note's beating.
func TestAReportedDelayIsNeverUnderTheGate(t *testing.T) {
	for _, spacing := range []float64{0.030, 0.040, 0.045} {
		delay, _, _ := EstimateDelay(signalAt(testRate, echoSignalAt(testRate, spacing, 2*spacing, spacing)))
		if delay.Valid() {
			t.Errorf("spacing %.0f ms reported a delay of %.1f ms, want unmeasured",
				spacing*1000, delay.Value)
		}
	}
	for _, spacing := range []float64{0.100, 0.200} {
		delay, _, _ := EstimateDelay(signalAt(testRate, echoSignalAt(testRate, spacing, 2*spacing, 0.05)))
		if !delay.Valid() {
			t.Errorf("spacing %.0f ms reported no delay, want it measured", spacing*1000)
			continue
		}
		if math.Abs(delay.Value-spacing*1000) > 0.1*spacing*1000 {
			t.Errorf("spacing %.0f ms reported %.1f ms", spacing*1000, delay.Value)
		}
	}
}
