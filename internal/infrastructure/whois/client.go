package whois

import (
	"context"
	"fmt"

	gowhois "github.com/likexian/whois"
	whoisparser "github.com/likexian/whois-parser"
)

type WHOISClient interface {
	Lookup(ctx context.Context, domain string) (available bool, err error)
}

type Client struct{}

func NewClient() *Client {
	return &Client{}
}

func (c *Client) Lookup(ctx context.Context, domain string) (bool, error) {
	select {
	case <-ctx.Done():
		return false, ctx.Err()
	default:
	}

	raw, err := gowhois.Whois(domain)
	if err != nil {
		return false, fmt.Errorf("whois query failed: %w", err)
	}

	_, err = whoisparser.Parse(raw)
	if err != nil {
		if err == whoisparser.ErrNotFoundDomain {
			return true, nil
		}
		return false, fmt.Errorf("whois parse failed: %w", err)
	}

	return false, nil
}

var _ WHOISClient = (*Client)(nil)
