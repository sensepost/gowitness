package imagehash

import (
	"math"
	"testing"
)

// toGray divides the red and green channels by 257 (mapping the 16-bit RGBA
// range onto 0-255) but blue by 256, so a uniform gray input does not come
// back as that gray value even though the coefficients sum to 1.0.
func TestToGrayUniformGray(t *testing.T) {
	// 512/257 == 1 while 512/256 == 2, so the blue divisor is observable.
	gray := toGray(512, 512, 512)
	if math.Abs(gray-1.0) > 1e-9 {
		t.Fatalf("toGray(512,512,512) = %v, want ~1.0", gray)
	}
}
