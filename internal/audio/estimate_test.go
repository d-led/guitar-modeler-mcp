package audio

import (
	"context"
	"errors"
	"testing"
)

func TestEstimateWorkGrowsWithDuration(t *testing.T) {
	short := EstimateWork(signalAt(testRate, sine(220, 0.5, testRate)), Provenance{}, DefaultConfig)
	long := EstimateWork(signalAt(testRate, sine(220, 4, testRate)), Provenance{}, DefaultConfig)

	if short.EstimatedSeconds <= 0 {
		t.Fatalf("short estimate = %.3f s, want positive", short.EstimatedSeconds)
	}
	if long.EstimatedSeconds <= short.EstimatedSeconds {
		t.Fatalf("long estimate %.3f s is not above short estimate %.3f s", long.EstimatedSeconds, short.EstimatedSeconds)
	}
	if long.PitchFrames <= short.PitchFrames {
		t.Fatalf("long frames %d is not above short frames %d", long.PitchFrames, short.PitchFrames)
	}
	if long.DurationSeconds <= short.DurationSeconds {
		t.Fatalf("durations %.2f and %.2f are not increasing", short.DurationSeconds, long.DurationSeconds)
	}
}

func TestEstimateWorkIsZeroWithoutASignal(t *testing.T) {
	work := EstimateWork(Signal{}, Provenance{}, DefaultConfig)
	if work.EstimatedSeconds != 0 {
		t.Fatalf("estimate = %.3f s, want zero without samples", work.EstimatedSeconds)
	}
}

func TestAnalyzeFileRefusesOverBudget(t *testing.T) {
	path := writeTestWAV(t, sine(220, 2, testRate))
	_, err := AnalyzeFile(context.Background(), path, Provenance{}, FileOptions{MaxEstimatedSeconds: 0.001})

	var refused *EstimateError
	if !errors.As(err, &refused) {
		t.Fatalf("error = %v, want an *EstimateError", err)
	}
	if refused.Work.EstimatedSeconds <= refused.Budget {
		t.Fatalf("estimate %.3f s is not above the budget %.3f s", refused.Work.EstimatedSeconds, refused.Budget)
	}
}

func TestAnalyzeFileRunsWithinBudget(t *testing.T) {
	path := writeTestWAV(t, sine(220, 1, testRate))
	if _, err := AnalyzeFile(context.Background(), path, Provenance{}, FileOptions{MaxEstimatedSeconds: DefaultMaxEstimatedSeconds}); err != nil {
		t.Fatalf("analyze file: %v", err)
	}
}

func TestAnalyzeHonoursCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := Analyze(ctx, signalAt(testRate, sine(220, 1, testRate)), Provenance{}, DefaultConfig)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}
