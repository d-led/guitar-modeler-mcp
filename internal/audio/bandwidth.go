package audio

// bandwidthFloorDB is how far below the strongest band the spectrum must still
// carry signal to count as content rather than as the floor. It matches the
// floor the pickup fit uses: under it a band says nothing about the source.
const bandwidthFloorDB = 60

// bandwidthSmoothingBins is the moving average over which the top edge is
// read, so one stray bin cannot stretch the reported bandwidth.
const bandwidthSmoothingBins = 9

// EstimateUsableBandwidth returns the highest frequency the recording still
// carries, in Hz: the topmost point of the smoothed spectrum that sits within
// bandwidthFloorDB of the strongest band.
//
// It answers whether a high-band measurement has content under it, and it
// separates a full-band capture from a band-limited one: a 44.1 kHz file that
// a lossy codec capped stops near 16 kHz, while a direct recording reaches the
// sample rate's own limit. It is a measurement, not a verdict — a dark cabinet
// and a codec both end early, and only the shape of the edge tells them apart.
func EstimateUsableBandwidth(spectrum Spectrum) Measurement {
	if spectrum.empty() {
		return Measurement{}
	}
	envelope := spectrum.smoothedDB(bandwidthSmoothingBins)
	limit := float64(spectrum.SampleRate) / 2
	frequency, ok := lastAtLeastFrequency(envelope, spectrum.BinHz, limit, -bandwidthFloorDB)
	if !ok {
		return Measurement{}
	}
	return Measured(frequency, 1)
}
