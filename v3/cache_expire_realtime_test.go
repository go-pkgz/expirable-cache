//go:build !go1.25

package cache

import "testing"

func withTestClock(t *testing.T, run func(*testing.T)) {
	run(t)
}
