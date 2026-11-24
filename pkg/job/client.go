// Package job is the HTTP client for 9itchi-job-api. Base URL comes from env, never hard-coded.
package job

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	BaseURL string
	APIKey  string
	HTTP    *http.Client
}

func New(baseURL, apiKey string) *Client {
	return &Client{
		BaseURL: baseURL,
		APIKey:  apiKey,
		HTTP:    &http.Client{Timeout: 50 * time.Second},
	}
}

func (c *Client) CleanupExpired(ctx context.Context) error {
	path := strings.TrimRight(c.BaseURL, "/") + "/internal/jobs/expired"
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return fmt.Errorf("create expired-job cleanup request: %w", err)
	}
	req.Header.Set("x-api-key", c.APIKey)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("clean up expired jobs: %w", err)
	}
	defer resp.Body.Close()
	if _, err := io.Copy(io.Discard, resp.Body); err != nil {
		return fmt.Errorf("read expired-job cleanup response: %w", err)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("expired-job cleanup returned status %d", resp.StatusCode)
	}
	return nil
}

// RunDueSources asks job-api to start every collection source that is due (job-api decides which, and runs them in the background).
func (c *Client) RunDueSources(ctx context.Context) error {
	path := strings.TrimRight(c.BaseURL, "/") + "/internal/sources/run-due"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, path, nil)
	if err != nil {
		return fmt.Errorf("create run-due request: %w", err)
	}
	req.Header.Set("x-api-key", c.APIKey)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("run due sources: %w", err)
	}
	defer resp.Body.Close()
	if _, err := io.Copy(io.Discard, resp.Body); err != nil {
		return fmt.Errorf("read run-due response: %w", err)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("run-due returned status %d", resp.StatusCode)
	}
	return nil
}
