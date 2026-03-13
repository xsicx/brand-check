package output

import (
	"bytes"
	"fmt"
	"regexp"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/xsicx/brandcheck/internal/domain"
)

var ansiRe = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stripANSI(s string) string {
	return ansiRe.ReplaceAllString(s, "")
}

func TestRenderPlain_SectionGrouping(t *testing.T) {
	t.Parallel()

	results := []domain.CheckResult{
		{
			Platform:   domain.Platform{Name: "GitHub", Category: "social"},
			Status:     domain.StatusAvailable,
			ProfileURL: "https://github.com/test",
			Duration:   50 * time.Millisecond,
		},
		{
			Platform:   domain.Platform{Name: "example.com", Category: "domain"},
			Status:     domain.StatusTaken,
			ProfileURL: "https://example.com",
			Duration:   100 * time.Millisecond,
		},
	}

	var buf bytes.Buffer
	RenderPlain(&buf, "test", results)
	plain := stripANSI(buf.String())

	assert.Contains(t, plain, "Social Networks")
	assert.Contains(t, plain, "Domains")
	assert.Contains(t, plain, "GitHub")
	assert.Contains(t, plain, "example.com")
}

func TestRenderPlain_SummaryLine(t *testing.T) {
	t.Parallel()

	results := []domain.CheckResult{
		{
			Platform: domain.Platform{Name: "GitHub", Category: "social"},
			Status:   domain.StatusAvailable,
		},
		{
			Platform: domain.Platform{Name: "Twitter/X", Category: "social"},
			Status:   domain.StatusTaken,
		},
		{
			Platform: domain.Platform{Name: "TikTok", Category: "social"},
			Status:   domain.StatusError,
			Error:    fmt.Errorf("timeout"),
		},
	}

	var buf bytes.Buffer
	RenderPlain(&buf, "test", results)
	plain := stripANSI(buf.String())

	assert.Contains(t, plain, "1/3 available")
	assert.Contains(t, plain, "1 taken")
	assert.Contains(t, plain, "1 error")
}

func TestRenderPlain_StatusPrefixes(t *testing.T) {
	t.Parallel()

	results := []domain.CheckResult{
		{
			Platform: domain.Platform{Name: "GitHub", Category: "social"},
			Status:   domain.StatusAvailable,
		},
		{
			Platform: domain.Platform{Name: "Twitter/X", Category: "social"},
			Status:   domain.StatusTaken,
		},
		{
			Platform: domain.Platform{Name: "TikTok", Category: "social"},
			Status:   domain.StatusError,
		},
	}

	var buf bytes.Buffer
	RenderPlain(&buf, "test", results)
	plain := stripANSI(buf.String())

	assert.Contains(t, plain, checkMark)
	assert.Contains(t, plain, crossMark)
	assert.Contains(t, plain, warnMark)
}

func TestRenderPlain_EmptyResults(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	RenderPlain(&buf, "test", []domain.CheckResult{})
	plain := stripANSI(buf.String())

	assert.Contains(t, plain, "BrandCheck")
	assert.Contains(t, plain, "test")
	assert.Contains(t, plain, "0/0 available")
	assert.NotContains(t, plain, "Social Networks")
	assert.NotContains(t, plain, "Domains")
}

func TestRenderPlain_Header(t *testing.T) {
	t.Parallel()

	results := []domain.CheckResult{
		{
			Platform: domain.Platform{Name: "GitHub", Category: "social"},
			Status:   domain.StatusAvailable,
		},
	}

	var buf bytes.Buffer
	RenderPlain(&buf, "mybrand", results)
	plain := stripANSI(buf.String())

	assert.Contains(t, plain, "BrandCheck")
	assert.Contains(t, plain, "mybrand")
}

func TestRenderPlain_ErrorDetail(t *testing.T) {
	t.Parallel()

	results := []domain.CheckResult{
		{
			Platform: domain.Platform{Name: "TikTok", Category: "social"},
			Status:   domain.StatusError,
			Error:    fmt.Errorf("connection timeout"),
		},
	}

	var buf bytes.Buffer
	RenderPlain(&buf, "test", results)
	plain := stripANSI(buf.String())

	assert.Contains(t, plain, "connection timeout")
}
