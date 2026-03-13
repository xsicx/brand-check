package github

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/xsicx/brandcheck/internal/adapter/checker/probe"
	"github.com/xsicx/brandcheck/internal/domain"
)

const (
	defaultBaseURL = "https://github.com"
	apiBaseURL     = "https://api.github.com"
)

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
		Name:     "GitHub",
		Category: "social",
		Icon:     "\uf09b",
		URL:      "https://github.com/{name}",
	}
}

func (c *Checker) Check(ctx context.Context, name string) (domain.CheckResult, error) {
	platform := c.Platform()
	start := time.Now()

	if token := c.config.Options["github_api_token"]; token != "" {
		return c.checkAPI(ctx, name, token, platform, start)
	}

	return c.checkHTTP(ctx, name, platform, start)
}

func (c *Checker) checkHTTP(ctx context.Context, name string, platform domain.Platform, start time.Time) (domain.CheckResult, error) {
	url := fmt.Sprintf("%s/%s", c.baseURL, name)

	p, err := probe.URL(ctx, c.client, url, probe.Options{
		Method: http.MethodHead,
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
		ProfileURL: fmt.Sprintf("https://github.com/%s", name),
		Duration:   p.Duration,
	}

	switch p.StatusCode {
	case http.StatusNotFound:
		result.Status = domain.StatusAvailable
	case http.StatusOK:
		result.Status = domain.StatusTaken
	case http.StatusTooManyRequests:
		result.Status = domain.StatusError
		result.Error = fmt.Errorf("rate limited (HTTP 429)")
	default:
		result.Status = domain.StatusError
		result.Error = fmt.Errorf("unexpected status code: %d", p.StatusCode)
	}

	return result, nil
}

func (c *Checker) checkAPI(ctx context.Context, name, token string, platform domain.Platform, start time.Time) (domain.CheckResult, error) {
	base := apiBaseURL
	if c.baseURL != defaultBaseURL {
		base = c.baseURL
	}

	url := fmt.Sprintf("%s/users/%s", base, name)

	p, err := probe.URL(ctx, c.client, url, probe.Options{
		Method: http.MethodGet,
		Headers: map[string]string{
			"Authorization": "Bearer " + token,
			"Accept":        "application/vnd.github+json",
		},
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
		ProfileURL: fmt.Sprintf("https://github.com/%s", name),
		Duration:   p.Duration,
	}

	switch p.StatusCode {
	case http.StatusNotFound:
		result.Status = domain.StatusAvailable
	case http.StatusOK:
		result.Status = domain.StatusTaken
	case http.StatusTooManyRequests:
		result.Status = domain.StatusError
		result.Error = fmt.Errorf("rate limited (HTTP 429)")
	case http.StatusForbidden:
		result.Status = domain.StatusError
		result.Error = fmt.Errorf("API forbidden (HTTP 403): check token validity")
	default:
		result.Status = domain.StatusError
		result.Error = fmt.Errorf("unexpected API status code: %d", p.StatusCode)
	}

	return result, nil
}

var _ domain.Checker = (*Checker)(nil)
