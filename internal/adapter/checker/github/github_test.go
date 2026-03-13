package github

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
		assert.Equal(t, http.MethodHead, r.Method)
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
	assert.Equal(t, "GitHub", result.Platform.Name)
	assert.Equal(t, "https://github.com/testname123", result.ProfileURL)
	assert.Greater(t, result.Duration, time.Duration(0))
}

func TestChecker_Taken(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)

	cfg := domain.CheckerConfig{
		Timeout: 5 * time.Second,
		Options: map[string]string{},
	}
	checker := NewChecker(server.Client(), cfg).WithBaseURL(server.URL)

	result, err := checker.Check(context.Background(), "octocat")
	require.NoError(t, err)
	assert.Equal(t, domain.StatusTaken, result.Status)
}

func TestChecker_RateLimited(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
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

func TestChecker_APIMode_Available(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/users/newname", r.URL.Path)
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "Bearer test-token-123", r.Header.Get("Authorization"))
		assert.Equal(t, "application/vnd.github+json", r.Header.Get("Accept"))
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(server.Close)

	cfg := domain.CheckerConfig{
		Timeout: 5 * time.Second,
		Options: map[string]string{
			"github_api_token": "test-token-123",
		},
	}
	checker := NewChecker(server.Client(), cfg).WithBaseURL(server.URL)

	result, err := checker.Check(context.Background(), "newname")
	require.NoError(t, err)
	assert.Equal(t, domain.StatusAvailable, result.Status)
}

func TestChecker_APIMode_Taken(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"login":"octocat"}`))
	}))
	t.Cleanup(server.Close)

	cfg := domain.CheckerConfig{
		Timeout: 5 * time.Second,
		Options: map[string]string{
			"github_api_token": "test-token",
		},
	}
	checker := NewChecker(server.Client(), cfg).WithBaseURL(server.URL)

	result, err := checker.Check(context.Background(), "octocat")
	require.NoError(t, err)
	assert.Equal(t, domain.StatusTaken, result.Status)
}

func TestChecker_APIMode_Forbidden(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	t.Cleanup(server.Close)

	cfg := domain.CheckerConfig{
		Timeout: 5 * time.Second,
		Options: map[string]string{
			"github_api_token": "bad-token",
		},
	}
	checker := NewChecker(server.Client(), cfg).WithBaseURL(server.URL)

	result, err := checker.Check(context.Background(), "anything")
	require.NoError(t, err)
	assert.Equal(t, domain.StatusError, result.Status)
	assert.Contains(t, result.Error.Error(), "API forbidden")
}

func TestChecker_ContextCancelled(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(5 * time.Second)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)

	cfg := domain.CheckerConfig{
		Timeout: 5 * time.Second,
		Options: map[string]string{},
	}
	checker := NewChecker(server.Client(), cfg).WithBaseURL(server.URL)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	result, err := checker.Check(ctx, "cancelled")
	require.Error(t, err)
	assert.Equal(t, domain.StatusError, result.Status)
}

func TestChecker_Platform(t *testing.T) {
	t.Parallel()

	checker := NewChecker(http.DefaultClient, domain.CheckerConfig{Options: map[string]string{}})
	p := checker.Platform()

	assert.Equal(t, "GitHub", p.Name)
	assert.Equal(t, "social", p.Category)
	assert.Equal(t, "https://github.com/{name}", p.URL)
}
