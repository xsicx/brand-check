package output

import (
	"bytes"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/xsicx/brandcheck/internal/domain"
)

func TestRenderJSON_MixedStatuses(t *testing.T) {
	t.Parallel()

	results := []domain.CheckResult{
		{
			Platform:   domain.Platform{Name: "GitHub", Category: "social"},
			Status:     domain.StatusAvailable,
			ProfileURL: "https://github.com/testname",
			Duration:   50 * time.Millisecond,
		},
		{
			Platform:   domain.Platform{Name: "Twitter/X", Category: "social"},
			Status:     domain.StatusTaken,
			ProfileURL: "https://x.com/testname",
			Duration:   100 * time.Millisecond,
		},
		{
			Platform: domain.Platform{Name: "TikTok", Category: "social"},
			Status:   domain.StatusError,
			Duration: 200 * time.Millisecond,
			Error:    fmt.Errorf("rate limited"),
		},
	}

	var buf bytes.Buffer
	err := RenderJSON(&buf, results)
	require.NoError(t, err)

	var parsed []jsonResult
	err = json.Unmarshal(buf.Bytes(), &parsed)
	require.NoError(t, err)
	require.Len(t, parsed, 3)

	assert.Equal(t, "GitHub", parsed[0].Platform)
	assert.Equal(t, "available", parsed[0].Status)
	assert.Equal(t, "https://github.com/testname", parsed[0].ProfileURL)

	assert.Equal(t, "Twitter/X", parsed[1].Platform)
	assert.Equal(t, "taken", parsed[1].Status)

	assert.Equal(t, "TikTok", parsed[2].Platform)
	assert.Equal(t, "error", parsed[2].Status)
	assert.Equal(t, "rate limited", parsed[2].Error)
}

func TestRenderJSON_ErrorOmittedWhenNil(t *testing.T) {
	t.Parallel()

	results := []domain.CheckResult{
		{
			Platform: domain.Platform{Name: "GitHub", Category: "social"},
			Status:   domain.StatusAvailable,
			Duration: 50 * time.Millisecond,
		},
	}

	var buf bytes.Buffer
	err := RenderJSON(&buf, results)
	require.NoError(t, err)

	assert.NotContains(t, buf.String(), `"error"`)
}

func TestRenderJSON_PrettyPrint(t *testing.T) {
	t.Parallel()

	results := []domain.CheckResult{
		{
			Platform: domain.Platform{Name: "GitHub", Category: "social"},
			Status:   domain.StatusAvailable,
		},
	}

	var buf bytes.Buffer
	err := RenderJSON(&buf, results)
	require.NoError(t, err)

	assert.Contains(t, buf.String(), "  \"platform\"")
}

func TestRenderJSON_EmptyResults(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	err := RenderJSON(&buf, []domain.CheckResult{})
	require.NoError(t, err)

	var parsed []jsonResult
	err = json.Unmarshal(buf.Bytes(), &parsed)
	require.NoError(t, err)
	assert.Empty(t, parsed)
}

func TestRenderJSON_CachedField(t *testing.T) {
	t.Parallel()

	results := []domain.CheckResult{
		{
			Platform: domain.Platform{Name: "GitHub", Category: "social"},
			Status:   domain.StatusAvailable,
			Cached:   true,
		},
	}

	var buf bytes.Buffer
	err := RenderJSON(&buf, results)
	require.NoError(t, err)

	var parsed []jsonResult
	err = json.Unmarshal(buf.Bytes(), &parsed)
	require.NoError(t, err)
	assert.True(t, parsed[0].Cached)
}
