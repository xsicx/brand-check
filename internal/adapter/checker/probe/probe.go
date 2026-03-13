package probe

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Result struct {
	StatusCode int
	Headers    http.Header
	BodySnip   []byte
	Duration   time.Duration
	FinalURL   string
}

type BodySniffFunc func(body []byte) bool

type Options struct {
	Method        string
	Headers       map[string]string
	NoFollowRedir bool
	BodySniffSize int
	BodySniff     BodySniffFunc
}

func URL(ctx context.Context, client *http.Client, url string, opts Options) (Result, error) {
	method := opts.Method
	if method == "" {
		method = http.MethodGet
	}

	req, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		return Result{}, fmt.Errorf("creating request: %w", err)
	}

	for k, v := range opts.Headers {
		req.Header.Set(k, v)
	}

	httpClient := client
	if opts.NoFollowRedir {
		copy := *client
		copy.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		}
		httpClient = &copy
	}

	start := time.Now()
	resp, err := httpClient.Do(req)
	elapsed := time.Since(start)
	if err != nil {
		return Result{}, fmt.Errorf("executing request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	result := Result{
		StatusCode: resp.StatusCode,
		Headers:    resp.Header,
		Duration:   elapsed,
		FinalURL:   resp.Request.URL.String(),
	}

	if opts.BodySniffSize > 0 {
		buf := make([]byte, opts.BodySniffSize)
		n, _ := io.ReadFull(resp.Body, buf)
		result.BodySnip = buf[:n]
	}

	_, _ = io.Copy(io.Discard, resp.Body)

	return result, nil
}
