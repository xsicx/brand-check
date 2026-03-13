package cache

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/xsicx/brandcheck/internal/domain"
)

func makeResult(status domain.Status) domain.CheckResult {
	return domain.CheckResult{
		Platform: domain.Platform{Name: "GitHub", Category: "social"},
		Status:   status,
	}
}

func TestMemoryCache_SetAndGet(t *testing.T) {
	c := NewMemoryCache()
	result := makeResult(domain.StatusTaken)

	c.Set("GitHub", "acmecorp", result, 5*time.Minute)

	got, ok := c.Get("GitHub", "acmecorp")
	require.True(t, ok, "expected cache hit")
	assert.Equal(t, domain.StatusTaken, got.Status)
	assert.Equal(t, "GitHub", got.Platform.Name)
}

func TestMemoryCache_Miss(t *testing.T) {
	c := NewMemoryCache()

	_, ok := c.Get("GitHub", "nonexistent")
	assert.False(t, ok, "expected cache miss for unknown key")
}

func TestMemoryCache_Expiry(t *testing.T) {
	c := NewMemoryCache()

	now := time.Now()
	c.now = func() time.Time { return now }

	result := makeResult(domain.StatusAvailable)
	c.Set("Twitter", "acmecorp", result, 1*time.Second)

	got, ok := c.Get("Twitter", "acmecorp")
	require.True(t, ok, "expected cache hit before expiry")
	assert.Equal(t, domain.StatusAvailable, got.Status)

	now = now.Add(2 * time.Second)

	_, ok = c.Get("Twitter", "acmecorp")
	assert.False(t, ok, "expected cache miss after expiry")
}

func TestMemoryCache_OverwriteExistingEntry(t *testing.T) {
	c := NewMemoryCache()

	c.Set("GitHub", "test", makeResult(domain.StatusAvailable), 5*time.Minute)
	c.Set("GitHub", "test", makeResult(domain.StatusTaken), 5*time.Minute)

	got, ok := c.Get("GitHub", "test")
	require.True(t, ok)
	assert.Equal(t, domain.StatusTaken, got.Status, "expected overwritten value")
}

func TestMemoryCache_DifferentKeys(t *testing.T) {
	c := NewMemoryCache()

	c.Set("GitHub", "alpha", makeResult(domain.StatusAvailable), 5*time.Minute)
	c.Set("GitHub", "beta", makeResult(domain.StatusTaken), 5*time.Minute)
	c.Set("Twitter", "alpha", makeResult(domain.StatusError), 5*time.Minute)

	got, ok := c.Get("GitHub", "alpha")
	require.True(t, ok)
	assert.Equal(t, domain.StatusAvailable, got.Status)

	got, ok = c.Get("GitHub", "beta")
	require.True(t, ok)
	assert.Equal(t, domain.StatusTaken, got.Status)

	got, ok = c.Get("Twitter", "alpha")
	require.True(t, ok)
	assert.Equal(t, domain.StatusError, got.Status)
}

func TestMemoryCache_ConcurrentAccess(t *testing.T) {
	c := NewMemoryCache()

	const goroutines = 100
	const iterations = 50

	var wg sync.WaitGroup
	wg.Add(goroutines)

	for i := 0; i < goroutines; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				if j%2 == 0 {
					c.Set("GitHub", "concurrent", makeResult(domain.StatusTaken), 5*time.Minute)
				} else {
					c.Get("GitHub", "concurrent")
				}
			}
		}(i)
	}

	wg.Wait()

	got, ok := c.Get("GitHub", "concurrent")
	require.True(t, ok)
	assert.Equal(t, domain.StatusTaken, got.Status)
}

var _ domain.Cache = (*MemoryCache)(nil)
