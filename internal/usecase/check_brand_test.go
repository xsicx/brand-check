package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/xsicx/brandcheck/internal/domain"
)

type mockChecker struct {
	platform domain.Platform
	result   domain.CheckResult
	err      error
	called   int
}

func (m *mockChecker) Check(_ context.Context, name string) (domain.CheckResult, error) {
	m.called++
	r := m.result
	r.Platform = m.platform
	return r, m.err
}

func (m *mockChecker) Platform() domain.Platform {
	return m.platform
}

type mockCache struct {
	store map[string]domain.CheckResult
}

func newMockCache() *mockCache {
	return &mockCache{store: make(map[string]domain.CheckResult)}
}

func (c *mockCache) Get(platform, name string) (domain.CheckResult, bool) {
	r, ok := c.store[platform+":"+name]
	return r, ok
}

func (c *mockCache) Set(platform, name string, result domain.CheckResult, _ time.Duration) {
	c.store[platform+":"+name] = result
}

type mockProvider struct {
	checkers []domain.Checker
}

func (p *mockProvider) All() []domain.Checker {
	return p.checkers
}

func (p *mockProvider) ByName(names []string) []domain.Checker {
	if len(names) == 0 {
		return p.checkers
	}
	lookup := make(map[string]struct{}, len(names))
	for _, n := range names {
		lookup[n] = struct{}{}
	}
	var result []domain.Checker
	for _, c := range p.checkers {
		if _, ok := lookup[c.Platform().Name]; ok {
			result = append(result, c)
		}
	}
	return result
}

func TestValidateInput_Valid(t *testing.T) {
	t.Parallel()

	valid := []string{"a", "hello", "my-brand", "my_brand", "abc123", "A-1_z"}
	for _, name := range valid {
		assert.NoError(t, ValidateInput(name), "expected %q to be valid", name)
	}
}

func TestValidateInput_TooShort(t *testing.T) {
	t.Parallel()
	assert.Error(t, ValidateInput(""))
}

func TestValidateInput_TooLong(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("a", 40)
	err := ValidateInput(long)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "between 1 and 39")
}

func TestValidateInput_InvalidChars(t *testing.T) {
	t.Parallel()

	invalid := []string{"hello world", "name@here", "a.b", "foo/bar", "abc!"}
	for _, name := range invalid {
		assert.Error(t, ValidateInput(name), "expected %q to be invalid", name)
	}
}

func TestValidateInput_ReturnsInputError(t *testing.T) {
	t.Parallel()

	err := ValidateInput("")
	require.Error(t, err)
	var inputErr *domain.InputError
	assert.True(t, errors.As(err, &inputErr), "expected *domain.InputError, got %T", err)

	err = ValidateInput("bad name!")
	require.Error(t, err)
	assert.True(t, errors.As(err, &inputErr), "expected *domain.InputError, got %T", err)
}

type mockValidatingChecker struct {
	mockChecker
	rejectNames map[string]string // name -> error message
}

func (m *mockValidatingChecker) ValidateName(name string) error {
	if msg, ok := m.rejectNames[name]; ok {
		return fmt.Errorf("%s", msg)
	}
	return nil
}

func TestCheckBrandUseCase_MakeCheckFuncs_PlatformValidation(t *testing.T) {
	t.Parallel()

	twChecker := &mockValidatingChecker{
		mockChecker: mockChecker{
			platform: domain.Platform{Name: "Twitter/X", Category: "social"},
			result:   domain.CheckResult{Status: domain.StatusAvailable},
		},
		rejectNames: map[string]string{
			"my-brand": "Twitter/X usernames cannot contain hyphens",
		},
	}

	provider := &mockProvider{checkers: []domain.Checker{twChecker}}
	uc := NewCheckBrandUseCase(provider, newMockCache(), false)

	fns, err := uc.MakeCheckFuncs(context.Background(), domain.BrandQuery{Name: "my-brand"})
	require.NoError(t, err)
	require.Len(t, fns, 1)

	result := fns[0]()
	assert.Equal(t, domain.StatusError, result.Status)
	assert.Contains(t, result.Error.Error(), "cannot contain hyphens")
	assert.Equal(t, 0, twChecker.called, "checker should not be called for invalid name")
}

func TestCheckBrandUseCase_RunAll_Basic(t *testing.T) {
	t.Parallel()

	ghChecker := &mockChecker{
		platform: domain.Platform{Name: "GitHub", Category: "social"},
		result: domain.CheckResult{
			Status:     domain.StatusAvailable,
			ProfileURL: "https://github.com/testname",
			Duration:   50 * time.Millisecond,
		},
	}

	provider := &mockProvider{checkers: []domain.Checker{ghChecker}}
	cache := newMockCache()
	uc := NewCheckBrandUseCase(provider, cache, false)

	results, err := uc.RunAll(context.Background(), domain.BrandQuery{Name: "testname"})
	require.NoError(t, err)
	require.Len(t, results, 1)

	assert.Equal(t, domain.StatusAvailable, results[0].Status)
	assert.Equal(t, "GitHub", results[0].Platform.Name)
	assert.Equal(t, 1, ghChecker.called)
}

func TestCheckBrandUseCase_RunAll_CacheHit(t *testing.T) {
	t.Parallel()

	ghChecker := &mockChecker{
		platform: domain.Platform{Name: "GitHub", Category: "social"},
		result: domain.CheckResult{
			Status: domain.StatusTaken,
		},
	}

	provider := &mockProvider{checkers: []domain.Checker{ghChecker}}
	cache := newMockCache()

	cache.Set("GitHub", "cached", domain.CheckResult{
		Platform:   domain.Platform{Name: "GitHub", Category: "social"},
		Status:     domain.StatusAvailable,
		ProfileURL: "https://github.com/cached",
	}, 5*time.Minute)

	uc := NewCheckBrandUseCase(provider, cache, false)
	results, err := uc.RunAll(context.Background(), domain.BrandQuery{Name: "cached"})
	require.NoError(t, err)
	require.Len(t, results, 1)

	assert.Equal(t, domain.StatusAvailable, results[0].Status)
	assert.True(t, results[0].Cached, "expected result to be marked as cached")
	assert.Equal(t, 0, ghChecker.called, "checker should not be called for cache hit")
}

func TestCheckBrandUseCase_RunAll_NoCacheFlag(t *testing.T) {
	t.Parallel()

	ghChecker := &mockChecker{
		platform: domain.Platform{Name: "GitHub", Category: "social"},
		result: domain.CheckResult{
			Status: domain.StatusTaken,
		},
	}

	provider := &mockProvider{checkers: []domain.Checker{ghChecker}}
	cache := newMockCache()

	cache.Set("GitHub", "nocache", domain.CheckResult{
		Platform: domain.Platform{Name: "GitHub"},
		Status:   domain.StatusAvailable,
	}, 5*time.Minute)

	uc := NewCheckBrandUseCase(provider, cache, true)
	results, err := uc.RunAll(context.Background(), domain.BrandQuery{Name: "nocache"})
	require.NoError(t, err)
	require.Len(t, results, 1)

	assert.Equal(t, domain.StatusTaken, results[0].Status, "should fetch fresh, not cached")
	assert.Equal(t, 1, ghChecker.called)
}

func TestCheckBrandUseCase_RunAll_CacheStore(t *testing.T) {
	t.Parallel()

	ghChecker := &mockChecker{
		platform: domain.Platform{Name: "GitHub", Category: "social"},
		result: domain.CheckResult{
			Status: domain.StatusTaken,
		},
	}

	provider := &mockProvider{checkers: []domain.Checker{ghChecker}}
	cache := newMockCache()
	uc := NewCheckBrandUseCase(provider, cache, false)

	_, err := uc.RunAll(context.Background(), domain.BrandQuery{Name: "storethis"})
	require.NoError(t, err)

	cached, ok := cache.Get("GitHub", "storethis")
	assert.True(t, ok, "result should be cached")
	assert.Equal(t, domain.StatusTaken, cached.Status)
}

func TestCheckBrandUseCase_RunAll_ErrorNotCached(t *testing.T) {
	t.Parallel()

	ghChecker := &mockChecker{
		platform: domain.Platform{Name: "GitHub", Category: "social"},
		result: domain.CheckResult{
			Status: domain.StatusError,
		},
	}

	provider := &mockProvider{checkers: []domain.Checker{ghChecker}}
	cache := newMockCache()
	uc := NewCheckBrandUseCase(provider, cache, false)

	_, err := uc.RunAll(context.Background(), domain.BrandQuery{Name: "errcheck"})
	require.NoError(t, err)

	_, ok := cache.Get("GitHub", "errcheck")
	assert.False(t, ok, "error results should not be cached")
}

func TestCheckBrandUseCase_RunAll_PlatformFilter(t *testing.T) {
	t.Parallel()

	ghChecker := &mockChecker{
		platform: domain.Platform{Name: "GitHub", Category: "social"},
		result:   domain.CheckResult{Status: domain.StatusAvailable},
	}
	twChecker := &mockChecker{
		platform: domain.Platform{Name: "Twitter", Category: "social"},
		result:   domain.CheckResult{Status: domain.StatusTaken},
	}

	provider := &mockProvider{checkers: []domain.Checker{ghChecker, twChecker}}
	uc := NewCheckBrandUseCase(provider, newMockCache(), false)

	results, err := uc.RunAll(context.Background(), domain.BrandQuery{
		Name:      "filtered",
		Platforms: []string{"GitHub"},
	})
	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Equal(t, "GitHub", results[0].Platform.Name)
	assert.Equal(t, 1, ghChecker.called)
	assert.Equal(t, 0, twChecker.called)
}

func TestCheckBrandUseCase_RunAll_InvalidName(t *testing.T) {
	t.Parallel()

	provider := &mockProvider{}
	uc := NewCheckBrandUseCase(provider, newMockCache(), false)

	_, err := uc.RunAll(context.Background(), domain.BrandQuery{Name: ""})
	assert.Error(t, err)

	_, err = uc.RunAll(context.Background(), domain.BrandQuery{Name: "bad name!"})
	assert.Error(t, err)
}

func TestCheckBrandUseCase_MakeCheckFuncs(t *testing.T) {
	t.Parallel()

	ghChecker := &mockChecker{
		platform: domain.Platform{Name: "GitHub", Category: "social"},
		result:   domain.CheckResult{Status: domain.StatusAvailable},
	}

	provider := &mockProvider{checkers: []domain.Checker{ghChecker}}
	uc := NewCheckBrandUseCase(provider, newMockCache(), false)

	fns, err := uc.MakeCheckFuncs(context.Background(), domain.BrandQuery{Name: "functest"})
	require.NoError(t, err)
	require.Len(t, fns, 1)

	assert.Equal(t, 0, ghChecker.called)

	result := fns[0]()
	assert.Equal(t, domain.StatusAvailable, result.Status)
	assert.Equal(t, "GitHub", result.Platform.Name)
	assert.Equal(t, 1, ghChecker.called)
}

func TestCheckBrandUseCase_NilCache(t *testing.T) {
	t.Parallel()

	ghChecker := &mockChecker{
		platform: domain.Platform{Name: "GitHub", Category: "social"},
		result:   domain.CheckResult{Status: domain.StatusTaken},
	}

	provider := &mockProvider{checkers: []domain.Checker{ghChecker}}
	uc := NewCheckBrandUseCase(provider, nil, false)

	results, err := uc.RunAll(context.Background(), domain.BrandQuery{Name: "nilcache"})
	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Equal(t, domain.StatusTaken, results[0].Status)
}
