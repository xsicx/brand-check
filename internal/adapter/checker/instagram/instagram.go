package instagram

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/xsicx/brandcheck/internal/adapter/checker/probe"
	"github.com/xsicx/brandcheck/internal/domain"
)

const defaultBaseURL = "https://www.instagram.com"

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
		Name:     "Instagram",
		Category: "social",
		Icon:     "\uf16d",
		URL:      "https://www.instagram.com/{name}/",
	}
}

func (c *Checker) Check(ctx context.Context, name string) (domain.CheckResult, error) {
	platform := c.Platform()
	start := time.Now()

	url := fmt.Sprintf("%s/%s/", c.baseURL, name)

	p, err := probe.URL(ctx, c.client, url, probe.Options{
		Method: http.MethodGet,
		Headers: map[string]string{
			"Accept-Language": "en-US,en;q=0.9",
			"User-Agent":     "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		},
		NoFollowRedir: true,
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
		ProfileURL: fmt.Sprintf("https://www.instagram.com/%s/", name),
		Duration:   p.Duration,
	}

	switch p.StatusCode {
	case http.StatusNotFound:
		result.Status = domain.StatusAvailable
	case http.StatusOK:
		result.Status = domain.StatusTaken
	case http.StatusFound:
		result.Status = domain.StatusError
		result.Error = fmt.Errorf("blocked by anti-bot (HTTP 302 redirect)")
	default:
		result.Status = domain.StatusError
		result.Error = fmt.Errorf("unexpected status code: %d", p.StatusCode)
	}

	return result, nil
}

var _ domain.Checker = (*Checker)(nil)
