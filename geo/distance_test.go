package geo

import (
	"math"
	"testing"
)

func TestDistance(t *testing.T) {
	if got := Distance(0, 0, 0, 0); got != 0 {
		t.Errorf("distance to the same point = %v, want 0", got)
	}
	// One degree along a meridian is 1/360 of the circumference.
	if got, want := Distance(0, 0, 0, 1), 2*math.Pi*R/360; !(math.Abs(got-want) < 1e-6) {
		t.Errorf("one degree of latitude = %v m, want %v m", got, want)
	}
	const lngA, latA, lngB, latB = 116.405285, 39.904989, 121.472644, 31.231706
	forward := Distance(lngA, latA, lngB, latB)
	reverse := Distance(lngB, latB, lngA, latA)
	if !(forward > 0 && math.Abs(forward-reverse) < 1e-6) {
		t.Errorf("asymmetric or invalid distances: forward %v, reverse %v", forward, reverse)
	}
	if got := DistanceI[int64](116405285, 39904989, 121472644, 31231706); got != int64(forward) {
		t.Errorf("distance from integer microdegrees = %d, want %d", got, int64(forward))
	}
}

func TestBDToGCJ(t *testing.T) {
	// The BD-09 inputs were obtained by applying the forward transform to the GCJ-02 points.
	for _, tc := range []struct{ bdLat, bdLng, gcjLat, gcjLng float64 }{
		{0.006, 0.0065, 0, 0},
		{39.90634158, 116.41038292, 39.9, 116.404},
	} {
		lat, lng := BDToGCJ(tc.bdLat, tc.bdLng)
		if !(math.Abs(lat-tc.gcjLat) < 2e-6 && math.Abs(lng-tc.gcjLng) < 2e-6) {
			t.Errorf("BDToGCJ(%f, %f) = (%f, %f), want (%f, %f)", tc.bdLat, tc.bdLng, lat, lng, tc.gcjLat, tc.gcjLng)
		}
	}
}
