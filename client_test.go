package wahago

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) Do(request *http.Request) (*http.Response, error) { return f(request) }

func TestNewClientOptions(t *testing.T) {
	t.Parallel()
	transport := roundTripperFunc(func(request *http.Request) (*http.Response, error) {
		if got := request.Header.Get(HeaderAPIKey); got != "secret" {
			t.Fatalf("API key = %q", got)
		}
		if got := request.Header.Get("X-Test"); got != "edited" {
			t.Fatalf("edited header = %q", got)
		}
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(http.NoBody)}, nil
	})
	client, err := NewClient(
		WithBaseURL("http://example.test/base/"),
		WithHTTPClient(transport),
		WithAPIKey("secret"),
		WithRequestEditor(func(_ context.Context, request *http.Request) error {
			request.Header.Set("X-Test", "edited")
			return nil
		}),
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.do(context.Background(), http.MethodGet, "/test", nil, nil, true); err != nil {
		t.Fatal(err)
	}
}

func TestNewClientRejectsInvalidOptions(t *testing.T) {
	t.Parallel()
	for name, option := range map[string]ClientOption{
		"relative URL": WithBaseURL("relative"),
		"nil HTTP":     WithHTTPClient(nil),
		"nil editor":   WithRequestEditor(nil),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, err := NewClient(option); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestDoPropagatesEditorError(t *testing.T) {
	t.Parallel()
	want := errors.New("stop")
	client, err := NewClient(WithRequestEditor(func(context.Context, *http.Request) error { return want }))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.do(context.Background(), http.MethodGet, "/test", nil, nil, false); !errors.Is(err, want) {
		t.Fatalf("error = %v", err)
	}
}

func TestAPIError(t *testing.T) {
	t.Parallel()
	transport := roundTripperFunc(func(request *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusTeapot,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader("teapot")),
			Request:    request,
		}, nil
	})
	client, err := NewClient(WithHTTPClient(transport))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := client.do(context.Background(), http.MethodGet, "/test", nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	apiErr := unexpectedStatus(http.MethodGet, "/test", raw)
	var target *APIError
	if !errors.As(apiErr, &target) || target.StatusCode != http.StatusTeapot || string(target.Body) != "teapot" {
		t.Fatalf("unexpected error: %#v", apiErr)
	}
}
