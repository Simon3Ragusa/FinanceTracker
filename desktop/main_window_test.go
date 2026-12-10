//go:build !web

package main

import "testing"

func TestFitSize(t *testing.T) {
	for _, c := range []struct{ sw, sh, w, h, minW, minH int }{
		{0, 0, 1360, 860, 1100, 640},       // screen unknown: as before
		{1920, 1080, 1360, 860, 1100, 640}, // big screen: preferred size
		{1536, 864, 1360, 777, 1100, 640},  // 1920×1080 at 125%: lower, fits above the taskbar
		{1280, 720, 1152, 648, 1100, 640},  // 1920×1080 at 150%
		{1093, 614, 983, 552, 983, 552},    // very small: the minimum follows
	} {
		w, h, minW, minH := fitSize(c.sw, c.sh)
		if w != c.w || h != c.h || minW != c.minW || minH != c.minH {
			t.Errorf("fitSize(%d, %d) = %d×%d min %d×%d", c.sw, c.sh, w, h, minW, minH)
		}
	}
}
