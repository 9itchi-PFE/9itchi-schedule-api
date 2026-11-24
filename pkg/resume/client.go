// Package resume is the HTTP client for resume-api (internal routes, x-api-key).
package resume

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

// SendTips asks resume-api to raise the weekly advice on the CVs that still have points to correct. resume-api
// tips a student once a week at most, so asking again is harmless.
func (c *Client) SendTips(ctx context.Context) error {
	path := strings.TrimRight(c.BaseURL, "/") + "/internal/tips/send"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, path, nil)
	if err != nil {
		return fmt.Errorf("create cv tips request: %w", err)
	}
	req.Header.Set("x-api-key", c.APIKey)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("send cv tips: %w", err)
	}
	defer resp.Body.Close()
	if _, err := io.Copy(io.Discard, resp.Body); err != nil {
		return fmt.Errorf("read cv tips response: %w", err)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("cv tips returned status %d", resp.StatusCode)
	}
	return nil
}
