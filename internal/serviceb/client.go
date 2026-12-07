// Package serviceb forwards amounts to Service-B's HTTP API.
package serviceb

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Client talks to a running Service-B instance.
type Client struct {
	baseURL string
	http    *http.Client
}

// New returns a Client that sends requests to Service-B at baseURL.
func New(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: 5 * time.Second},
	}
}

// Add records amount by calling Service-B's POST /add endpoint.
//
// The amount is encoded as a decimal string so that values outside JavaScript's
// safe-integer range survive the round trip without losing precision.
func (c *Client) Add(ctx context.Context, amount int64) error {
	body, err := json.Marshal(struct {
		Number string `json:"number"`
	}{Number: strconv.FormatInt(amount, 10)})
	if err != nil {
		return fmt.Errorf("encode request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/add", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("call service-b: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		message, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		return fmt.Errorf("service-b returned %s: %s", resp.Status, strings.TrimSpace(string(message)))
	}

	_, _ = io.Copy(io.Discard, resp.Body)
	return nil
}
