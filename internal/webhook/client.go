package webhook

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Payload defines the JSON structure we send to Node.js.
type Payload struct {
	Event    string `json:"event"`    // e.g., "stream_started", "stream_stopped"
	StreamID string `json:"streamId"` // e.g., "user_123"
}

// Client holds the configuration for sending webhooks.
type Client struct {
	httpClient *http.Client
	url        string
}

// NewClient creates a new webhook sender with a 5-second timeout.
// This prevents Goroutines from hanging forever if Node.js is down.
func NewClient(url string) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 5 * time.Second},
		url:        url,
	}
}

// Send fires the POST request to the configured URL.
func (c *Client) Send(eventType string, streamID string) error {
	// 1. Create the payload struct
	payload := Payload{
		Event:    eventType,
		StreamID: streamID,
	}

	// 2. Marshal (convert) the struct to JSON bytes
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal webhook payload: %w", err)
	}

	// 3. Create the HTTP request object
	// We use bytes.NewBuffer(jsonData) to turn the bytes into an io.Reader
	req, err := http.NewRequest("POST", c.url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	// 4. Execute the request using our HTTP client
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send webhook: %w", err)
	}
	// Always close the response body to prevent memory leaks!
	defer resp.Body.Close()

	// 5. Check if Node.js responded with a success status code (2xx)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook failed with status code: %d", resp.StatusCode)
	}

	return nil
}