package reddit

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
		assert.Equal(t, "/user/testname123", r.URL.Path)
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
	assert.Equal(t, "Reddit", result.Platform.Name)
	assert.Equal(t, "https://www.reddit.com/user/testname123", result.ProfileURL)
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

	result, err := checker.Check(context.Background(), "spez")
	require.NoError(t, err)
	assert.Equal(t, domain.StatusTaken, result.Status)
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

func TestChecker_Platform(t *testing.T) {
	t.Parallel()

	checker := NewChecker(http.DefaultClient, domain.CheckerConfig{Options: map[string]string{}})
	p := checker.Platform()

	assert.Equal(t, "Reddit", p.Name)
	assert.Equal(t, "social", p.Category)
	assert.Equal(t, "https://www.reddit.com/user/{name}", p.URL)
}
