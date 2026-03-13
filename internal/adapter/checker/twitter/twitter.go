package twitter

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/xsicx/brandcheck/internal/adapter/checker/probe"
	"github.com/xsicx/brandcheck/internal/domain"
)

const defaultBaseURL = "https://x.com"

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
		Name:     "Twitter/X",
		Category: "social",
		Icon:     "\U0001D54F",
		URL:      "https://x.com/{name}",
	}
}

func (c *Checker) ValidateName(name string) error {
	if strings.Contains(name, "-") {
		return fmt.Errorf("Twitter/X usernames cannot contain hyphens")
	}
	return nil
}

func (c *Checker) Check(ctx context.Context, name string) (domain.CheckResult, error) {
	platform := c.Platform()
	start := time.Now()

	url := fmt.Sprintf("%s/%s", c.baseURL, name)

	headers := map[string]string{}
	if token := c.config.Options["twitter_bearer_token"]; token != "" {
		headers["Authorization"] = "Bearer " + token
	}

	p, err := probe.URL(ctx, c.client, url, probe.Options{
		Method:        http.MethodGet,
		Headers:       headers,
		BodySniffSize: 4096,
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
		ProfileURL: fmt.Sprintf("https://x.com/%s", name),
		Duration:   p.Duration,
	}

	switch p.StatusCode {
	case http.StatusNotFound:
		result.Status = domain.StatusAvailable
	case http.StatusForbidden:
		result.Status = domain.StatusError
		result.Error = fmt.Errorf("rate limited (HTTP 403)")
	case http.StatusOK:
		if bytes.Contains(p.BodySnip, []byte("suspended")) {
			result.Status = domain.StatusAvailable
		} else {
			result.Status = domain.StatusTaken
		}
	default:
		result.Status = domain.StatusError
		result.Error = fmt.Errorf("unexpected status code: %d", p.StatusCode)
	}

	return result, nil
}

var (
	_ domain.Checker       = (*Checker)(nil)
	_ domain.NameValidator = (*Checker)(nil)
)
