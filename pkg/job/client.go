// Package job is the HTTP client for 9itchi-job-api. Base URL comes from env, never hard-coded.
package job

import (
	"bytes"
	"context"
	"encoding/json"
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

// SendClosingAlerts asks job-api to remind the saved offers that close soon. job-api reminds each saved offer once,
// so asking again is harmless.
func (c *Client) SendClosingAlerts(ctx context.Context) error {
	return c.post(ctx, "/internal/alerts/closing", "closing alerts")
}

// SendMatchAlerts asks job-api to tell the students who have new offers. job-api tells a student once a day at most,
// so asking again is harmless.
func (c *Client) SendMatchAlerts(ctx context.Context) error {
	return c.post(ctx, "/internal/alerts/matches", "match alerts")
}

// LogoFill is job-api's answer to a logo fill (202): whether a batch started in the background (false when one is
// already running).
type LogoFill struct {
	Started bool `json:"started"`
}

// FillLogos asks job-api to look for the missing logos of at most limit companies.
func (c *Client) FillLogos(ctx context.Context, limit int) (LogoFill, error) {
	var out LogoFill
	body, err := json.Marshal(map[string]int{"limit": limit})
	if err != nil {
		return out, fmt.Errorf("encode logo fill request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.BaseURL, "/")+"/internal/logos/fill", bytes.NewReader(body))
	if err != nil {
		return out, fmt.Errorf("create logo fill request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.APIKey)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return out, fmt.Errorf("fill logos: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		_, _ = io.Copy(io.Discard, resp.Body)
		return out, fmt.Errorf("logo fill returned status %d", resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return out, fmt.Errorf("read logo fill response: %w", err)
	}
	return out, nil
}

// BooksAutoPublish is job-api's answer to a book auto-publish (202): whether a run started in the background (false
// when one is already running).
type BooksAutoPublish struct {
	Started bool `json:"started"`
}

// AutoPublishBooks asks job-api to publish the PFE books it has read.
func (c *Client) AutoPublishBooks(ctx context.Context) (BooksAutoPublish, error) {
	var out BooksAutoPublish
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.BaseURL, "/")+"/internal/books/auto-publish", strings.NewReader("{}"))
	if err != nil {
		return out, fmt.Errorf("create books auto-publish request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.APIKey)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return out, fmt.Errorf("auto-publish books: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		_, _ = io.Copy(io.Discard, resp.Body)
		return out, fmt.Errorf("books auto-publish returned status %d", resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return out, fmt.Errorf("read books auto-publish response: %w", err)
	}
	return out, nil
}

// post calls an internal route that takes no body and whose answer is not read.
func (c *Client) post(ctx context.Context, route, what string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.BaseURL, "/")+route, nil)
	if err != nil {
		return fmt.Errorf("create %s request: %w", what, err)
	}
	req.Header.Set("x-api-key", c.APIKey)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("send %s: %w", what, err)
	}
	defer resp.Body.Close()
	if _, err := io.Copy(io.Discard, resp.Body); err != nil {
		return fmt.Errorf("read %s response: %w", what, err)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("%s returned status %d", what, resp.StatusCode)
	}
	return nil
}
