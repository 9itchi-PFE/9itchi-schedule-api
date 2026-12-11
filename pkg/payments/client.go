// Package payments is the HTTP client for 9itchi-payments-api. Base URL comes from env, never hard-coded.
package payments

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

// SendRenewalReminders asks payments-api to raise the renewal reminders that are due. payments-api reminds each
// subscription once per period, so asking again is harmless.
func (c *Client) SendRenewalReminders(ctx context.Context) error {
	path := strings.TrimRight(c.BaseURL, "/") + "/internal/subscriptions/renewal-reminders"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, path, nil)
	if err != nil {
		return fmt.Errorf("create renewal-reminders request: %w", err)
	}
	req.Header.Set("x-api-key", c.APIKey)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("send renewal reminders: %w", err)
	}
	defer resp.Body.Close()
	if _, err := io.Copy(io.Discard, resp.Body); err != nil {
		return fmt.Errorf("read renewal-reminders response: %w", err)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("renewal-reminders returned status %d", resp.StatusCode)
	}
	return nil
}

// ExpirePending asks payments-api to fail the payments left pending for over an hour. payments-api flips and
// reports each one once, so asking again is harmless.
func (c *Client) ExpirePending(ctx context.Context) error {
	path := strings.TrimRight(c.BaseURL, "/") + "/internal/payments/expire-pending"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, path, nil)
	if err != nil {
		return fmt.Errorf("create expire-pending request: %w", err)
	}
	req.Header.Set("x-api-key", c.APIKey)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("send expire pending: %w", err)
	}
	defer resp.Body.Close()
	if _, err := io.Copy(io.Discard, resp.Body); err != nil {
		return fmt.Errorf("read expire-pending response: %w", err)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("expire-pending returned status %d", resp.StatusCode)
	}
	return nil
}
