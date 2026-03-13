package domaincheck

import (
	"context"
	"fmt"
	"time"

	"github.com/xsicx/brandcheck/internal/domain"
	"github.com/xsicx/brandcheck/internal/infrastructure/whois"
)

type Checker struct {
	whois  whois.WHOISClient
	config domain.CheckerConfig
	tld    string
}

func NewChecker(whoisClient whois.WHOISClient, cfg domain.CheckerConfig, tld string) *Checker {
	return &Checker{
		whois:  whoisClient,
		config: cfg,
		tld:    tld,
	}
}

func (c *Checker) Platform() domain.Platform {
	return domain.Platform{
		Name:     fmt.Sprintf("domain:%s", c.tld),
		Category: "domain",
		Icon:     "\U0001F310",
		URL:      fmt.Sprintf("{name}%s", c.tld),
	}
}

func (c *Checker) Check(ctx context.Context, name string) (domain.CheckResult, error) {
	platform := c.Platform()
	start := time.Now()

	domainName := name + c.tld

	available, err := c.whois.Lookup(ctx, domainName)
	elapsed := time.Since(start)

	if err != nil {
		return domain.CheckResult{
			Platform:   platform,
			Status:     domain.StatusError,
			ProfileURL: domainName,
			Duration:   elapsed,
			Error:      err,
		}, err
	}

	result := domain.CheckResult{
		Platform:   platform,
		ProfileURL: domainName,
		Duration:   elapsed,
	}

	if available {
		result.Status = domain.StatusAvailable
	} else {
		result.Status = domain.StatusTaken
	}

	return result, nil
}

var _ domain.Checker = (*Checker)(nil)
