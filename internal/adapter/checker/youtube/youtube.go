package youtube

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/xsicx/brandcheck/internal/adapter/checker/probe"
	"github.com/xsicx/brandcheck/internal/domain"
)

const defaultBaseURL = "https://www.youtube.com"

type Checker struct {
	client  *http.Client
	config  domain.CheckerConfig
	baseURL string
}

func NewChecker(client *http.Client, cfg domain.CheckerConfig) *Checker {
	return &Checker{
		client:  client,
		config:  cfg,
		baseURL: defaultBaseURL,
	}
}

func (c *Checker) WithBaseURL(url string) *Checker {
	c.baseURL = url
	return c
}

func (c *Checker) Platform() domain.Platform {
	return domain.Platform{
		Name:     "YouTube",
		Category: "social",
		Icon:     "\u25B6",
		URL:      "https://www.youtube.com/@{name}",
	}
}

func (c *Checker) Check(ctx context.Context, name string) (domain.CheckResult, error) {
	platform := c.Platform()
	start := time.Now()

	url := fmt.Sprintf("%s/@%s", c.baseURL, name)

	p, err := probe.URL(ctx, c.client, url, probe.Options{
		Method: http.MethodGet,
	})
	if err != nil {
		return domain.CheckResult{
			Platform: platform,
			Status:   domain.StatusError,
			Duration: time.Since(start),
			Error:    err,
		}, err
	}

	result := domain.CheckResult{
		Platform:   platform,
		ProfileURL: fmt.Sprintf("https://www.youtube.com/@%s", name),
		Duration:   p.Duration,
	}

	switch p.StatusCode {
	case http.StatusNotFound:
		result.Status = domain.StatusAvailable
	case http.StatusOK:
		result.Status = domain.StatusTaken
	default:
		result.Status = domain.StatusError
		result.Error = fmt.Errorf("unexpected status code: %d", p.StatusCode)
	}

	return result, nil
}

var _ domain.Checker = (*Checker)(nil)
