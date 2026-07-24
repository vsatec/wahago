package wahago

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// HTTPClient is implemented by *http.Client. It makes the transport easy to
// replace in tests and in applications with custom tracing or retry behavior.
type HTTPClient interface {
	Do(*http.Request) (*http.Response, error)
}

// RequestEditor can modify a request immediately before it is sent.
type RequestEditor func(context.Context, *http.Request) error

// Client is a concurrency-safe WAHA API client after construction.
type Client struct {
	baseURL        *url.URL
	httpClient     HTTPClient
	apiKey         string
	requestEditors []RequestEditor
}

// ClientOption configures a Client.
type ClientOption func(*Client) error

// NewClient creates a WAHA client using DefaultBaseURL and http.DefaultClient.
func NewClient(options ...ClientOption) (*Client, error) {
	baseURL, err := url.Parse(DefaultBaseURL)
	if err != nil {
		return nil, fmt.Errorf("wahago: parse default base URL: %w", err)
	}
	c := &Client{baseURL: baseURL, httpClient: http.DefaultClient}
	for _, option := range options {
		if option == nil {
			continue
		}
		if err := option(c); err != nil {
			return nil, err
		}
	}
	return c, nil
}

// WithBaseURL overrides the WAHA server URL. A trailing slash is optional.
func WithBaseURL(rawURL string) ClientOption {
	return func(c *Client) error {
		u, err := url.Parse(rawURL)
		if err != nil {
			return fmt.Errorf("wahago: parse base URL: %w", err)
		}
		if u.Scheme == "" || u.Host == "" {
			return fmt.Errorf("wahago: base URL must be absolute: %q", rawURL)
		}
		u.Path = strings.TrimRight(u.Path, "/")
		c.baseURL = u
		return nil
	}
}

// WithHTTPClient sets the HTTP transport used by the client.
func WithHTTPClient(httpClient HTTPClient) ClientOption {
	return func(c *Client) error {
		if httpClient == nil {
			return errors.New("wahago: HTTP client cannot be nil")
		}
		c.httpClient = httpClient
		return nil
	}
}

// WithAPIKey configures the X-Api-Key header for secured operations.
func WithAPIKey(apiKey string) ClientOption {
	return func(c *Client) error {
		c.apiKey = apiKey
		return nil
	}
}

// WithRequestEditor appends a hook which can add headers, tracing, signatures,
// or other request-level customization.
func WithRequestEditor(editor RequestEditor) ClientOption {
	return func(c *Client) error {
		if editor == nil {
			return errors.New("wahago: request editor cannot be nil")
		}
		c.requestEditors = append(c.requestEditors, editor)
		return nil
	}
}

type rawResponse struct {
	response *http.Response
	body     []byte
}

func (c *Client) do(ctx context.Context, method, path string, query url.Values, body any, secured bool) (*rawResponse, error) {
	if ctx == nil {
		return nil, errors.New("wahago: context cannot be nil")
	}
	u := *c.baseURL
	// Generated paths already contain escaped path parameters. Preserve that
	// escaping through url.URL.String instead of escaping '%' a second time.
	u.RawPath = strings.TrimRight(c.baseURL.EscapedPath(), "/") + path
	decodedPath, err := url.PathUnescape(u.RawPath)
	if err != nil {
		return nil, fmt.Errorf("wahago: decode request path: %w", err)
	}
	u.Path = decodedPath
	u.RawQuery = query.Encode()

	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("wahago: encode request body: %w", err)
		}
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), reader)
	if err != nil {
		return nil, fmt.Errorf("wahago: create request: %w", err)
	}
	req.Header.Set(HeaderAccept, MediaTypeJSON)
	if body != nil {
		req.Header.Set(HeaderContentType, MediaTypeJSON)
	}
	if secured && c.apiKey != "" {
		req.Header.Set(HeaderAPIKey, c.apiKey)
	}
	for _, editor := range c.requestEditors {
		if err := editor(ctx, req); err != nil {
			return nil, fmt.Errorf("wahago: edit request: %w", err)
		}
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("wahago: execute request: %w", err)
	}
	if resp == nil {
		return nil, errors.New("wahago: HTTP client returned a nil response")
	}
	defer resp.Body.Close()
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("wahago: read response body: %w", err)
	}
	resp.Body = io.NopCloser(bytes.NewReader(responseBody))
	return &rawResponse{response: resp, body: responseBody}, nil
}

// APIError is returned when WAHA responds with a status not declared by the
// operation's OpenAPI contract.
type APIError struct {
	StatusCode int
	Method     string
	URL        string
	Header     http.Header
	Body       []byte
}

func (e *APIError) Error() string {
	return fmt.Sprintf("wahago: unexpected HTTP status %d for %s %s", e.StatusCode, e.Method, e.URL)
}

func unexpectedStatus(method, path string, raw *rawResponse) error {
	return &APIError{
		StatusCode: raw.response.StatusCode,
		Method:     method,
		URL:        path,
		Header:     raw.response.Header.Clone(),
		Body:       append([]byte(nil), raw.body...),
	}
}

func decodeJSON(data []byte, destination any) error {
	if len(bytes.TrimSpace(data)) == 0 {
		return nil
	}
	if err := json.Unmarshal(data, destination); err != nil {
		return fmt.Errorf("wahago: decode response body: %w", err)
	}
	return nil
}

func formatParameter(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case bool:
		if typed {
			return "true"
		}
		return "false"
	default:
		return fmt.Sprint(value)
	}
}
