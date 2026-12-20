// Package notification is the HTTP client for notification-api (internal routes, x-api-key).
package notification

import (
	"context"
	"encoding/json"
	"fmt"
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

// ActivationNudges is what one run of the activation nudges sent: emails of each kind handed to Mailgun.
type ActivationNudges struct {
	NoCV      int `json:"no_cv"`
	EasyApply int `json:"easy_apply"`
}

// SendActivationNudges asks notification-api to send the activation nudges that are due ("import your CV", "send your
// first application"). notification-api sends each at most once per student, so asking again is harmless.
func (c *Client) SendActivationNudges(ctx context.Context) (ActivationNudges, error) {
	var out ActivationNudges
	path := strings.TrimRight(c.BaseURL, "/") + "/internal/nudges/activation"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, path, nil)
	if err != nil {
		return out, fmt.Errorf("create activation nudges request: %w", err)
	}
	req.Header.Set("x-api-key", c.APIKey)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return out, fmt.Errorf("send activation nudges: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return out, fmt.Errorf("activation nudges returned status %d", resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return out, fmt.Errorf("read activation nudges response: %w", err)
	}
	return out, nil
}
