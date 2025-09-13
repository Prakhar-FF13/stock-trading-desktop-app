package main

// MapRange maps a value from one range [srcMin, srcMax] to another [dstMin, dstMax].
// If invert is true, the result is flipped within the destination range.
func MapRange(value, srcMin, srcMax, dstMin, dstMax float64, invert bool) float64 {
	if srcMax == srcMin {
		// avoid division by zero: map everything to middle of destination range
		return (dstMin + dstMax) / 2.0
	}

	// Normalize to 0..1
	t := (value - srcMin) / (srcMax - srcMin)

	if invert {
		t = 1.0 - t
	}

	// Scale to destination range
	return dstMin + t*(dstMax-dstMin)
}
