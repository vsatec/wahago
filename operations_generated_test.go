// Code generated from internal/spec/openapi.json; DO NOT EDIT.
package wahago

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type generatedOperationTransport func(*http.Request) (*http.Response, error)

func (transport generatedOperationTransport) Do(request *http.Request) (*http.Response, error) {
	return transport(request)
}

func operationTestClient(t *testing.T, method string, status int, contentType, responseBody string, expectBody, secured bool) *Client {
	t.Helper()
	transport := generatedOperationTransport(func(request *http.Request) (*http.Response, error) {
		if request.Method != method {
			t.Errorf("method = %s, want %s", request.Method, method)
		}
		if got := request.Header.Get(HeaderAPIKey); secured && got != "test-key" {
			t.Errorf("API key = %q", got)
		}
		if got := request.Header.Get(HeaderAPIKey); !secured && got != "" {
			t.Errorf("unexpected API key = %q", got)
		}
		if expectBody && request.Header.Get(HeaderContentType) != MediaTypeJSON {
			t.Errorf("content type = %q", request.Header.Get(HeaderContentType))
		}
		header := make(http.Header)
		header.Set(HeaderContentType, contentType)
		return &http.Response{StatusCode: status, Header: header, Body: io.NopCloser(strings.NewReader(responseBody)), Request: request}, nil
	})
	client, err := NewClient(WithBaseURL("http://example.test"), WithHTTPClient(transport), WithAPIKey("test-key"))
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestAPIKeysControllerControl(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "application/json", "{}", true, true)
	response, err := client.APIKeysControllerControl(context.Background(), APIKeysControllerControlRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestAPIKeysControllerCreate(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "application/json", "{}", true, true)
	response, err := client.APIKeysControllerCreate(context.Background(), APIKeysControllerCreateRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestAPIKeysControllerDelete(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "DELETE", 200, "", "", false, true)
	response, err := client.APIKeysControllerDelete(context.Background(), APIKeysControllerDeleteRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestAPIKeysControllerList(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "[]", false, true)
	response, err := client.APIKeysControllerList(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestAPIKeysControllerMedia(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "application/json", "{}", true, true)
	response, err := client.APIKeysControllerMedia(context.Background(), APIKeysControllerMediaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestAPIKeysControllerUpdate(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "PUT", 200, "application/json", "{}", true, true)
	response, err := client.APIKeysControllerUpdate(context.Background(), APIKeysControllerUpdateRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestAppsControllerCreate(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", true, true)
	response, err := client.AppsControllerCreate(context.Background(), AppsControllerCreateRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestAppsControllerDelete(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "DELETE", 200, "", "", false, true)
	response, err := client.AppsControllerDelete(context.Background(), AppsControllerDeleteRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestAppsControllerGet(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "", "", false, true)
	response, err := client.AppsControllerGet(context.Background(), AppsControllerGetRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestAppsControllerList(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "", "", false, true)
	response, err := client.AppsControllerList(context.Background(), AppsControllerListRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestAppsControllerUpdate(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "PUT", 200, "", "", true, true)
	response, err := client.AppsControllerUpdate(context.Background(), AppsControllerUpdateRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestAuthControllerConfirmPasskey(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", false, true)
	response, err := client.AuthControllerConfirmPasskey(context.Background(), AuthControllerConfirmPasskeyRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestAuthControllerGetPasskeyChallenge(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.AuthControllerGetPasskeyChallenge(context.Background(), AuthControllerGetPasskeyChallengeRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestAuthControllerGetPasskeyConfirmation(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.AuthControllerGetPasskeyConfirmation(context.Background(), AuthControllerGetPasskeyConfirmationRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestAuthControllerGetQR(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.AuthControllerGetQR(context.Background(), AuthControllerGetQRRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestAuthControllerRequestCode(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", true, true)
	response, err := client.AuthControllerRequestCode(context.Background(), AuthControllerRequestCodeRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestAuthControllerSubmitPasskey(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", true, true)
	response, err := client.AuthControllerSubmitPasskey(context.Background(), AuthControllerSubmitPasskeyRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestCallsControllerRejectCall(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", true, true)
	response, err := client.CallsControllerRejectCall(context.Background(), CallsControllerRejectCallRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChannelsControllerCreate(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "application/json", "{}", true, true)
	response, err := client.ChannelsControllerCreate(context.Background(), ChannelsControllerCreateRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChannelsControllerDelete(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "DELETE", 200, "", "", false, true)
	response, err := client.ChannelsControllerDelete(context.Background(), ChannelsControllerDeleteRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChannelsControllerFollow(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", false, true)
	response, err := client.ChannelsControllerFollow(context.Background(), ChannelsControllerFollowRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChannelsControllerGet(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.ChannelsControllerGet(context.Background(), ChannelsControllerGetRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChannelsControllerGetSearchCategories(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "[]", false, true)
	response, err := client.ChannelsControllerGetSearchCategories(context.Background(), ChannelsControllerGetSearchCategoriesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChannelsControllerGetSearchCountries(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "[]", false, true)
	response, err := client.ChannelsControllerGetSearchCountries(context.Background(), ChannelsControllerGetSearchCountriesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChannelsControllerGetSearchViews(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "[]", false, true)
	response, err := client.ChannelsControllerGetSearchViews(context.Background(), ChannelsControllerGetSearchViewsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChannelsControllerList(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "[]", false, true)
	response, err := client.ChannelsControllerList(context.Background(), ChannelsControllerListRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChannelsControllerMute(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", false, true)
	response, err := client.ChannelsControllerMute(context.Background(), ChannelsControllerMuteRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChannelsControllerPreviewChannelMessages(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "[]", false, true)
	response, err := client.ChannelsControllerPreviewChannelMessages(context.Background(), ChannelsControllerPreviewChannelMessagesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChannelsControllerSearchByText(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 200, "application/json", "{}", true, true)
	response, err := client.ChannelsControllerSearchByText(context.Background(), ChannelsControllerSearchByTextRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChannelsControllerSearchByView(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 200, "application/json", "{}", true, true)
	response, err := client.ChannelsControllerSearchByView(context.Background(), ChannelsControllerSearchByViewRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChannelsControllerUnfollow(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", false, true)
	response, err := client.ChannelsControllerUnfollow(context.Background(), ChannelsControllerUnfollowRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChannelsControllerUnmute(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", false, true)
	response, err := client.ChannelsControllerUnmute(context.Background(), ChannelsControllerUnmuteRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChatsControllerArchiveChat(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "application/json", "{}", false, true)
	response, err := client.ChatsControllerArchiveChat(context.Background(), ChatsControllerArchiveChatRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChatsControllerClearMessages(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "DELETE", 200, "", "", false, true)
	response, err := client.ChatsControllerClearMessages(context.Background(), ChatsControllerClearMessagesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChatsControllerDeleteChat(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "DELETE", 200, "", "", false, true)
	response, err := client.ChatsControllerDeleteChat(context.Background(), ChatsControllerDeleteChatRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChatsControllerDeleteMessage(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "DELETE", 200, "", "", false, true)
	response, err := client.ChatsControllerDeleteMessage(context.Background(), ChatsControllerDeleteMessageRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChatsControllerEditMessage(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "PUT", 200, "", "", true, true)
	response, err := client.ChatsControllerEditMessage(context.Background(), ChatsControllerEditMessageRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChatsControllerGetChatMessage(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.ChatsControllerGetChatMessage(context.Background(), ChatsControllerGetChatMessageRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChatsControllerGetChatMessages(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "[]", false, true)
	response, err := client.ChatsControllerGetChatMessages(context.Background(), ChatsControllerGetChatMessagesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChatsControllerGetChatPicture(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.ChatsControllerGetChatPicture(context.Background(), ChatsControllerGetChatPictureRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChatsControllerGetChats(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "", "", false, true)
	response, err := client.ChatsControllerGetChats(context.Background(), ChatsControllerGetChatsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChatsControllerGetChatsOverview(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "[]", false, true)
	response, err := client.ChatsControllerGetChatsOverview(context.Background(), ChatsControllerGetChatsOverviewRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChatsControllerPinMessage(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", true, true)
	response, err := client.ChatsControllerPinMessage(context.Background(), ChatsControllerPinMessageRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChatsControllerPostChatsOverview(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "application/json", "[]", true, true)
	response, err := client.ChatsControllerPostChatsOverview(context.Background(), ChatsControllerPostChatsOverviewRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChatsControllerReadChatMessages(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "application/json", "{}", false, true)
	response, err := client.ChatsControllerReadChatMessages(context.Background(), ChatsControllerReadChatMessagesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChatsControllerUnarchiveChat(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "application/json", "{}", false, true)
	response, err := client.ChatsControllerUnarchiveChat(context.Background(), ChatsControllerUnarchiveChatRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChatsControllerUnpinMessage(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", false, true)
	response, err := client.ChatsControllerUnpinMessage(context.Background(), ChatsControllerUnpinMessageRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChatsControllerUnreadChat(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "application/json", "{}", false, true)
	response, err := client.ChatsControllerUnreadChat(context.Background(), ChatsControllerUnreadChatRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChattingControllerDEPRECATEDCheckNumberStatus(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.ChattingControllerDEPRECATEDCheckNumberStatus(context.Background(), ChattingControllerDEPRECATEDCheckNumberStatusRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChattingControllerForwardMessage(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "application/json", "{}", true, true)
	response, err := client.ChattingControllerForwardMessage(context.Background(), ChattingControllerForwardMessageRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChattingControllerGetMessages(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "[]", false, true)
	response, err := client.ChattingControllerGetMessages(context.Background(), ChattingControllerGetMessagesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChattingControllerGetNewMessageID(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.ChattingControllerGetNewMessageID(context.Background(), ChattingControllerGetNewMessageIDRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChattingControllerReply(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "application/json", "{}", true, true)
	response, err := client.ChattingControllerReply(context.Background(), ChattingControllerReplyRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChattingControllerSendButtons(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", true, true)
	response, err := client.ChattingControllerSendButtons(context.Background(), ChattingControllerSendButtonsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChattingControllerSendButtonsReply(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", true, true)
	response, err := client.ChattingControllerSendButtonsReply(context.Background(), ChattingControllerSendButtonsReplyRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChattingControllerSendContactVcard(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", true, true)
	response, err := client.ChattingControllerSendContactVcard(context.Background(), ChattingControllerSendContactVcardRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChattingControllerSendFile(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "application/json", "{}", true, true)
	response, err := client.ChattingControllerSendFile(context.Background(), ChattingControllerSendFileRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChattingControllerSendImage(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "application/json", "{}", true, true)
	response, err := client.ChattingControllerSendImage(context.Background(), ChattingControllerSendImageRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChattingControllerSendLinkCustomPreview(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "application/json", "{}", true, true)
	response, err := client.ChattingControllerSendLinkCustomPreview(context.Background(), ChattingControllerSendLinkCustomPreviewRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChattingControllerSendLinkPreviewDEPRECATED(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", true, true)
	response, err := client.ChattingControllerSendLinkPreviewDEPRECATED(context.Background(), ChattingControllerSendLinkPreviewDEPRECATEDRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChattingControllerSendList(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "application/json", "{}", true, true)
	response, err := client.ChattingControllerSendList(context.Background(), ChattingControllerSendListRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChattingControllerSendLocation(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "application/json", "{}", true, true)
	response, err := client.ChattingControllerSendLocation(context.Background(), ChattingControllerSendLocationRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChattingControllerSendPoll(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", true, true)
	response, err := client.ChattingControllerSendPoll(context.Background(), ChattingControllerSendPollRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChattingControllerSendPollVote(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", true, true)
	response, err := client.ChattingControllerSendPollVote(context.Background(), ChattingControllerSendPollVoteRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChattingControllerSendSeen(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "application/json", "{}", true, true)
	response, err := client.ChattingControllerSendSeen(context.Background(), ChattingControllerSendSeenRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChattingControllerSendText(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "application/json", "{}", true, true)
	response, err := client.ChattingControllerSendText(context.Background(), ChattingControllerSendTextRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChattingControllerSendTextGet(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.ChattingControllerSendTextGet(context.Background(), ChattingControllerSendTextGetRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChattingControllerSendVideo(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", true, true)
	response, err := client.ChattingControllerSendVideo(context.Background(), ChattingControllerSendVideoRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChattingControllerSendVoice(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "application/json", "{}", true, true)
	response, err := client.ChattingControllerSendVoice(context.Background(), ChattingControllerSendVoiceRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChattingControllerSetReaction(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "PUT", 200, "application/json", "{}", true, true)
	response, err := client.ChattingControllerSetReaction(context.Background(), ChattingControllerSetReactionRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChattingControllerSetStar(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "PUT", 200, "", "", true, true)
	response, err := client.ChattingControllerSetStar(context.Background(), ChattingControllerSetStarRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChattingControllerStartTyping(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", true, true)
	response, err := client.ChattingControllerStartTyping(context.Background(), ChattingControllerStartTypingRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestChattingControllerStopTyping(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", true, true)
	response, err := client.ChattingControllerStopTyping(context.Background(), ChattingControllerStopTypingRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestContactsControllerBlock(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", true, true)
	response, err := client.ContactsControllerBlock(context.Background(), ContactsControllerBlockRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestContactsControllerCheckExists(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.ContactsControllerCheckExists(context.Background(), ContactsControllerCheckExistsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestContactsControllerGet(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "", "", false, true)
	response, err := client.ContactsControllerGet(context.Background(), ContactsControllerGetRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestContactsControllerGetAbout(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "", "", false, true)
	response, err := client.ContactsControllerGetAbout(context.Background(), ContactsControllerGetAboutRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestContactsControllerGetAll(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "", "", false, true)
	response, err := client.ContactsControllerGetAll(context.Background(), ContactsControllerGetAllRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestContactsControllerGetProfilePicture(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "", "", false, true)
	response, err := client.ContactsControllerGetProfilePicture(context.Background(), ContactsControllerGetProfilePictureRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestContactsControllerUnblock(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", true, true)
	response, err := client.ContactsControllerUnblock(context.Background(), ContactsControllerUnblockRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestContactsSessionControllerGet(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "", "", false, true)
	response, err := client.ContactsSessionControllerGet(context.Background(), ContactsSessionControllerGetRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestContactsSessionControllerPut(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "PUT", 200, "application/json", "{}", true, true)
	response, err := client.ContactsSessionControllerPut(context.Background(), ContactsSessionControllerPutRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestEventsControllerSendEvent(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "application/json", "{}", true, true)
	response, err := client.EventsControllerSendEvent(context.Background(), EventsControllerSendEventRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestGroupsControllerAddParticipants(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 200, "", "", true, true)
	response, err := client.GroupsControllerAddParticipants(context.Background(), GroupsControllerAddParticipantsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestGroupsControllerCreateGroup(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", true, true)
	response, err := client.GroupsControllerCreateGroup(context.Background(), GroupsControllerCreateGroupRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestGroupsControllerDeleteGroup(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "DELETE", 200, "", "", false, true)
	response, err := client.GroupsControllerDeleteGroup(context.Background(), GroupsControllerDeleteGroupRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestGroupsControllerDeletePicture(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "DELETE", 200, "application/json", "{}", false, true)
	response, err := client.GroupsControllerDeletePicture(context.Background(), GroupsControllerDeletePictureRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestGroupsControllerDemoteToAdmin(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 200, "", "", true, true)
	response, err := client.GroupsControllerDemoteToAdmin(context.Background(), GroupsControllerDemoteToAdminRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestGroupsControllerGetChatPicture(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.GroupsControllerGetChatPicture(context.Background(), GroupsControllerGetChatPictureRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestGroupsControllerGetGroup(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "", "", false, true)
	response, err := client.GroupsControllerGetGroup(context.Background(), GroupsControllerGetGroupRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestGroupsControllerGetGroupParticipants(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "[]", false, true)
	response, err := client.GroupsControllerGetGroupParticipants(context.Background(), GroupsControllerGetGroupParticipantsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestGroupsControllerGetGroups(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.GroupsControllerGetGroups(context.Background(), GroupsControllerGetGroupsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestGroupsControllerGetGroupsCount(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.GroupsControllerGetGroupsCount(context.Background(), GroupsControllerGetGroupsCountRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestGroupsControllerGetInfoAdminOnly(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.GroupsControllerGetInfoAdminOnly(context.Background(), GroupsControllerGetInfoAdminOnlyRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestGroupsControllerGetInviteCode(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "\"value\"", false, true)
	response, err := client.GroupsControllerGetInviteCode(context.Background(), GroupsControllerGetInviteCodeRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestGroupsControllerGetMessagesAdminOnly(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.GroupsControllerGetMessagesAdminOnly(context.Background(), GroupsControllerGetMessagesAdminOnlyRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestGroupsControllerGetParticipants(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "", "", false, true)
	response, err := client.GroupsControllerGetParticipants(context.Background(), GroupsControllerGetParticipantsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestGroupsControllerJoinGroup(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 200, "application/json", "{}", true, true)
	response, err := client.GroupsControllerJoinGroup(context.Background(), GroupsControllerJoinGroupRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestGroupsControllerJoinInfoGroup(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.GroupsControllerJoinInfoGroup(context.Background(), GroupsControllerJoinInfoGroupRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestGroupsControllerLeaveGroup(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 200, "", "", false, true)
	response, err := client.GroupsControllerLeaveGroup(context.Background(), GroupsControllerLeaveGroupRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestGroupsControllerPromoteToAdmin(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 200, "", "", true, true)
	response, err := client.GroupsControllerPromoteToAdmin(context.Background(), GroupsControllerPromoteToAdminRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestGroupsControllerRefreshGroups(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 200, "", "", false, true)
	response, err := client.GroupsControllerRefreshGroups(context.Background(), GroupsControllerRefreshGroupsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestGroupsControllerRemoveParticipants(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 200, "", "", true, true)
	response, err := client.GroupsControllerRemoveParticipants(context.Background(), GroupsControllerRemoveParticipantsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestGroupsControllerRevokeInviteCode(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 200, "application/json", "\"value\"", false, true)
	response, err := client.GroupsControllerRevokeInviteCode(context.Background(), GroupsControllerRevokeInviteCodeRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestGroupsControllerSetDescription(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "PUT", 200, "", "", true, true)
	response, err := client.GroupsControllerSetDescription(context.Background(), GroupsControllerSetDescriptionRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestGroupsControllerSetInfoAdminOnly(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "PUT", 200, "", "", true, true)
	response, err := client.GroupsControllerSetInfoAdminOnly(context.Background(), GroupsControllerSetInfoAdminOnlyRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestGroupsControllerSetMessagesAdminOnly(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "PUT", 200, "", "", true, true)
	response, err := client.GroupsControllerSetMessagesAdminOnly(context.Background(), GroupsControllerSetMessagesAdminOnlyRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestGroupsControllerSetPicture(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "PUT", 200, "application/json", "{}", true, true)
	response, err := client.GroupsControllerSetPicture(context.Background(), GroupsControllerSetPictureRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestGroupsControllerSetSubject(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "PUT", 200, "", "", true, true)
	response, err := client.GroupsControllerSetSubject(context.Background(), GroupsControllerSetSubjectRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestHealthControllerCheck(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.HealthControllerCheck(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestLabelsControllerCreate(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "application/json", "{}", true, true)
	response, err := client.LabelsControllerCreate(context.Background(), LabelsControllerCreateRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestLabelsControllerDelete(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "DELETE", 200, "application/json", "{}", false, true)
	response, err := client.LabelsControllerDelete(context.Background(), LabelsControllerDeleteRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestLabelsControllerGetAll(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "[]", false, true)
	response, err := client.LabelsControllerGetAll(context.Background(), LabelsControllerGetAllRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestLabelsControllerGetChatLabels(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "[]", false, true)
	response, err := client.LabelsControllerGetChatLabels(context.Background(), LabelsControllerGetChatLabelsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestLabelsControllerGetChatsByLabel(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "", "", false, true)
	response, err := client.LabelsControllerGetChatsByLabel(context.Background(), LabelsControllerGetChatsByLabelRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestLabelsControllerPutChatLabels(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "PUT", 200, "", "", true, true)
	response, err := client.LabelsControllerPutChatLabels(context.Background(), LabelsControllerPutChatLabelsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestLabelsControllerUpdate(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "PUT", 200, "application/json", "{}", true, true)
	response, err := client.LabelsControllerUpdate(context.Background(), LabelsControllerUpdateRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestLIDsControllerFindLIDByPhoneNumber(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.LIDsControllerFindLIDByPhoneNumber(context.Background(), LIDsControllerFindLIDByPhoneNumberRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestLIDsControllerFindPNByLID(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.LIDsControllerFindPNByLID(context.Background(), LIDsControllerFindPNByLIDRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestLIDsControllerGetAll(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "[]", false, true)
	response, err := client.LIDsControllerGetAll(context.Background(), LIDsControllerGetAllRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestLIDsControllerGetLIDsCount(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.LIDsControllerGetLIDsCount(context.Background(), LIDsControllerGetLIDsCountRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestMcpControllerPost(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", false, false)
	response, err := client.McpControllerPost(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestMediaControllerConvertVideo(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 200, "application/json", "{}", true, true)
	response, err := client.MediaControllerConvertVideo(context.Background(), MediaControllerConvertVideoRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestMediaControllerConvertVoice(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 200, "application/json", "{}", true, true)
	response, err := client.MediaControllerConvertVoice(context.Background(), MediaControllerConvertVoiceRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestPingControllerPing(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, false)
	response, err := client.PingControllerPing(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestPresenceControllerGetPresence(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.PresenceControllerGetPresence(context.Background(), PresenceControllerGetPresenceRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestPresenceControllerGetPresenceAll(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "[]", false, true)
	response, err := client.PresenceControllerGetPresenceAll(context.Background(), PresenceControllerGetPresenceAllRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestPresenceControllerSetPresence(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", true, true)
	response, err := client.PresenceControllerSetPresence(context.Background(), PresenceControllerSetPresenceRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestPresenceControllerSubscribe(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", false, true)
	response, err := client.PresenceControllerSubscribe(context.Background(), PresenceControllerSubscribeRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestProfileControllerDeleteProfilePicture(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "DELETE", 200, "application/json", "{}", false, true)
	response, err := client.ProfileControllerDeleteProfilePicture(context.Background(), ProfileControllerDeleteProfilePictureRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestProfileControllerGetMyProfile(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.ProfileControllerGetMyProfile(context.Background(), ProfileControllerGetMyProfileRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestProfileControllerSetProfileName(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "PUT", 200, "application/json", "{}", true, true)
	response, err := client.ProfileControllerSetProfileName(context.Background(), ProfileControllerSetProfileNameRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestProfileControllerSetProfilePicture(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "PUT", 200, "application/json", "{}", true, true)
	response, err := client.ProfileControllerSetProfilePicture(context.Background(), ProfileControllerSetProfilePictureRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestProfileControllerSetProfileStatus(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "PUT", 200, "application/json", "{}", true, true)
	response, err := client.ProfileControllerSetProfileStatus(context.Background(), ProfileControllerSetProfileStatusRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestScreenshotControllerScreenshot(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.ScreenshotControllerScreenshot(context.Background(), ScreenshotControllerScreenshotRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestServerControllerEnvironment(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.ServerControllerEnvironment(context.Background(), ServerControllerEnvironmentRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestServerControllerGet(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.ServerControllerGet(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestServerControllerStatus(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.ServerControllerStatus(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestServerControllerStop(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "application/json", "{}", true, true)
	response, err := client.ServerControllerStop(context.Background(), ServerControllerStopRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestServerDebugControllerBrowserTrace(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "", "", false, true)
	response, err := client.ServerDebugControllerBrowserTrace(context.Background(), ServerDebugControllerBrowserTraceRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestServerDebugControllerCPUProfile(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "", "", false, true)
	response, err := client.ServerDebugControllerCPUProfile(context.Background(), ServerDebugControllerCPUProfileRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestServerDebugControllerHeapsnapshot(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "", "", false, true)
	response, err := client.ServerDebugControllerHeapsnapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestSessionsControllerDEPRACATEDStart(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "application/json", "{}", true, true)
	response, err := client.SessionsControllerDEPRACATEDStart(context.Background(), SessionsControllerDEPRACATEDStartRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestSessionsControllerDEPRECATEDLogout(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", true, true)
	response, err := client.SessionsControllerDEPRECATEDLogout(context.Background(), SessionsControllerDEPRECATEDLogoutRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestSessionsControllerDEPRECATEDStop(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", true, true)
	response, err := client.SessionsControllerDEPRECATEDStop(context.Background(), SessionsControllerDEPRECATEDStopRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestSessionsControllerCreate(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "application/json", "{}", true, true)
	response, err := client.SessionsControllerCreate(context.Background(), SessionsControllerCreateRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestSessionsControllerDelete(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "DELETE", 200, "", "", false, true)
	response, err := client.SessionsControllerDelete(context.Background(), SessionsControllerDeleteRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestSessionsControllerGet(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.SessionsControllerGet(context.Background(), SessionsControllerGetRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestSessionsControllerGetMe(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.SessionsControllerGetMe(context.Background(), SessionsControllerGetMeRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestSessionsControllerList(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "[]", false, true)
	response, err := client.SessionsControllerList(context.Background(), SessionsControllerListRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestSessionsControllerLogout(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "application/json", "{}", false, true)
	response, err := client.SessionsControllerLogout(context.Background(), SessionsControllerLogoutRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestSessionsControllerRestart(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "application/json", "{}", false, true)
	response, err := client.SessionsControllerRestart(context.Background(), SessionsControllerRestartRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestSessionsControllerStart(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "application/json", "{}", false, true)
	response, err := client.SessionsControllerStart(context.Background(), SessionsControllerStartRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestSessionsControllerStop(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "application/json", "{}", false, true)
	response, err := client.SessionsControllerStop(context.Background(), SessionsControllerStopRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestSessionsControllerUpdate(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "PUT", 200, "application/json", "{}", true, true)
	response, err := client.SessionsControllerUpdate(context.Background(), SessionsControllerUpdateRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestStatusControllerDeleteStatus(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", true, true)
	response, err := client.StatusControllerDeleteStatus(context.Background(), StatusControllerDeleteStatusRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestStatusControllerGetNewMessageID(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.StatusControllerGetNewMessageID(context.Background(), StatusControllerGetNewMessageIDRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestStatusControllerSendImageStatus(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", true, true)
	response, err := client.StatusControllerSendImageStatus(context.Background(), StatusControllerSendImageStatusRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestStatusControllerSendTextStatus(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", true, true)
	response, err := client.StatusControllerSendTextStatus(context.Background(), StatusControllerSendTextStatusRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestStatusControllerSendVideoStatus(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", true, true)
	response, err := client.StatusControllerSendVideoStatus(context.Background(), StatusControllerSendVideoStatusRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestStatusControllerSendVoiceStatus(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "POST", 201, "", "", true, true)
	response, err := client.StatusControllerSendVoiceStatus(context.Background(), StatusControllerSendVoiceStatusRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestVersionControllerGet(t *testing.T) {
	t.Parallel()
	client := operationTestClient(t, "GET", 200, "application/json", "{}", false, true)
	response, err := client.VersionControllerGet(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}
