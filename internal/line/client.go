package line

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

const defaultBaseURL = "https://api.line.me/v2/bot"

// Client sends messages via the LINE Messaging API.
type Client struct {
	channelAccessToken string
	baseURL            string
	httpClient         *http.Client
}

// Option configures optional LINE Client settings.
type Option func(*Client)

// WithBaseURL overrides the default LINE Messaging API base URL (useful in tests).
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		c.baseURL = strings.TrimRight(baseURL, "/")
	}
}

// WithHTTPClient overrides the default HTTP client.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		if httpClient != nil {
			c.httpClient = httpClient
		}
	}
}

// NewClient constructs a LINE Messaging API client.
func NewClient(channelAccessToken string, opts ...Option) *Client {
	c := &Client{
		channelAccessToken: channelAccessToken,
		baseURL:            defaultBaseURL,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

type pushMessageRequest struct {
	To       string        `json:"to"`
	Messages []textMessage `json:"messages"`
}

type textMessage struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// PushTextMessage sends a single text message to a LINE user, group, or room ID.
func (c *Client) PushTextMessage(ctx context.Context, to, text string) error {
	if strings.TrimSpace(c.channelAccessToken) == "" {
		return fmt.Errorf("line channel access token is empty")
	}
	if strings.TrimSpace(to) == "" {
		return fmt.Errorf("line recipient id is empty")
	}
	if strings.TrimSpace(text) == "" {
		return fmt.Errorf("message text is empty")
	}

	payload := pushMessageRequest{
		To: to,
		Messages: []textMessage{
			{Type: "text", Text: text},
		},
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal line push payload: %w", err)
	}

	endpoint := c.baseURL + "/message/push"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return fmt.Errorf("create line push request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.channelAccessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send line push request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("line push api error (http %d): %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	return nil
}
