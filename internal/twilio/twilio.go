package twilio

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type ClientConfig struct {
	AccountSID string
	APIKey     string
	APISecret  string
}

type Client struct {
	accountSID string
	apiKey     string
	apiSecret  string
	httpClient *http.Client
	baseURL    string
}

func NewClient(cfg ClientConfig) *Client {
	return &Client{
		accountSID: strings.TrimSpace(cfg.AccountSID),
		apiKey:     strings.TrimSpace(cfg.APIKey),
		apiSecret:  strings.TrimSpace(cfg.APISecret),
		baseURL:    "https://api.twilio.com",
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

type Message struct {
	SID         string `json:"sid"`
	Status      string `json:"status"`
	From        string `json:"from"`
	To          string `json:"to"`
	DateCreated string `json:"date_created"`
	NumMedia    string `json:"num_media"`
}

type MediaItem struct {
	SID         string `json:"sid"`
	ContentType string `json:"content_type"`
	URI         string `json:"uri"`
}

type mediaListResponse struct {
	Media []MediaItem `json:"media"`
}

type twilioErrorResponse struct {
	Code     int    `json:"code"`
	Message  string `json:"message"`
	MoreInfo string `json:"more_info"`
	Status   int    `json:"status"`
}

func (c *Client) FetchMessage(ctx context.Context, messageSID string) (Message, error) {
	path := fmt.Sprintf("/2010-04-01/Accounts/%s/Messages/%s.json", c.accountSID, messageSID)
	var msg Message
	if err := c.doJSON(ctx, http.MethodGet, path, &msg); err != nil {
		return Message{}, err
	}
	return msg, nil
}

func (c *Client) ListMessageMedia(ctx context.Context, messageSID string) ([]MediaItem, error) {
	path := fmt.Sprintf("/2010-04-01/Accounts/%s/Messages/%s/Media.json", c.accountSID, messageSID)
	var resp mediaListResponse
	if err := c.doJSON(ctx, http.MethodGet, path, &resp); err != nil {
		return nil, err
	}
	return resp.Media, nil
}

func (c *Client) doJSON(ctx context.Context, method, path string, out any) error {
	if c.accountSID == "" || c.apiKey == "" || c.apiSecret == "" {
		return fmt.Errorf("twilio client is not configured (missing account_sid/api_key/api_secret)")
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, nil)
	if err != nil {
		return fmt.Errorf("failed to build request: %w", err)
	}

	req.SetBasicAuth(c.apiKey, c.apiSecret)
	req.Header.Set("Accept", "application/json")

	res, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("twilio request failed: %w", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("failed to read twilio response: %w", err)
	}

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		var te twilioErrorResponse
		if jerr := json.Unmarshal(body, &te); jerr == nil && te.Message != "" {
			// Do NOT include credentials in errors.
			if te.MoreInfo != "" {
				return fmt.Errorf("twilio API error (%d): %s (more info: %s)", te.Status, te.Message, te.MoreInfo)
			}
			return fmt.Errorf("twilio API error (%d): %s", te.Status, te.Message)
		}
		return fmt.Errorf("twilio API error (HTTP %d): %s", res.StatusCode, strings.TrimSpace(string(body)))
	}

	if out == nil {
		return nil
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("failed to parse twilio JSON: %w", err)
	}
	return nil
}
