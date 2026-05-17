package httpclient

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	http       *http.Client
	maxRetries int
}

func New(timeoutMS, maxRetries int) *Client {
	return &Client{
		http:       &http.Client{Timeout: time.Duration(timeoutMS) * time.Millisecond},
		maxRetries: maxRetries,
	}
}

func (c *Client) Get(ctx context.Context, url string, headers map[string]string) ([]byte, error) {
	var lastErr error
	delays := []time.Duration{500 * time.Millisecond, time.Second, 2 * time.Second}

	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delays[min(attempt-1, len(delays)-1)]):
			}
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}
		for k, v := range headers {
			req.Header.Set(k, v)
		}

		resp, err := c.http.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}

		if resp.StatusCode >= 500 {
			lastErr = fmt.Errorf("server error %d from %s", resp.StatusCode, url)
			continue
		}
		if resp.StatusCode >= 400 {
			return nil, fmt.Errorf("client error %d from %s", resp.StatusCode, url)
		}

		return body, nil
	}
	return nil, fmt.Errorf("all retries failed: %w", lastErr)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
