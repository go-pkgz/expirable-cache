package cache

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testTTL = 100 * time.Millisecond

func waitForExpiry(t *testing.T, lc Cache[string, string], key string) {
	t.Helper()
	exp, ok := lc.GetExpiration(key)
	require.True(t, ok)
	for !time.Now().After(exp) {
		time.Sleep(time.Until(exp) + time.Nanosecond)
	}
}

func TestCacheWithDeleteExpired(t *testing.T) {
	withTestClock(t, func(t *testing.T) {
		var evicted []string
		lc := NewCache[string, string]().WithTTL(testTTL).WithOnEvicted(
			func(key string, value string) {
				evicted = append(evicted, key, value)
			})

		lc.Set("key1", "val1", 0)

		lc.DeleteExpired()
		assert.Equal(t, 1, lc.Len())

		v, ok := lc.Get("key1")
		assert.Equal(t, "val1", v)
		assert.True(t, ok)

		waitForExpiry(t, lc, "key1")
		lc.DeleteExpired()
		v, ok = lc.Get("key1")
		assert.False(t, ok)
		assert.Equal(t, "", v)

		assert.Equal(t, 0, lc.Len())
		assert.Equal(t, []string{"key1", "val1"}, evicted)

		lc.Set("key2", "val2", 0)
		assert.Equal(t, 1, lc.Len())

		lc.DeleteExpired()
		assert.Equal(t, 1, lc.Len())
		assert.Equal(t, []string{"key1", "val1"}, evicted)

		lc.Purge()
		assert.Equal(t, 0, lc.Len())
		assert.Equal(t, []string{"key1", "val1", "key2", "val2"}, evicted)
	})
}

func TestCacheExpired(t *testing.T) {
	withTestClock(t, func(t *testing.T) {
		lc := NewCache[string, string]().WithTTL(testTTL)

		lc.Set("key1", "val1", 0)
		assert.Equal(t, 1, lc.Len())

		v, ok := lc.Peek("key1")
		assert.Equal(t, "val1", v)
		assert.True(t, ok)

		v, ok = lc.Get("key1")
		assert.Equal(t, "val1", v)
		assert.True(t, ok)

		waitForExpiry(t, lc, "key1")
		assert.Equal(t, 1, lc.Len())

		v, ok = lc.Peek("key1")
		assert.Equal(t, "val1", v, "expired and marked as such, but value is available")
		assert.False(t, ok)

		v, ok = lc.Get("key1")
		assert.Equal(t, "val1", v, "expired and marked as such, but value is available")
		assert.False(t, ok)

		assert.Equal(t, Stats{Hits: 2, Misses: 2, Added: 1}, lc.Stat())
		assert.Empty(t, lc.Values())
	})
}

func TestCache_GetExpiration(t *testing.T) {
	withTestClock(t, func(t *testing.T) {
		lc := NewCache[string, string]().WithTTL(5 * time.Second)
		check := func(key string, ttl time.Duration) {
			t.Helper()
			before := time.Now()
			lc.Set(key, "value", ttl)
			after := time.Now()
			exp, ok := lc.GetExpiration(key)
			assert.True(t, ok)
			assert.WithinRange(t, exp, before.Add(ttl), after.Add(ttl))
		}

		check("key1", 5*time.Second)
		assert.Equal(t, 1, lc.Len())
		check("key2", 10*time.Second)
		assert.Equal(t, 2, lc.Len())

		exp, ok := lc.GetExpiration("non-existing-key")
		assert.False(t, ok)
		assert.Zero(t, exp)
	})
}

func TestCacheAddEvictsExpired(t *testing.T) {
	withTestClock(t, func(t *testing.T) {
		var evicted []string
		lc := NewCache[string, string]().WithTTL(testTTL).WithOnEvicted(
			func(key string, value string) {
				evicted = append(evicted, key, value)
			})

		assert.False(t, lc.Add("key1", "val1"), "nothing to evict on the first add")

		waitForExpiry(t, lc, "key1")

		assert.True(t, lc.Add("key2", "val2"), "expired key1 evicted by the second add")
		assert.Equal(t, []string{"key1", "val1"}, evicted)
		assert.Equal(t, 1, lc.Len())
	})
}

func TestCacheContainsExpired(t *testing.T) {
	withTestClock(t, func(t *testing.T) {
		lc := NewCache[string, string]().WithTTL(testTTL)
		lc.Set("key1", "val1", 0)
		assert.True(t, lc.Contains("key1"))

		waitForExpiry(t, lc, "key1")

		assert.False(t, lc.Contains("key1"), "expired entry is reported as missing")
		assert.Equal(t, []string{"key1"}, lc.Keys(), "but it is still held until purged")
		assert.Equal(t, 1, lc.Len())

		lc.DeleteExpired()
		assert.False(t, lc.Contains("key1"))
		assert.Empty(t, lc.Keys())
	})
}

func TestCacheContainsOrAddExpired(t *testing.T) {
	withTestClock(t, func(t *testing.T) {
		lc := NewCache[string, string]().WithTTL(testTTL)
		lc.Add("key1", "val1")

		waitForExpiry(t, lc, "key1")

		ok, evicted := lc.ContainsOrAdd("key1", "val2")
		assert.False(t, ok, "expired entry counts as missing")
		assert.False(t, evicted)
		assert.Equal(t, Stats{Added: 1}, lc.Stat(), "replaced in place, the same way Add updates a key")

		v, found := lc.Get("key1")
		assert.True(t, found)
		assert.Equal(t, "val2", v)
		assert.Equal(t, 1, lc.Len())
	})
}
