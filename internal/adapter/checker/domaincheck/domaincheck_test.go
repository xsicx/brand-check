package domaincheck

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/xsicx/brandcheck/internal/domain"
)

type mockWHOISClient struct {
	available bool
	err       error
}

func (m *mockWHOISClient) Lookup(_ context.Context, _ string) (bool, error) {
	return m.available, m.err
}

func TestChecker_Available(t *testing.T) {
	t.Parallel()

	mock := &mockWHOISClient{available: true}
	cfg := domain.CheckerConfig{
		Timeout: 5 * time.Second,
		Options: map[string]string{},
	}
	checker := NewChecker(mock, cfg, ".com")

	result, err := checker.Check(context.Background(), "brandnew")
	require.NoError(t, err)
	assert.Equal(t, domain.StatusAvailable, result.Status)
	assert.Equal(t, "domain:.com", result.Platform.Name)
	assert.Equal(t, "domain", result.Platform.Category)
	assert.Equal(t, "brandnew.com", result.ProfileURL)
	assert.Greater(t, result.Duration, time.Duration(0))
}

func TestChecker_Taken(t *testing.T) {
	t.Parallel()

	mock := &mockWHOISClient{available: false}
	cfg := domain.CheckerConfig{
		Timeout: 5 * time.Second,
		Options: map[string]string{},
	}
	checker := NewChecker(mock, cfg, ".com")

	result, err := checker.Check(context.Background(), "google")
	require.NoError(t, err)
	assert.Equal(t, domain.StatusTaken, result.Status)
	assert.Equal(t, "google.com", result.ProfileURL)
}

func TestChecker_Error(t *testing.T) {
	t.Parallel()

	mock := &mockWHOISClient{err: errors.New("whois server unreachable")}
	cfg := domain.CheckerConfig{
		Timeout: 5 * time.Second,
		Options: map[string]string{},
	}
	checker := NewChecker(mock, cfg, ".net")

	result, err := checker.Check(context.Background(), "broken")
	require.Error(t, err)
	assert.Equal(t, domain.StatusError, result.Status)
	assert.Equal(t, "domain:.net", result.Platform.Name)
	assert.Contains(t, result.Error.Error(), "whois server unreachable")
}

func TestChecker_MultipleTLDs(t *testing.T) {
	t.Parallel()

	tlds := []struct {
		tld          string
		platformName string
	}{
		{".com", "domain:.com"},
		{".net", "domain:.net"},
		{".org", "domain:.org"},
		{".io", "domain:.io"},
	}

	for _, tc := range tlds {
		t.Run(tc.tld, func(t *testing.T) {
			t.Parallel()

			mock := &mockWHOISClient{available: true}
			cfg := domain.CheckerConfig{
				Timeout: 5 * time.Second,
				Options: map[string]string{},
			}
			checker := NewChecker(mock, cfg, tc.tld)

			p := checker.Platform()
			assert.Equal(t, tc.platformName, p.Name)
			assert.Equal(t, "domain", p.Category)

			result, err := checker.Check(context.Background(), "test")
			require.NoError(t, err)
			assert.Equal(t, domain.StatusAvailable, result.Status)
			assert.Equal(t, "test"+tc.tld, result.ProfileURL)
		})
	}
}

func TestChecker_Platform(t *testing.T) {
	t.Parallel()

	mock := &mockWHOISClient{}
	checker := NewChecker(mock, domain.CheckerConfig{Options: map[string]string{}}, ".io")
	p := checker.Platform()

	assert.Equal(t, "domain:.io", p.Name)
	assert.Equal(t, "domain", p.Category)
	assert.Equal(t, "{name}.io", p.URL)
}
