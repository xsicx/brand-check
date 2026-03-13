package twitter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/xsicx/brandcheck/internal/domain"
)

func TestChecker_Available(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/testname123", r.URL.Path)
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(server.Close)

	cfg := domain.CheckerConfig{
		Timeout: 5 * time.Second,
		Options: map[string]string{},
	}
	checker := NewChecker(server.Client(), cfg).WithBaseURL(server.URL)

	result, err := checker.Check(context.Background(), "testname123")
	require.NoError(t, err)
	assert.Equal(t, domain.StatusAvailable, result.Status)
	assert.Equal(t, "Twitter/X", result.Platform.Name)
	assert.Equal(t, "https://x.com/testname123", result.ProfileURL)
	assert.Greater(t, result.Duration, time.Duration(0))
}

func TestChecker_Taken(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`<html><body>active profile</body></html>`))
	}))
	t.Cleanup(server.Close)

	cfg := domain.CheckerConfig{
		Timeout: 5 * time.Second,
		Options: map[string]string{},
	}
	checker := NewChecker(server.Client(), cfg).WithBaseURL(server.URL)

	result, err := checker.Check(context.Background(), "elonmusk")
	require.NoError(t, err)
	assert.Equal(t, domain.StatusTaken, result.Status)
}

func TestChecker_Suspended(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`<html><body>This account has been suspended</body></html>`))
	}))
	t.Cleanup(server.Close)

	cfg := domain.CheckerConfig{
		Timeout: 5 * time.Second,
		Options: map[string]string{},
	}
	checker := NewChecker(server.Client(), cfg).WithBaseURL(server.URL)

	result, err := checker.Check(context.Background(), "baduser")
	require.NoError(t, err)
	assert.Equal(t, domain.StatusAvailable, result.Status)
}

func TestChecker_RateLimited403(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	t.Cleanup(server.Close)

	cfg := domain.CheckerConfig{
		Timeout: 5 * time.Second,
		Options: map[string]string{},
	}
	checker := NewChecker(server.Client(), cfg).WithBaseURL(server.URL)

	result, err := checker.Check(context.Background(), "ratename")
	require.NoError(t, err)
	assert.Equal(t, domain.StatusError, result.Status)
	assert.Contains(t, result.Error.Error(), "rate limited")
}

func TestChecker_BearerToken(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer test-token-xyz", r.Header.Get("Authorization"))
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(server.Close)

	cfg := domain.CheckerConfig{
		Timeout: 5 * time.Second,
		Options: map[string]string{
			"twitter_bearer_token": "test-token-xyz",
		},
	}
	checker := NewChecker(server.Client(), cfg).WithBaseURL(server.URL)

	result, err := checker.Check(context.Background(), "newname")
	require.NoError(t, err)
	assert.Equal(t, domain.StatusAvailable, result.Status)
}

func TestChecker_UnexpectedStatus(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)

	cfg := domain.CheckerConfig{
		Timeout: 5 * time.Second,
		Options: map[string]string{},
	}
	checker := NewChecker(server.Client(), cfg).WithBaseURL(server.URL)

	result, err := checker.Check(context.Background(), "broken")
	require.NoError(t, err)
	assert.Equal(t, domain.StatusError, result.Status)
	assert.Contains(t, result.Error.Error(), "unexpected status code: 500")
}

func TestChecker_ValidateName_Hyphen(t *testing.T) {
	t.Parallel()

	checker := NewChecker(http.DefaultClient, domain.CheckerConfig{Options: map[string]string{}})

	err := checker.ValidateName("my-brand")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cannot contain hyphens")

	err = checker.ValidateName("mybrand")
	assert.NoError(t, err)
}

func TestChecker_Platform(t *testing.T) {
	t.Parallel()

	checker := NewChecker(http.DefaultClient, domain.CheckerConfig{Options: map[string]string{}})
	p := checker.Platform()

	assert.Equal(t, "Twitter/X", p.Name)
	assert.Equal(t, "social", p.Category)
	assert.Equal(t, "https://x.com/{name}", p.URL)
}
