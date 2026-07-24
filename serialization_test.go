package wahago

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestRequestSerializesRequiredAndOptionalQueryFields(t *testing.T) {
	t.Parallel()
	sortOrder := ChattingControllerGetMessagesRequestSortOrderDesc
	downloadMedia := false
	offset := 25.0
	transport := roundTripperFunc(func(request *http.Request) (*http.Response, error) {
		want := url.Values{
			"chatId":        {"chat@c.us"},
			"session":       {"work"},
			"limit":         {"50"},
			"sortOrder":     {"desc"},
			"downloadMedia": {"false"},
			"offset":        {"25"},
		}
		if got := request.URL.Query(); got.Encode() != want.Encode() {
			t.Errorf("query = %q, want %q", got.Encode(), want.Encode())
		}
		return jsonHTTPResponse(request, http.StatusOK, "[]"), nil
	})
	client, err := NewClient(WithHTTPClient(transport))
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.ChattingControllerGetMessages(context.Background(), ChattingControllerGetMessagesRequest{
		ChatID: "chat@c.us", Session: "work", Limit: 50,
		SortOrder: &sortOrder, DownloadMedia: &downloadMedia, Offset: &offset,
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRequestEscapesPathParametersOnce(t *testing.T) {
	t.Parallel()
	transport := roundTripperFunc(func(request *http.Request) (*http.Response, error) {
		if got, want := request.URL.EscapedPath(), "/api/team%2Fone/chats/chat%2Fid/messages/message%2Fid"; got != want {
			t.Errorf("escaped path = %q, want %q", got, want)
		}
		return jsonHTTPResponse(request, http.StatusOK, "{}"), nil
	})
	client, err := NewClient(WithHTTPClient(transport))
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.ChatsControllerGetChatMessage(context.Background(), ChatsControllerGetChatMessageRequest{
		Session: "team/one", ChatID: "chat/id", MessageID: "message/id",
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRequestBodyKeepsRequiredZeroValuesAndOmitsOptionalFields(t *testing.T) {
	t.Parallel()
	transport := roundTripperFunc(func(request *http.Request) (*http.Response, error) {
		data, err := io.ReadAll(request.Body)
		if err != nil {
			t.Fatal(err)
		}
		var body map[string]any
		if err := json.Unmarshal(data, &body); err != nil {
			t.Fatal(err)
		}
		for _, required := range []string{"chatId", "session", "text"} {
			if _, ok := body[required]; !ok {
				t.Errorf("required field %q was omitted from %s", required, data)
			}
		}
		if _, ok := body["linkPreview"]; ok {
			t.Errorf("optional linkPreview must be omitted from %s", data)
		}
		return jsonHTTPResponse(request, http.StatusCreated, "{}"), nil
	})
	client, err := NewClient(WithHTTPClient(transport))
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.ChattingControllerSendText(context.Background(), ChattingControllerSendTextRequest{Body: MessageTextRequest{}})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDeclaredErrorStatusAndBinaryResponseVariants(t *testing.T) {
	t.Parallel()
	t.Run("declared 503 is typed", func(t *testing.T) {
		transport := roundTripperFunc(func(request *http.Request) (*http.Response, error) {
			return jsonHTTPResponse(request, http.StatusServiceUnavailable, `{"status":"error"}`), nil
		})
		client, _ := NewClient(WithHTTPClient(transport))
		response, err := client.HealthControllerCheck(context.Background())
		if err != nil || response.JSON503 == nil || response.JSON503.Status == nil || *response.JSON503.Status != "error" {
			t.Fatalf("response = %#v, error = %v", response, err)
		}
	})
	t.Run("binary media", func(t *testing.T) {
		transport := roundTripperFunc(func(request *http.Request) (*http.Response, error) {
			header := make(http.Header)
			header.Set(HeaderContentType, MediaTypeOpus)
			return &http.Response{StatusCode: http.StatusOK, Header: header, Body: io.NopCloser(strings.NewReader("opus")), Request: request}, nil
		})
		client, _ := NewClient(WithHTTPClient(transport))
		response, err := client.MediaControllerConvertVoice(context.Background(), MediaControllerConvertVoiceRequest{Session: "default"})
		if err != nil || string(response.Binary200) != "opus" || response.JSON200 != nil {
			t.Fatalf("response = %#v, error = %v", response, err)
		}
	})
}

func jsonHTTPResponse(request *http.Request, status int, body string) *http.Response {
	header := make(http.Header)
	header.Set(HeaderContentType, MediaTypeJSON)
	return &http.Response{StatusCode: status, Header: header, Body: io.NopCloser(strings.NewReader(body)), Request: request}
}
