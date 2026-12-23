package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"
)

// Client represents an HTTP client for the C64 Ultimate REST API
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
	Verbose    bool

	// Password is the device's network password, sent as the X-Password
	// header on every request and used for the FTP login. Empty when the
	// device has none.
	Password string
}

// Response represents a standard API response
type Response struct {
	Errors     []string               `json:"errors"`
	Data       map[string]interface{} `json:",inline"`
	StatusCode int                    `json:"-"`
	RawBody    []byte                 `json:"-"`
}

// NewClient creates a new API client
func NewClient(host string, port int, verbose bool) *Client {
	baseURL := fmt.Sprintf("http://%s:%d", host, port)

	return &Client{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		Verbose: verbose,
	}
}

// passwordHeader is the header the C64 Ultimate REST API reads its network
// password from.
const passwordHeader = "X-Password"

// authenticate adds the network password to a request, if one is set. Every
// request goes through here so that a password cannot be applied to some
// commands and forgotten on others.
func (c *Client) authenticate(req *http.Request) {
	if c.Password != "" {
		req.Header.Set(passwordHeader, c.Password)
	}
}

// Get performs a GET request to the API
func (c *Client) Get(endpoint string, params map[string]string) (*Response, error) {
	// Build URL with query parameters
	reqURL, err := url.Parse(c.BaseURL + endpoint)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}

	if len(params) > 0 {
		query := reqURL.Query()
		for key, value := range params {
			query.Set(key, value)
		}
		reqURL.RawQuery = query.Encode()
	}

	if c.Verbose {
		fmt.Fprintf(os.Stderr, "→ GET %s\n", reqURL.String())
	}

	req, err := http.NewRequest(http.MethodGet, reqURL.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	c.authenticate(req)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	return c.parseResponse(resp)
}

// Put performs a PUT request to the API
func (c *Client) Put(endpoint string, params map[string]string) (*Response, error) {
	// Build URL with query parameters
	reqURL, err := url.Parse(c.BaseURL + endpoint)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}

	if len(params) > 0 {
		query := reqURL.Query()
		for key, value := range params {
			query.Set(key, value)
		}
		reqURL.RawQuery = query.Encode()
	}

	if c.Verbose {
		fmt.Fprintf(os.Stderr, "→ PUT %s\n", reqURL.String())
	}

	req, err := http.NewRequest(http.MethodPut, reqURL.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	c.authenticate(req)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	return c.parseResponse(resp)
}

// Post performs a POST request to the API with a body
func (c *Client) Post(endpoint string, body io.Reader, params map[string]string) (*Response, error) {
	// Build URL with query parameters
	reqURL, err := url.Parse(c.BaseURL + endpoint)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}

	if len(params) > 0 {
		query := reqURL.Query()
		for key, value := range params {
			query.Set(key, value)
		}
		reqURL.RawQuery = query.Encode()
	}

	if c.Verbose {
		fmt.Fprintf(os.Stderr, "→ POST %s\n", reqURL.String())
	}

	req, err := http.NewRequest(http.MethodPost, reqURL.String(), body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set appropriate content type
	req.Header.Set("Content-Type", "application/octet-stream")
	c.authenticate(req)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	return c.parseResponse(resp)
}

// PostJSON performs a POST request with JSON body
func (c *Client) PostJSON(endpoint string, data interface{}) (*Response, error) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal JSON: %w", err)
	}

	reqURL := c.BaseURL + endpoint

	if c.Verbose {
		fmt.Fprintf(os.Stderr, "→ POST %s\n", reqURL)
		fmt.Fprintf(os.Stderr, "  Body: %s\n", string(jsonData))
	}

	req, err := http.NewRequest(http.MethodPost, reqURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	c.authenticate(req)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	return c.parseResponse(resp)
}

// parseResponse parses the HTTP response and extracts error information
func (c *Client) parseResponse(resp *http.Response) (*Response, error) {
	// Read the entire response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if c.Verbose {
		fmt.Fprintf(os.Stderr, "← %d %s\n", resp.StatusCode, resp.Status)
		if len(body) > 0 {
			fmt.Fprintf(os.Stderr, "  Response: %s\n", string(body))
		}
	}

	apiResp := &Response{
		StatusCode: resp.StatusCode,
		RawBody:    body,
		Data:       make(map[string]interface{}),
	}

	// Try to parse as JSON
	if len(body) > 0 {
		// First try to unmarshal into a generic map to get all fields
		// Not JSON or invalid JSON: keep the raw body, but still check the
		// status below - a plain-text 404 is not a success.
		var jsonData map[string]interface{}
		if err := json.Unmarshal(body, &jsonData); err == nil {
			// Extract errors array if present
			if errors, ok := jsonData["errors"].([]interface{}); ok {
				for _, e := range errors {
					if errStr, ok := e.(string); ok {
						apiResp.Errors = append(apiResp.Errors, errStr)
					}
				}
				delete(jsonData, "errors")
			}

			// Store remaining data
			apiResp.Data = jsonData
		}
	}

	// Check HTTP status code
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if len(apiResp.Errors) == 0 {
			apiResp.Errors = append(apiResp.Errors, fmt.Sprintf("HTTP %d: %s", resp.StatusCode, resp.Status))
		}
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			if c.Password == "" {
				apiResp.Errors = append(apiResp.Errors,
					"the device may require a network password: pass --password, set C64U_PASSWORD, or add password to the config file")
			} else {
				apiResp.Errors = append(apiResp.Errors, "the network password was rejected by the device")
			}
		}
	}

	return apiResp, nil
}

// HasErrors returns true if the response contains errors
func (r *Response) HasErrors() bool {
	return len(r.Errors) > 0
}

// GetString safely retrieves a string value from the response data
func (r *Response) GetString(key string) string {
	if val, ok := r.Data[key].(string); ok {
		return val
	}
	return ""
}

// GetInt safely retrieves an int value from the response data
func (r *Response) GetInt(key string) int {
	if val, ok := r.Data[key].(float64); ok {
		return int(val)
	}
	return 0
}
