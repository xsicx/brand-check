package instagram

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
		assert.Equal(t, "/testname123/", r.URL.Path)
		assert.Equal(t, "en-US,en;q=0.9", r.Header.Get("Accept-Language"))
		assert.Contains(t, r.Header.Get("User-Agent"), "Mozilla")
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
	assert.Equal(t, "Instagram", result.Platform.Name)
	assert.Equal(t, "https://www.instagram.com/testname123/", result.ProfileURL)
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

	result, err := checker.Check(context.Background(), "instagram")
	require.NoError(t, err)
	assert.Equal(t, domain.StatusTaken, result.Status)
}

func TestChecker_Blocked302(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/accounts/login/", http.StatusFound)
	}))
	t.Cleanup(server.Close)

	cfg := domain.CheckerConfig{
		Timeout: 5 * time.Second,
		Options: map[string]string{},
	}
	checker := NewChecker(server.Client(), cfg).WithBaseURL(server.URL)

	result, err := checker.Check(context.Background(), "someone")
	require.NoError(t, err)
	assert.Equal(t, domain.StatusError, result.Status)
	assert.Contains(t, result.Error.Error(), "blocked by anti-bot")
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

	assert.Equal(t, "Instagram", p.Name)
	assert.Equal(t, "social", p.Category)
	assert.Equal(t, "https://www.instagram.com/{name}/", p.URL)
}
