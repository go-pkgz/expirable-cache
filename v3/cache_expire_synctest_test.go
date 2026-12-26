//go:build go1.25

package cache

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
)

func withTestClock(t *testing.T, run func(*testing.T)) {
	synctest.Test(t, run)
}

func TestCacheAtExpiration(t *testing.T) {
	withTestClock(t, func(t *testing.T) {
		lc := NewCache[string, string]().WithTTL(testTTL)
		start := time.Now()
		lc.Add("key", "value")
		exp, ok := lc.GetExpiration("key")
		assert.True(t, ok)

		<-time.After(time.Until(exp))
		assert.Equal(t, testTTL, time.Since(start))
		lc.DeleteExpired()
		_, ok = lc.Get("key")
		assert.True(t, ok, "the entry expires only after its expiration time")
		unchanged, _ := lc.GetExpiration("key")
		assert.Equal(t, exp, unchanged, "not extended by DeleteExpired or Get")
	})
}
