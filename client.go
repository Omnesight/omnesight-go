package omnesight

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"time"
)

// Option configures the Client.
type Option func(*Client)

// WithBaseURL overrides the default API base URL.
func WithBaseURL(url string) Option {
	return func(c *Client) { c.baseURL = url }
}

// WithSandbox enables offline sandbox mode with deterministic responses.
func WithSandbox(enabled bool) Option {
	return func(c *Client) { c.sandbox = enabled }
}

// WithHTTPClient sets a custom *http.Client for requests.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) { c.httpClient = hc }
}

// WithMaxRetries sets the maximum number of retries for transient errors.
func WithMaxRetries(n int) Option {
	return func(c *Client) { c.maxRetries = n }
}

// Client is the main Omnesight SDK client.
type Client struct {
	apiKey     string
	baseURL    string
	sandbox    bool
	httpClient *http.Client
	maxRetries int
	sandboxEng *SandboxEngine

	// Resources
	Hackmalim      *HackmalimResource
	Sandalfon      *SandalfonResource
	Telemetry      *TelemetryResource
	Reconciliation *ReconciliationResource
	Actions        *ActionsResource
}

// NewClient creates a new Omnesight SDK client.
//
//	client := omnesight.NewClient("your-api-key")
//	client := omnesight.NewClient("sandbox", omnesight.WithSandbox(true))
func NewClient(apiKey string, opts ...Option) *Client {
	c := &Client{
		apiKey:     apiKey,
		baseURL:    DefaultBaseURL,
		maxRetries: 3,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}

	for _, o := range opts {
		o(c)
	}

	if c.sandbox {
		c.sandboxEng = NewSandboxEngine()
		c.baseURL = SandboxBaseURL
	}

	// Initialize resources
	c.Hackmalim = &HackmalimResource{client: c}
	c.Sandalfon = &SandalfonResource{client: c}
	c.Telemetry = &TelemetryResource{client: c}
	c.Reconciliation = &ReconciliationResource{client: c}
	c.Actions = &ActionsResource{client: c}

	return c
}

// IsSandbox returns true if the client is in sandbox mode.
func (c *Client) IsSandbox() bool {
	return c.sandbox
}

// request performs an HTTP request and decodes the JSON response.
func (c *Client) request(ctx context.Context, method, path string, body any, result any) error {
	// Sandbox mode — return deterministic responses
	if c.sandbox {
		return c.sandboxEng.Handle(method, path, body, result)
	}

	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("omnesight: failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	url := c.baseURL + path

	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			backoff := time.Duration(math.Pow(2, float64(attempt-1))) * 500 * time.Millisecond
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}

			// Reset body reader for retry
			if body != nil {
				b, _ := json.Marshal(body)
				bodyReader = bytes.NewReader(b)
			}
		}

		req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
		if err != nil {
			return fmt.Errorf("omnesight: failed to create request: %w", err)
		}

		req.Header.Set("Authorization", "Bearer "+c.apiKey)
		req.Header.Set("User-Agent", UserAgent)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("omnesight: request failed: %w", err)
			continue
		}

		respBody, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = fmt.Errorf("omnesight: failed to read response: %w", err)
			continue
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			if result != nil && len(respBody) > 0 {
				if err := json.Unmarshal(respBody, result); err != nil {
					return fmt.Errorf("omnesight: failed to decode response: %w", err)
				}
			}
			return nil
		}

		// Extract error info
		var errInfo struct {
			Detail    string `json:"detail"`
			Message   string `json:"message"`
			RequestID string `json:"request_id"`
		}
		json.Unmarshal(respBody, &errInfo)

		msg := errInfo.Detail
		if msg == "" {
			msg = errInfo.Message
		}
		if msg == "" {
			msg = string(respBody)
		}

		apiErr := newAPIError(resp.StatusCode, msg, errInfo.RequestID)

		// Only retry on 429 and 5xx
		if resp.StatusCode == 429 || resp.StatusCode >= 500 {
			lastErr = apiErr
			continue
		}

		return apiErr
	}

	return lastErr
}
