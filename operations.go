// Code generated from internal/spec/openapi.json; DO NOT EDIT.
package wahago

import (
	"context"
	"net/http"
	"net/url"
	"strings"
)

// OperationMetadata identifies one operation in the bundled contract.
type OperationMetadata struct{ OperationID, Method, Path string }

// Operations lists every operation implemented by Client.
var Operations = []OperationMetadata{
	{OperationID: "ApiKeysController_control", Method: "POST", Path: "/api/keys/control"},
	{OperationID: "ApiKeysController_create", Method: "POST", Path: "/api/keys"},
	{OperationID: "ApiKeysController_delete", Method: "DELETE", Path: "/api/keys/{id}"},
	{OperationID: "ApiKeysController_list", Method: "GET", Path: "/api/keys"},
	{OperationID: "ApiKeysController_media", Method: "POST", Path: "/api/keys/media"},
	{OperationID: "ApiKeysController_update", Method: "PUT", Path: "/api/keys/{id}"},
	{OperationID: "AppsController_create", Method: "POST", Path: "/api/apps"},
	{OperationID: "AppsController_delete", Method: "DELETE", Path: "/api/apps/{id}"},
	{OperationID: "AppsController_get", Method: "GET", Path: "/api/apps/{id}"},
	{OperationID: "AppsController_list", Method: "GET", Path: "/api/apps"},
	{OperationID: "AppsController_update", Method: "PUT", Path: "/api/apps/{id}"},
	{OperationID: "AuthController_confirmPasskey", Method: "POST", Path: "/api/{session}/auth/passkey/confirm"},
	{OperationID: "AuthController_getPasskeyChallenge", Method: "GET", Path: "/api/{session}/auth/passkey/challenge"},
	{OperationID: "AuthController_getPasskeyConfirmation", Method: "GET", Path: "/api/{session}/auth/passkey/confirmation"},
	{OperationID: "AuthController_getQR", Method: "GET", Path: "/api/{session}/auth/qr"},
	{OperationID: "AuthController_requestCode", Method: "POST", Path: "/api/{session}/auth/request-code"},
	{OperationID: "AuthController_submitPasskey", Method: "POST", Path: "/api/{session}/auth/passkey"},
	{OperationID: "CallsController_rejectCall", Method: "POST", Path: "/api/{session}/calls/reject"},
	{OperationID: "ChannelsController_create", Method: "POST", Path: "/api/{session}/channels"},
	{OperationID: "ChannelsController_delete", Method: "DELETE", Path: "/api/{session}/channels/{id}"},
	{OperationID: "ChannelsController_follow", Method: "POST", Path: "/api/{session}/channels/{id}/follow"},
	{OperationID: "ChannelsController_get", Method: "GET", Path: "/api/{session}/channels/{id}"},
	{OperationID: "ChannelsController_getSearchCategories", Method: "GET", Path: "/api/{session}/channels/search/categories"},
	{OperationID: "ChannelsController_getSearchCountries", Method: "GET", Path: "/api/{session}/channels/search/countries"},
	{OperationID: "ChannelsController_getSearchViews", Method: "GET", Path: "/api/{session}/channels/search/views"},
	{OperationID: "ChannelsController_list", Method: "GET", Path: "/api/{session}/channels"},
	{OperationID: "ChannelsController_mute", Method: "POST", Path: "/api/{session}/channels/{id}/mute"},
	{OperationID: "ChannelsController_previewChannelMessages", Method: "GET", Path: "/api/{session}/channels/{id}/messages/preview"},
	{OperationID: "ChannelsController_searchByText", Method: "POST", Path: "/api/{session}/channels/search/by-text"},
	{OperationID: "ChannelsController_searchByView", Method: "POST", Path: "/api/{session}/channels/search/by-view"},
	{OperationID: "ChannelsController_unfollow", Method: "POST", Path: "/api/{session}/channels/{id}/unfollow"},
	{OperationID: "ChannelsController_unmute", Method: "POST", Path: "/api/{session}/channels/{id}/unmute"},
	{OperationID: "ChatsController_archiveChat", Method: "POST", Path: "/api/{session}/chats/{chatId}/archive"},
	{OperationID: "ChatsController_clearMessages", Method: "DELETE", Path: "/api/{session}/chats/{chatId}/messages"},
	{OperationID: "ChatsController_deleteChat", Method: "DELETE", Path: "/api/{session}/chats/{chatId}"},
	{OperationID: "ChatsController_deleteMessage", Method: "DELETE", Path: "/api/{session}/chats/{chatId}/messages/{messageId}"},
	{OperationID: "ChatsController_editMessage", Method: "PUT", Path: "/api/{session}/chats/{chatId}/messages/{messageId}"},
	{OperationID: "ChatsController_getChatMessage", Method: "GET", Path: "/api/{session}/chats/{chatId}/messages/{messageId}"},
	{OperationID: "ChatsController_getChatMessages", Method: "GET", Path: "/api/{session}/chats/{chatId}/messages"},
	{OperationID: "ChatsController_getChatPicture", Method: "GET", Path: "/api/{session}/chats/{chatId}/picture"},
	{OperationID: "ChatsController_getChats", Method: "GET", Path: "/api/{session}/chats"},
	{OperationID: "ChatsController_getChatsOverview", Method: "GET", Path: "/api/{session}/chats/overview"},
	{OperationID: "ChatsController_pinMessage", Method: "POST", Path: "/api/{session}/chats/{chatId}/messages/{messageId}/pin"},
	{OperationID: "ChatsController_postChatsOverview", Method: "POST", Path: "/api/{session}/chats/overview"},
	{OperationID: "ChatsController_readChatMessages", Method: "POST", Path: "/api/{session}/chats/{chatId}/messages/read"},
	{OperationID: "ChatsController_unarchiveChat", Method: "POST", Path: "/api/{session}/chats/{chatId}/unarchive"},
	{OperationID: "ChatsController_unpinMessage", Method: "POST", Path: "/api/{session}/chats/{chatId}/messages/{messageId}/unpin"},
	{OperationID: "ChatsController_unreadChat", Method: "POST", Path: "/api/{session}/chats/{chatId}/unread"},
	{OperationID: "ChattingController_DEPRECATED_checkNumberStatus", Method: "GET", Path: "/api/checkNumberStatus"},
	{OperationID: "ChattingController_forwardMessage", Method: "POST", Path: "/api/forwardMessage"},
	{OperationID: "ChattingController_getMessages", Method: "GET", Path: "/api/messages"},
	{OperationID: "ChattingController_getNewMessageId", Method: "GET", Path: "/api/{session}/new-message-id"},
	{OperationID: "ChattingController_reply", Method: "POST", Path: "/api/reply"},
	{OperationID: "ChattingController_sendButtons", Method: "POST", Path: "/api/sendButtons"},
	{OperationID: "ChattingController_sendButtonsReply", Method: "POST", Path: "/api/send/buttons/reply"},
	{OperationID: "ChattingController_sendContactVcard", Method: "POST", Path: "/api/sendContactVcard"},
	{OperationID: "ChattingController_sendFile", Method: "POST", Path: "/api/sendFile"},
	{OperationID: "ChattingController_sendImage", Method: "POST", Path: "/api/sendImage"},
	{OperationID: "ChattingController_sendLinkCustomPreview", Method: "POST", Path: "/api/send/link-custom-preview"},
	{OperationID: "ChattingController_sendLinkPreview_DEPRECATED", Method: "POST", Path: "/api/sendLinkPreview"},
	{OperationID: "ChattingController_sendList", Method: "POST", Path: "/api/sendList"},
	{OperationID: "ChattingController_sendLocation", Method: "POST", Path: "/api/sendLocation"},
	{OperationID: "ChattingController_sendPoll", Method: "POST", Path: "/api/sendPoll"},
	{OperationID: "ChattingController_sendPollVote", Method: "POST", Path: "/api/sendPollVote"},
	{OperationID: "ChattingController_sendSeen", Method: "POST", Path: "/api/sendSeen"},
	{OperationID: "ChattingController_sendText", Method: "POST", Path: "/api/sendText"},
	{OperationID: "ChattingController_sendTextGet", Method: "GET", Path: "/api/sendText"},
	{OperationID: "ChattingController_sendVideo", Method: "POST", Path: "/api/sendVideo"},
	{OperationID: "ChattingController_sendVoice", Method: "POST", Path: "/api/sendVoice"},
	{OperationID: "ChattingController_setReaction", Method: "PUT", Path: "/api/reaction"},
	{OperationID: "ChattingController_setStar", Method: "PUT", Path: "/api/star"},
	{OperationID: "ChattingController_startTyping", Method: "POST", Path: "/api/startTyping"},
	{OperationID: "ChattingController_stopTyping", Method: "POST", Path: "/api/stopTyping"},
	{OperationID: "ContactsController_block", Method: "POST", Path: "/api/contacts/block"},
	{OperationID: "ContactsController_checkExists", Method: "GET", Path: "/api/contacts/check-exists"},
	{OperationID: "ContactsController_get", Method: "GET", Path: "/api/contacts"},
	{OperationID: "ContactsController_getAbout", Method: "GET", Path: "/api/contacts/about"},
	{OperationID: "ContactsController_getAll", Method: "GET", Path: "/api/contacts/all"},
	{OperationID: "ContactsController_getProfilePicture", Method: "GET", Path: "/api/contacts/profile-picture"},
	{OperationID: "ContactsController_unblock", Method: "POST", Path: "/api/contacts/unblock"},
	{OperationID: "ContactsSessionController_get", Method: "GET", Path: "/api/{session}/contacts/{id}"},
	{OperationID: "ContactsSessionController_put", Method: "PUT", Path: "/api/{session}/contacts/{chatId}"},
	{OperationID: "EventsController_sendEvent", Method: "POST", Path: "/api/{session}/events"},
	{OperationID: "GroupsController_addParticipants", Method: "POST", Path: "/api/{session}/groups/{id}/participants/add"},
	{OperationID: "GroupsController_createGroup", Method: "POST", Path: "/api/{session}/groups"},
	{OperationID: "GroupsController_deleteGroup", Method: "DELETE", Path: "/api/{session}/groups/{id}"},
	{OperationID: "GroupsController_deletePicture", Method: "DELETE", Path: "/api/{session}/groups/{id}/picture"},
	{OperationID: "GroupsController_demoteToAdmin", Method: "POST", Path: "/api/{session}/groups/{id}/admin/demote"},
	{OperationID: "GroupsController_getChatPicture", Method: "GET", Path: "/api/{session}/groups/{id}/picture"},
	{OperationID: "GroupsController_getGroup", Method: "GET", Path: "/api/{session}/groups/{id}"},
	{OperationID: "GroupsController_getGroupParticipants", Method: "GET", Path: "/api/{session}/groups/{id}/participants/v2"},
	{OperationID: "GroupsController_getGroups", Method: "GET", Path: "/api/{session}/groups"},
	{OperationID: "GroupsController_getGroupsCount", Method: "GET", Path: "/api/{session}/groups/count"},
	{OperationID: "GroupsController_getInfoAdminOnly", Method: "GET", Path: "/api/{session}/groups/{id}/settings/security/info-admin-only"},
	{OperationID: "GroupsController_getInviteCode", Method: "GET", Path: "/api/{session}/groups/{id}/invite-code"},
	{OperationID: "GroupsController_getMessagesAdminOnly", Method: "GET", Path: "/api/{session}/groups/{id}/settings/security/messages-admin-only"},
	{OperationID: "GroupsController_getParticipants", Method: "GET", Path: "/api/{session}/groups/{id}/participants"},
	{OperationID: "GroupsController_joinGroup", Method: "POST", Path: "/api/{session}/groups/join"},
	{OperationID: "GroupsController_joinInfoGroup", Method: "GET", Path: "/api/{session}/groups/join-info"},
	{OperationID: "GroupsController_leaveGroup", Method: "POST", Path: "/api/{session}/groups/{id}/leave"},
	{OperationID: "GroupsController_promoteToAdmin", Method: "POST", Path: "/api/{session}/groups/{id}/admin/promote"},
	{OperationID: "GroupsController_refreshGroups", Method: "POST", Path: "/api/{session}/groups/refresh"},
	{OperationID: "GroupsController_removeParticipants", Method: "POST", Path: "/api/{session}/groups/{id}/participants/remove"},
	{OperationID: "GroupsController_revokeInviteCode", Method: "POST", Path: "/api/{session}/groups/{id}/invite-code/revoke"},
	{OperationID: "GroupsController_setDescription", Method: "PUT", Path: "/api/{session}/groups/{id}/description"},
	{OperationID: "GroupsController_setInfoAdminOnly", Method: "PUT", Path: "/api/{session}/groups/{id}/settings/security/info-admin-only"},
	{OperationID: "GroupsController_setMessagesAdminOnly", Method: "PUT", Path: "/api/{session}/groups/{id}/settings/security/messages-admin-only"},
	{OperationID: "GroupsController_setPicture", Method: "PUT", Path: "/api/{session}/groups/{id}/picture"},
	{OperationID: "GroupsController_setSubject", Method: "PUT", Path: "/api/{session}/groups/{id}/subject"},
	{OperationID: "HealthController_check", Method: "GET", Path: "/health"},
	{OperationID: "LabelsController_create", Method: "POST", Path: "/api/{session}/labels"},
	{OperationID: "LabelsController_delete", Method: "DELETE", Path: "/api/{session}/labels/{labelId}"},
	{OperationID: "LabelsController_getAll", Method: "GET", Path: "/api/{session}/labels"},
	{OperationID: "LabelsController_getChatLabels", Method: "GET", Path: "/api/{session}/labels/chats/{chatId}"},
	{OperationID: "LabelsController_getChatsByLabel", Method: "GET", Path: "/api/{session}/labels/{labelId}/chats"},
	{OperationID: "LabelsController_putChatLabels", Method: "PUT", Path: "/api/{session}/labels/chats/{chatId}"},
	{OperationID: "LabelsController_update", Method: "PUT", Path: "/api/{session}/labels/{labelId}"},
	{OperationID: "LidsController_findLIDByPhoneNumber", Method: "GET", Path: "/api/{session}/lids/pn/{phoneNumber}"},
	{OperationID: "LidsController_findPNByLid", Method: "GET", Path: "/api/{session}/lids/{lid}"},
	{OperationID: "LidsController_getAll", Method: "GET", Path: "/api/{session}/lids"},
	{OperationID: "LidsController_getLidsCount", Method: "GET", Path: "/api/{session}/lids/count"},
	{OperationID: "McpController_post", Method: "POST", Path: "/mcp"},
	{OperationID: "MediaController_convertVideo", Method: "POST", Path: "/api/{session}/media/convert/video"},
	{OperationID: "MediaController_convertVoice", Method: "POST", Path: "/api/{session}/media/convert/voice"},
	{OperationID: "PingController_ping", Method: "GET", Path: "/ping"},
	{OperationID: "PresenceController_getPresence", Method: "GET", Path: "/api/{session}/presence/{chatId}"},
	{OperationID: "PresenceController_getPresenceAll", Method: "GET", Path: "/api/{session}/presence"},
	{OperationID: "PresenceController_setPresence", Method: "POST", Path: "/api/{session}/presence"},
	{OperationID: "PresenceController_subscribe", Method: "POST", Path: "/api/{session}/presence/{chatId}/subscribe"},
	{OperationID: "ProfileController_deleteProfilePicture", Method: "DELETE", Path: "/api/{session}/profile/picture"},
	{OperationID: "ProfileController_getMyProfile", Method: "GET", Path: "/api/{session}/profile"},
	{OperationID: "ProfileController_setProfileName", Method: "PUT", Path: "/api/{session}/profile/name"},
	{OperationID: "ProfileController_setProfilePicture", Method: "PUT", Path: "/api/{session}/profile/picture"},
	{OperationID: "ProfileController_setProfileStatus", Method: "PUT", Path: "/api/{session}/profile/status"},
	{OperationID: "ScreenshotController_screenshot", Method: "GET", Path: "/api/screenshot"},
	{OperationID: "ServerController_environment", Method: "GET", Path: "/api/server/environment"},
	{OperationID: "ServerController_get", Method: "GET", Path: "/api/server/version"},
	{OperationID: "ServerController_status", Method: "GET", Path: "/api/server/status"},
	{OperationID: "ServerController_stop", Method: "POST", Path: "/api/server/stop"},
	{OperationID: "ServerDebugController_browserTrace", Method: "GET", Path: "/api/server/debug/browser/trace/{session}"},
	{OperationID: "ServerDebugController_cpuProfile", Method: "GET", Path: "/api/server/debug/cpu"},
	{OperationID: "ServerDebugController_heapsnapshot", Method: "GET", Path: "/api/server/debug/heapsnapshot"},
	{OperationID: "SessionsController_DEPRACATED_start", Method: "POST", Path: "/api/sessions/start"},
	{OperationID: "SessionsController_DEPRECATED_logout", Method: "POST", Path: "/api/sessions/logout"},
	{OperationID: "SessionsController_DEPRECATED_stop", Method: "POST", Path: "/api/sessions/stop"},
	{OperationID: "SessionsController_create", Method: "POST", Path: "/api/sessions"},
	{OperationID: "SessionsController_delete", Method: "DELETE", Path: "/api/sessions/{session}"},
	{OperationID: "SessionsController_get", Method: "GET", Path: "/api/sessions/{session}"},
	{OperationID: "SessionsController_getMe", Method: "GET", Path: "/api/sessions/{session}/me"},
	{OperationID: "SessionsController_list", Method: "GET", Path: "/api/sessions"},
	{OperationID: "SessionsController_logout", Method: "POST", Path: "/api/sessions/{session}/logout"},
	{OperationID: "SessionsController_restart", Method: "POST", Path: "/api/sessions/{session}/restart"},
	{OperationID: "SessionsController_start", Method: "POST", Path: "/api/sessions/{session}/start"},
	{OperationID: "SessionsController_stop", Method: "POST", Path: "/api/sessions/{session}/stop"},
	{OperationID: "SessionsController_update", Method: "PUT", Path: "/api/sessions/{session}"},
	{OperationID: "StatusController_deleteStatus", Method: "POST", Path: "/api/{session}/status/delete"},
	{OperationID: "StatusController_getNewMessageId", Method: "GET", Path: "/api/{session}/status/new-message-id"},
	{OperationID: "StatusController_sendImageStatus", Method: "POST", Path: "/api/{session}/status/image"},
	{OperationID: "StatusController_sendTextStatus", Method: "POST", Path: "/api/{session}/status/text"},
	{OperationID: "StatusController_sendVideoStatus", Method: "POST", Path: "/api/{session}/status/video"},
	{OperationID: "StatusController_sendVoiceStatus", Method: "POST", Path: "/api/{session}/status/voice"},
	{OperationID: "VersionController_get", Method: "GET", Path: "/api/version"},
}

// APIKeysControllerControlRequest contains all path, query, and body inputs for ApiKeysController_control.
type APIKeysControllerControlRequest struct {
	Body ScopedAPIKeyRequest
}

// APIKeysControllerControlResponse contains every response variant declared for ApiKeysController_control.
type APIKeysControllerControlResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON201      *APIKeyDTO
}

// APIKeysControllerControl Create or get a control-only API key for a session.
func (c *Client) APIKeysControllerControl(ctx context.Context, request APIKeysControllerControlRequest) (*APIKeysControllerControlResponse, error) {
	path := RouteAPIKeysControllerControl
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &APIKeysControllerControlResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		var decoded APIKeyDTO
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON201 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// APIKeysControllerCreateRequest contains all path, query, and body inputs for ApiKeysController_create.
type APIKeysControllerCreateRequest struct {
	Body APIKeyRequest
}

// APIKeysControllerCreateResponse contains every response variant declared for ApiKeysController_create.
type APIKeysControllerCreateResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON201      *APIKeyDTO
}

// APIKeysControllerCreate Create a new API key.
func (c *Client) APIKeysControllerCreate(ctx context.Context, request APIKeysControllerCreateRequest) (*APIKeysControllerCreateResponse, error) {
	path := RouteAPIKeysControllerCreate
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &APIKeysControllerCreateResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		var decoded APIKeyDTO
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON201 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// APIKeysControllerDeleteRequest contains all path, query, and body inputs for ApiKeysController_delete.
type APIKeysControllerDeleteRequest struct {
	ID string
}

// APIKeysControllerDeleteResponse contains every response variant declared for ApiKeysController_delete.
type APIKeysControllerDeleteResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// APIKeysControllerDelete Delete an API key.
func (c *Client) APIKeysControllerDelete(ctx context.Context, request APIKeysControllerDeleteRequest) (*APIKeysControllerDeleteResponse, error) {
	path := RouteAPIKeysControllerDelete
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	raw, err := c.do(ctx, "DELETE", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &APIKeysControllerDeleteResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("DELETE", path, raw)
	}
}

// APIKeysControllerListResponse contains every response variant declared for ApiKeysController_list.
type APIKeysControllerListResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *[]APIKeyDTO
}

// APIKeysControllerList Get all API keys.
func (c *Client) APIKeysControllerList(ctx context.Context) (*APIKeysControllerListResponse, error) {
	path := RouteAPIKeysControllerList
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &APIKeysControllerListResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded []APIKeyDTO
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// APIKeysControllerMediaRequest contains all path, query, and body inputs for ApiKeysController_media.
type APIKeysControllerMediaRequest struct {
	Body ScopedAPIKeyRequest
}

// APIKeysControllerMediaResponse contains every response variant declared for ApiKeysController_media.
type APIKeysControllerMediaResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON201      *APIKeyDTO
}

// APIKeysControllerMedia Create or get a media-download-only API key for a session.
func (c *Client) APIKeysControllerMedia(ctx context.Context, request APIKeysControllerMediaRequest) (*APIKeysControllerMediaResponse, error) {
	path := RouteAPIKeysControllerMedia
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &APIKeysControllerMediaResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		var decoded APIKeyDTO
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON201 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// APIKeysControllerUpdateRequest contains all path, query, and body inputs for ApiKeysController_update.
type APIKeysControllerUpdateRequest struct {
	ID   string
	Body APIKeyRequest
}

// APIKeysControllerUpdateResponse contains every response variant declared for ApiKeysController_update.
type APIKeysControllerUpdateResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *APIKeyDTO
}

// APIKeysControllerUpdate Update an API key.
func (c *Client) APIKeysControllerUpdate(ctx context.Context, request APIKeysControllerUpdateRequest) (*APIKeysControllerUpdateResponse, error) {
	path := RouteAPIKeysControllerUpdate
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	raw, err := c.do(ctx, "PUT", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &APIKeysControllerUpdateResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded APIKeyDTO
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("PUT", path, raw)
	}
}

// AppsControllerCreateRequest contains all path, query, and body inputs for AppsController_create.
type AppsControllerCreateRequest struct {
	Body App
}

// AppsControllerCreateResponse contains every response variant declared for AppsController_create.
type AppsControllerCreateResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// AppsControllerCreate Create a new app.
func (c *Client) AppsControllerCreate(ctx context.Context, request AppsControllerCreateRequest) (*AppsControllerCreateResponse, error) {
	path := RouteAppsControllerCreate
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &AppsControllerCreateResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// AppsControllerDeleteRequest contains all path, query, and body inputs for AppsController_delete.
type AppsControllerDeleteRequest struct {
	ID string
}

// AppsControllerDeleteResponse contains every response variant declared for AppsController_delete.
type AppsControllerDeleteResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// AppsControllerDelete Delete an app.
func (c *Client) AppsControllerDelete(ctx context.Context, request AppsControllerDeleteRequest) (*AppsControllerDeleteResponse, error) {
	path := RouteAppsControllerDelete
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	raw, err := c.do(ctx, "DELETE", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &AppsControllerDeleteResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("DELETE", path, raw)
	}
}

// AppsControllerGetRequest contains all path, query, and body inputs for AppsController_get.
type AppsControllerGetRequest struct {
	ID string
}

// AppsControllerGetResponse contains every response variant declared for AppsController_get.
type AppsControllerGetResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// AppsControllerGet Get app by ID.
func (c *Client) AppsControllerGet(ctx context.Context, request AppsControllerGetRequest) (*AppsControllerGetResponse, error) {
	path := RouteAppsControllerGet
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &AppsControllerGetResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// AppsControllerListRequest contains all path, query, and body inputs for AppsController_list.
type AppsControllerListRequest struct {
	// Session Session name to list apps for.
	Session string
}

// AppsControllerListResponse contains every response variant declared for AppsController_list.
type AppsControllerListResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// AppsControllerList List all apps for a session.
func (c *Client) AppsControllerList(ctx context.Context, request AppsControllerListRequest) (*AppsControllerListResponse, error) {
	path := RouteAppsControllerList
	query := url.Values{}
	query.Add("session", formatParameter(request.Session))
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &AppsControllerListResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// AppsControllerUpdateRequest contains all path, query, and body inputs for AppsController_update.
type AppsControllerUpdateRequest struct {
	ID   string
	Body App
}

// AppsControllerUpdateResponse contains every response variant declared for AppsController_update.
type AppsControllerUpdateResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// AppsControllerUpdate Update an existing app.
func (c *Client) AppsControllerUpdate(ctx context.Context, request AppsControllerUpdateRequest) (*AppsControllerUpdateResponse, error) {
	path := RouteAppsControllerUpdate
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	raw, err := c.do(ctx, "PUT", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &AppsControllerUpdateResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("PUT", path, raw)
	}
}

// AuthControllerConfirmPasskeyRequest contains all path, query, and body inputs for AuthController_confirmPasskey.
type AuthControllerConfirmPasskeyRequest struct {
	// Session Session name.
	Session string
}

// AuthControllerConfirmPasskeyResponse contains every response variant declared for AuthController_confirmPasskey.
type AuthControllerConfirmPasskeyResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// AuthControllerConfirmPasskey Confirm passkey pairing (only needed for the manual code case).
func (c *Client) AuthControllerConfirmPasskey(ctx context.Context, request AuthControllerConfirmPasskeyRequest) (*AuthControllerConfirmPasskeyResponse, error) {
	path := RouteAuthControllerConfirmPasskey
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &AuthControllerConfirmPasskeyResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// AuthControllerGetPasskeyChallengeRequest contains all path, query, and body inputs for AuthController_getPasskeyChallenge.
type AuthControllerGetPasskeyChallengeRequest struct {
	// Session Session name.
	Session string
}

// AuthControllerGetPasskeyChallengeResponse contains every response variant declared for AuthController_getPasskeyChallenge.
type AuthControllerGetPasskeyChallengeResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *PasskeyChallenge
}

// AuthControllerGetPasskeyChallenge Get the pending passkey (WebAuthn) challenge.
func (c *Client) AuthControllerGetPasskeyChallenge(ctx context.Context, request AuthControllerGetPasskeyChallengeRequest) (*AuthControllerGetPasskeyChallengeResponse, error) {
	path := RouteAuthControllerGetPasskeyChallenge
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &AuthControllerGetPasskeyChallengeResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded PasskeyChallenge
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// AuthControllerGetPasskeyConfirmationRequest contains all path, query, and body inputs for AuthController_getPasskeyConfirmation.
type AuthControllerGetPasskeyConfirmationRequest struct {
	// Session Session name.
	Session string
}

// AuthControllerGetPasskeyConfirmationResponse contains every response variant declared for AuthController_getPasskeyConfirmation.
type AuthControllerGetPasskeyConfirmationResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *PasskeyConfirmationResponse
}

// AuthControllerGetPasskeyConfirmation Get the pending passkey confirmation code.
func (c *Client) AuthControllerGetPasskeyConfirmation(ctx context.Context, request AuthControllerGetPasskeyConfirmationRequest) (*AuthControllerGetPasskeyConfirmationResponse, error) {
	path := RouteAuthControllerGetPasskeyConfirmation
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &AuthControllerGetPasskeyConfirmationResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded PasskeyConfirmationResponse
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// AuthControllerGetQRRequest contains all path, query, and body inputs for AuthController_getQR.
type AuthControllerGetQRRequest struct {
	// Session Session name.
	Session string
	Format  AuthControllerGetQRRequestFormat
}

// AuthControllerGetQRResponse contains every response variant declared for AuthController_getQR.
type AuthControllerGetQRResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *JSONUnion
	Binary200    []byte
}

// AuthControllerGetQR Get QR code for pairing WhatsApp API.
func (c *Client) AuthControllerGetQR(ctx context.Context, request AuthControllerGetQRRequest) (*AuthControllerGetQRResponse, error) {
	path := RouteAuthControllerGetQR
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	query.Add("format", formatParameter(request.Format))
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &AuthControllerGetQRResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		if strings.HasPrefix(result.ContentType, MediaTypeJSON) {
			var decoded JSONUnion
			if err := decodeJSON(raw.body, &decoded); err != nil {
				return nil, err
			}
			result.JSON200 = &decoded
		} else {
			result.Binary200 = append([]byte(nil), raw.body...)
		}
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// AuthControllerRequestCodeRequest contains all path, query, and body inputs for AuthController_requestCode.
type AuthControllerRequestCodeRequest struct {
	// Session Session name.
	Session string
	Body    RequestCodeRequest
}

// AuthControllerRequestCodeResponse contains every response variant declared for AuthController_requestCode.
type AuthControllerRequestCodeResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// AuthControllerRequestCode Request authentication code.
func (c *Client) AuthControllerRequestCode(ctx context.Context, request AuthControllerRequestCodeRequest) (*AuthControllerRequestCodeResponse, error) {
	path := RouteAuthControllerRequestCode
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &AuthControllerRequestCodeResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// AuthControllerSubmitPasskeyRequest contains all path, query, and body inputs for AuthController_submitPasskey.
type AuthControllerSubmitPasskeyRequest struct {
	// Session Session name.
	Session string
	Body    PasskeyAssertionRequest
}

// AuthControllerSubmitPasskeyResponse contains every response variant declared for AuthController_submitPasskey.
type AuthControllerSubmitPasskeyResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// AuthControllerSubmitPasskey Submit a WebAuthn passkey assertion to finish pairing.
func (c *Client) AuthControllerSubmitPasskey(ctx context.Context, request AuthControllerSubmitPasskeyRequest) (*AuthControllerSubmitPasskeyResponse, error) {
	path := RouteAuthControllerSubmitPasskey
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &AuthControllerSubmitPasskeyResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// CallsControllerRejectCallRequest contains all path, query, and body inputs for CallsController_rejectCall.
type CallsControllerRejectCallRequest struct {
	// Session Session name.
	Session string
	Body    RejectCallRequest
}

// CallsControllerRejectCallResponse contains every response variant declared for CallsController_rejectCall.
type CallsControllerRejectCallResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// CallsControllerRejectCall Reject incoming call.
func (c *Client) CallsControllerRejectCall(ctx context.Context, request CallsControllerRejectCallRequest) (*CallsControllerRejectCallResponse, error) {
	path := RouteCallsControllerRejectCall
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &CallsControllerRejectCallResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChannelsControllerCreateRequest contains all path, query, and body inputs for ChannelsController_create.
type ChannelsControllerCreateRequest struct {
	// Session Session name.
	Session string
	Body    CreateChannelRequest
}

// ChannelsControllerCreateResponse contains every response variant declared for ChannelsController_create.
type ChannelsControllerCreateResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON201      *Channel
}

// ChannelsControllerCreate Create a new channel.
func (c *Client) ChannelsControllerCreate(ctx context.Context, request ChannelsControllerCreateRequest) (*ChannelsControllerCreateResponse, error) {
	path := RouteChannelsControllerCreate
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ChannelsControllerCreateResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		var decoded Channel
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON201 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChannelsControllerDeleteRequest contains all path, query, and body inputs for ChannelsController_delete.
type ChannelsControllerDeleteRequest struct {
	// Session Session name.
	Session string
	// ID WhatsApp Channel ID.
	ID string
}

// ChannelsControllerDeleteResponse contains every response variant declared for ChannelsController_delete.
type ChannelsControllerDeleteResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ChannelsControllerDelete Delete the channel.
func (c *Client) ChannelsControllerDelete(ctx context.Context, request ChannelsControllerDeleteRequest) (*ChannelsControllerDeleteResponse, error) {
	path := RouteChannelsControllerDelete
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	raw, err := c.do(ctx, "DELETE", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ChannelsControllerDeleteResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("DELETE", path, raw)
	}
}

// ChannelsControllerFollowRequest contains all path, query, and body inputs for ChannelsController_follow.
type ChannelsControllerFollowRequest struct {
	// Session Session name.
	Session string
	// ID WhatsApp Channel ID.
	ID string
}

// ChannelsControllerFollowResponse contains every response variant declared for ChannelsController_follow.
type ChannelsControllerFollowResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ChannelsControllerFollow Follow the channel.
func (c *Client) ChannelsControllerFollow(ctx context.Context, request ChannelsControllerFollowRequest) (*ChannelsControllerFollowResponse, error) {
	path := RouteChannelsControllerFollow
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ChannelsControllerFollowResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChannelsControllerGetRequest contains all path, query, and body inputs for ChannelsController_get.
type ChannelsControllerGetRequest struct {
	// Session Session name.
	Session string
	// ID WhatsApp Channel ID or invite code from invite link https://www.whatsapp.com/channel/11111.
	ID string
}

// ChannelsControllerGetResponse contains every response variant declared for ChannelsController_get.
type ChannelsControllerGetResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *Channel
}

// ChannelsControllerGet Get the channel info.
func (c *Client) ChannelsControllerGet(ctx context.Context, request ChannelsControllerGetRequest) (*ChannelsControllerGetResponse, error) {
	path := RouteChannelsControllerGet
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ChannelsControllerGetResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded Channel
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// ChannelsControllerGetSearchCategoriesRequest contains all path, query, and body inputs for ChannelsController_getSearchCategories.
type ChannelsControllerGetSearchCategoriesRequest struct {
	// Session Session name.
	Session string
}

// ChannelsControllerGetSearchCategoriesResponse contains every response variant declared for ChannelsController_getSearchCategories.
type ChannelsControllerGetSearchCategoriesResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *[]ChannelCategory
}

// ChannelsControllerGetSearchCategories Get list of categories for channel search.
func (c *Client) ChannelsControllerGetSearchCategories(ctx context.Context, request ChannelsControllerGetSearchCategoriesRequest) (*ChannelsControllerGetSearchCategoriesResponse, error) {
	path := RouteChannelsControllerGetSearchCategories
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ChannelsControllerGetSearchCategoriesResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded []ChannelCategory
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// ChannelsControllerGetSearchCountriesRequest contains all path, query, and body inputs for ChannelsController_getSearchCountries.
type ChannelsControllerGetSearchCountriesRequest struct {
	// Session Session name.
	Session string
}

// ChannelsControllerGetSearchCountriesResponse contains every response variant declared for ChannelsController_getSearchCountries.
type ChannelsControllerGetSearchCountriesResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *[]ChannelCountry
}

// ChannelsControllerGetSearchCountries Get list of countries for channel search.
func (c *Client) ChannelsControllerGetSearchCountries(ctx context.Context, request ChannelsControllerGetSearchCountriesRequest) (*ChannelsControllerGetSearchCountriesResponse, error) {
	path := RouteChannelsControllerGetSearchCountries
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ChannelsControllerGetSearchCountriesResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded []ChannelCountry
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// ChannelsControllerGetSearchViewsRequest contains all path, query, and body inputs for ChannelsController_getSearchViews.
type ChannelsControllerGetSearchViewsRequest struct {
	// Session Session name.
	Session string
}

// ChannelsControllerGetSearchViewsResponse contains every response variant declared for ChannelsController_getSearchViews.
type ChannelsControllerGetSearchViewsResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *[]ChannelView
}

// ChannelsControllerGetSearchViews Get list of views for channel search.
func (c *Client) ChannelsControllerGetSearchViews(ctx context.Context, request ChannelsControllerGetSearchViewsRequest) (*ChannelsControllerGetSearchViewsResponse, error) {
	path := RouteChannelsControllerGetSearchViews
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ChannelsControllerGetSearchViewsResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded []ChannelView
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// ChannelsControllerListRequest contains all path, query, and body inputs for ChannelsController_list.
type ChannelsControllerListRequest struct {
	// Session Session name.
	Session string
	Role    *ChannelsControllerListRequestRole
}

// ChannelsControllerListResponse contains every response variant declared for ChannelsController_list.
type ChannelsControllerListResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *[]Channel
}

// ChannelsControllerList Get list of know channels.
func (c *Client) ChannelsControllerList(ctx context.Context, request ChannelsControllerListRequest) (*ChannelsControllerListResponse, error) {
	path := RouteChannelsControllerList
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	if request.Role != nil {
		query.Add("role", formatParameter(*request.Role))
	}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ChannelsControllerListResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded []Channel
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// ChannelsControllerMuteRequest contains all path, query, and body inputs for ChannelsController_mute.
type ChannelsControllerMuteRequest struct {
	// Session Session name.
	Session string
	// ID WhatsApp Channel ID.
	ID string
}

// ChannelsControllerMuteResponse contains every response variant declared for ChannelsController_mute.
type ChannelsControllerMuteResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ChannelsControllerMute Mute the channel.
func (c *Client) ChannelsControllerMute(ctx context.Context, request ChannelsControllerMuteRequest) (*ChannelsControllerMuteResponse, error) {
	path := RouteChannelsControllerMute
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ChannelsControllerMuteResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChannelsControllerPreviewChannelMessagesRequest contains all path, query, and body inputs for ChannelsController_previewChannelMessages.
type ChannelsControllerPreviewChannelMessagesRequest struct {
	// Session Session name.
	Session string
	// ID Channel id or invite code.
	ID            string
	DownloadMedia bool
	Limit         float64
}

// ChannelsControllerPreviewChannelMessagesResponse contains every response variant declared for ChannelsController_previewChannelMessages.
type ChannelsControllerPreviewChannelMessagesResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *[]ChannelMessage
}

// ChannelsControllerPreviewChannelMessages Preview channel messages.
func (c *Client) ChannelsControllerPreviewChannelMessages(ctx context.Context, request ChannelsControllerPreviewChannelMessagesRequest) (*ChannelsControllerPreviewChannelMessagesResponse, error) {
	path := RouteChannelsControllerPreviewChannelMessages
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	query.Add("downloadMedia", formatParameter(request.DownloadMedia))
	query.Add("limit", formatParameter(request.Limit))
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ChannelsControllerPreviewChannelMessagesResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded []ChannelMessage
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// ChannelsControllerSearchByTextRequest contains all path, query, and body inputs for ChannelsController_searchByText.
type ChannelsControllerSearchByTextRequest struct {
	// Session Session name.
	Session string
	Body    ChannelSearchByText
}

// ChannelsControllerSearchByTextResponse contains every response variant declared for ChannelsController_searchByText.
type ChannelsControllerSearchByTextResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *ChannelListResult
}

// ChannelsControllerSearchByText Search for channels (by text).
func (c *Client) ChannelsControllerSearchByText(ctx context.Context, request ChannelsControllerSearchByTextRequest) (*ChannelsControllerSearchByTextResponse, error) {
	path := RouteChannelsControllerSearchByText
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ChannelsControllerSearchByTextResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded ChannelListResult
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChannelsControllerSearchByViewRequest contains all path, query, and body inputs for ChannelsController_searchByView.
type ChannelsControllerSearchByViewRequest struct {
	// Session Session name.
	Session string
	Body    ChannelSearchByView
}

// ChannelsControllerSearchByViewResponse contains every response variant declared for ChannelsController_searchByView.
type ChannelsControllerSearchByViewResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *ChannelListResult
}

// ChannelsControllerSearchByView Search for channels (by view).
func (c *Client) ChannelsControllerSearchByView(ctx context.Context, request ChannelsControllerSearchByViewRequest) (*ChannelsControllerSearchByViewResponse, error) {
	path := RouteChannelsControllerSearchByView
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ChannelsControllerSearchByViewResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded ChannelListResult
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChannelsControllerUnfollowRequest contains all path, query, and body inputs for ChannelsController_unfollow.
type ChannelsControllerUnfollowRequest struct {
	// Session Session name.
	Session string
	// ID WhatsApp Channel ID.
	ID string
}

// ChannelsControllerUnfollowResponse contains every response variant declared for ChannelsController_unfollow.
type ChannelsControllerUnfollowResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ChannelsControllerUnfollow Unfollow the channel.
func (c *Client) ChannelsControllerUnfollow(ctx context.Context, request ChannelsControllerUnfollowRequest) (*ChannelsControllerUnfollowResponse, error) {
	path := RouteChannelsControllerUnfollow
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ChannelsControllerUnfollowResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChannelsControllerUnmuteRequest contains all path, query, and body inputs for ChannelsController_unmute.
type ChannelsControllerUnmuteRequest struct {
	// Session Session name.
	Session string
	// ID WhatsApp Channel ID.
	ID string
}

// ChannelsControllerUnmuteResponse contains every response variant declared for ChannelsController_unmute.
type ChannelsControllerUnmuteResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ChannelsControllerUnmute Unmute the channel.
func (c *Client) ChannelsControllerUnmute(ctx context.Context, request ChannelsControllerUnmuteRequest) (*ChannelsControllerUnmuteResponse, error) {
	path := RouteChannelsControllerUnmute
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ChannelsControllerUnmuteResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChatsControllerArchiveChatRequest contains all path, query, and body inputs for ChatsController_archiveChat.
type ChatsControllerArchiveChatRequest struct {
	// Session Session name.
	Session string
	// ChatID Chat ID.
	ChatID string
}

// ChatsControllerArchiveChatResponse contains every response variant declared for ChatsController_archiveChat.
type ChatsControllerArchiveChatResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON201      *map[string]any
}

// ChatsControllerArchiveChat Archive the chat.
func (c *Client) ChatsControllerArchiveChat(ctx context.Context, request ChatsControllerArchiveChatRequest) (*ChatsControllerArchiveChatResponse, error) {
	path := RouteChatsControllerArchiveChat
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{chatId}", url.PathEscape(formatParameter(request.ChatID)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ChatsControllerArchiveChatResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		var decoded map[string]any
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON201 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChatsControllerClearMessagesRequest contains all path, query, and body inputs for ChatsController_clearMessages.
type ChatsControllerClearMessagesRequest struct {
	// Session Session name.
	Session string
	// ChatID Chat ID.
	ChatID string
}

// ChatsControllerClearMessagesResponse contains every response variant declared for ChatsController_clearMessages.
type ChatsControllerClearMessagesResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ChatsControllerClearMessages Clears all messages from the chat.
func (c *Client) ChatsControllerClearMessages(ctx context.Context, request ChatsControllerClearMessagesRequest) (*ChatsControllerClearMessagesResponse, error) {
	path := RouteChatsControllerClearMessages
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{chatId}", url.PathEscape(formatParameter(request.ChatID)))
	query := url.Values{}
	raw, err := c.do(ctx, "DELETE", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ChatsControllerClearMessagesResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("DELETE", path, raw)
	}
}

// ChatsControllerDeleteChatRequest contains all path, query, and body inputs for ChatsController_deleteChat.
type ChatsControllerDeleteChatRequest struct {
	// Session Session name.
	Session string
	// ChatID Chat ID.
	ChatID string
}

// ChatsControllerDeleteChatResponse contains every response variant declared for ChatsController_deleteChat.
type ChatsControllerDeleteChatResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ChatsControllerDeleteChat Deletes the chat.
func (c *Client) ChatsControllerDeleteChat(ctx context.Context, request ChatsControllerDeleteChatRequest) (*ChatsControllerDeleteChatResponse, error) {
	path := RouteChatsControllerDeleteChat
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{chatId}", url.PathEscape(formatParameter(request.ChatID)))
	query := url.Values{}
	raw, err := c.do(ctx, "DELETE", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ChatsControllerDeleteChatResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("DELETE", path, raw)
	}
}

// ChatsControllerDeleteMessageRequest contains all path, query, and body inputs for ChatsController_deleteMessage.
type ChatsControllerDeleteMessageRequest struct {
	// Session Session name.
	Session string
	// ChatID Chat ID.
	ChatID string
	// MessageID Message ID in format <code>{fromMe}_{chat}_{message_id}[_{participant}]</code>.
	MessageID string
}

// ChatsControllerDeleteMessageResponse contains every response variant declared for ChatsController_deleteMessage.
type ChatsControllerDeleteMessageResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ChatsControllerDeleteMessage Deletes a message from the chat.
func (c *Client) ChatsControllerDeleteMessage(ctx context.Context, request ChatsControllerDeleteMessageRequest) (*ChatsControllerDeleteMessageResponse, error) {
	path := RouteChatsControllerDeleteMessage
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{chatId}", url.PathEscape(formatParameter(request.ChatID)))
	path = strings.ReplaceAll(path, "{messageId}", url.PathEscape(formatParameter(request.MessageID)))
	query := url.Values{}
	raw, err := c.do(ctx, "DELETE", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ChatsControllerDeleteMessageResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("DELETE", path, raw)
	}
}

// ChatsControllerEditMessageRequest contains all path, query, and body inputs for ChatsController_editMessage.
type ChatsControllerEditMessageRequest struct {
	// Session Session name.
	Session string
	// ChatID Chat ID.
	ChatID string
	// MessageID Message ID in format <code>{fromMe}_{chat}_{message_id}[_{participant}]</code>.
	MessageID string
	Body      EditMessageRequest
}

// ChatsControllerEditMessageResponse contains every response variant declared for ChatsController_editMessage.
type ChatsControllerEditMessageResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ChatsControllerEditMessage Edits a message in the chat.
func (c *Client) ChatsControllerEditMessage(ctx context.Context, request ChatsControllerEditMessageRequest) (*ChatsControllerEditMessageResponse, error) {
	path := RouteChatsControllerEditMessage
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{chatId}", url.PathEscape(formatParameter(request.ChatID)))
	path = strings.ReplaceAll(path, "{messageId}", url.PathEscape(formatParameter(request.MessageID)))
	query := url.Values{}
	raw, err := c.do(ctx, "PUT", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ChatsControllerEditMessageResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("PUT", path, raw)
	}
}

// ChatsControllerGetChatMessageRequest contains all path, query, and body inputs for ChatsController_getChatMessage.
type ChatsControllerGetChatMessageRequest struct {
	// DownloadMedia Download media for messages.
	DownloadMedia *bool
	// Merge Merge LID (@lid) and phone-number (@c.us) chats referencing the same contact.
	Merge *bool
	// Session Session name.
	Session string
	// ChatID Chat ID.
	ChatID    string
	MessageID string
}

// ChatsControllerGetChatMessageResponse contains every response variant declared for ChatsController_getChatMessage.
type ChatsControllerGetChatMessageResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *WAMessage
}

// ChatsControllerGetChatMessage Gets message by id.
func (c *Client) ChatsControllerGetChatMessage(ctx context.Context, request ChatsControllerGetChatMessageRequest) (*ChatsControllerGetChatMessageResponse, error) {
	path := RouteChatsControllerGetChatMessage
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{chatId}", url.PathEscape(formatParameter(request.ChatID)))
	path = strings.ReplaceAll(path, "{messageId}", url.PathEscape(formatParameter(request.MessageID)))
	query := url.Values{}
	if request.DownloadMedia != nil {
		query.Add("downloadMedia", formatParameter(*request.DownloadMedia))
	}
	if request.Merge != nil {
		query.Add("merge", formatParameter(*request.Merge))
	}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ChatsControllerGetChatMessageResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded WAMessage
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// ChatsControllerGetChatMessagesRequest contains all path, query, and body inputs for ChatsController_getChatMessages.
type ChatsControllerGetChatMessagesRequest struct {
	// SortBy Sort by field.
	SortBy *ChatsControllerGetChatMessagesRequestSortBy
	// SortOrder Sort order - <b>desc</b>ending (Z => A, New first) or <b>asc</b>ending (A => Z, Old first).
	SortOrder *ChatsControllerGetChatMessagesRequestSortOrder
	// DownloadMedia Download media for messages.
	DownloadMedia *bool
	// Merge Merge LID (@lid) and phone-number (@c.us) chats referencing the same contact.
	Merge  *bool
	Limit  float64
	Offset *float64
	// FilterTimestampLte Filter messages before this timestamp (inclusive).
	FilterTimestampLte *float64
	// FilterTimestampGte Filter messages after this timestamp (inclusive).
	FilterTimestampGte *float64
	// FilterFromMe From me filter (by default shows all messages).
	FilterFromMe *bool
	// FilterAck Filter messages by acknowledgment status.
	FilterAck *ChatsControllerGetChatMessagesRequestFilterAck
	// Session Session name.
	Session string
	// ChatID Chat ID.
	ChatID string
}

// ChatsControllerGetChatMessagesResponse contains every response variant declared for ChatsController_getChatMessages.
type ChatsControllerGetChatMessagesResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *[]WAMessage
}

// ChatsControllerGetChatMessages Gets messages in the chat.
func (c *Client) ChatsControllerGetChatMessages(ctx context.Context, request ChatsControllerGetChatMessagesRequest) (*ChatsControllerGetChatMessagesResponse, error) {
	path := RouteChatsControllerGetChatMessages
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{chatId}", url.PathEscape(formatParameter(request.ChatID)))
	query := url.Values{}
	if request.SortBy != nil {
		query.Add("sortBy", formatParameter(*request.SortBy))
	}
	if request.SortOrder != nil {
		query.Add("sortOrder", formatParameter(*request.SortOrder))
	}
	if request.DownloadMedia != nil {
		query.Add("downloadMedia", formatParameter(*request.DownloadMedia))
	}
	if request.Merge != nil {
		query.Add("merge", formatParameter(*request.Merge))
	}
	query.Add("limit", formatParameter(request.Limit))
	if request.Offset != nil {
		query.Add("offset", formatParameter(*request.Offset))
	}
	if request.FilterTimestampLte != nil {
		query.Add("filter.timestamp.lte", formatParameter(*request.FilterTimestampLte))
	}
	if request.FilterTimestampGte != nil {
		query.Add("filter.timestamp.gte", formatParameter(*request.FilterTimestampGte))
	}
	if request.FilterFromMe != nil {
		query.Add("filter.fromMe", formatParameter(*request.FilterFromMe))
	}
	if request.FilterAck != nil {
		query.Add("filter.ack", formatParameter(*request.FilterAck))
	}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ChatsControllerGetChatMessagesResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded []WAMessage
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// ChatsControllerGetChatPictureRequest contains all path, query, and body inputs for ChatsController_getChatPicture.
type ChatsControllerGetChatPictureRequest struct {
	// Session Session name.
	Session string
	ChatID  string
	// Refresh Refresh the picture from the server (24h cache by default). Do not refresh if not needed, you can get rate limit error.
	Refresh *bool
}

// ChatsControllerGetChatPictureResponse contains every response variant declared for ChatsController_getChatPicture.
type ChatsControllerGetChatPictureResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *ChatPictureResponse
}

// ChatsControllerGetChatPicture Gets chat picture.
func (c *Client) ChatsControllerGetChatPicture(ctx context.Context, request ChatsControllerGetChatPictureRequest) (*ChatsControllerGetChatPictureResponse, error) {
	path := RouteChatsControllerGetChatPicture
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{chatId}", url.PathEscape(formatParameter(request.ChatID)))
	query := url.Values{}
	if request.Refresh != nil {
		query.Add("refresh", formatParameter(*request.Refresh))
	}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ChatsControllerGetChatPictureResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded ChatPictureResponse
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// ChatsControllerGetChatsRequest contains all path, query, and body inputs for ChatsController_getChats.
type ChatsControllerGetChatsRequest struct {
	// Session Session name.
	Session string
	// SortBy Sort by field.
	SortBy *ChatsControllerGetChatsRequestSortBy
	// SortOrder Sort order - <b>desc</b>ending (Z => A, New first) or <b>asc</b>ending (A => Z, Old first).
	SortOrder *ChatsControllerGetChatsRequestSortOrder
	// Merge Merge LID (@lid) and phone-number (@c.us) chats referencing the same contact.
	Merge  *bool
	Limit  *float64
	Offset *float64
}

// ChatsControllerGetChatsResponse contains every response variant declared for ChatsController_getChats.
type ChatsControllerGetChatsResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ChatsControllerGetChats Get chats.
func (c *Client) ChatsControllerGetChats(ctx context.Context, request ChatsControllerGetChatsRequest) (*ChatsControllerGetChatsResponse, error) {
	path := RouteChatsControllerGetChats
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	if request.SortBy != nil {
		query.Add("sortBy", formatParameter(*request.SortBy))
	}
	if request.SortOrder != nil {
		query.Add("sortOrder", formatParameter(*request.SortOrder))
	}
	if request.Merge != nil {
		query.Add("merge", formatParameter(*request.Merge))
	}
	if request.Limit != nil {
		query.Add("limit", formatParameter(*request.Limit))
	}
	if request.Offset != nil {
		query.Add("offset", formatParameter(*request.Offset))
	}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ChatsControllerGetChatsResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// ChatsControllerGetChatsOverviewRequest contains all path, query, and body inputs for ChatsController_getChatsOverview.
type ChatsControllerGetChatsOverviewRequest struct {
	// Session Session name.
	Session string
	// Merge Merge LID (@lid) and phone-number (@c.us) chats referencing the same contact.
	Merge  *bool
	Limit  *float64
	Offset *float64
	// IDs Filter by chat ids.
	IDs *[]string
}

// ChatsControllerGetChatsOverviewResponse contains every response variant declared for ChatsController_getChatsOverview.
type ChatsControllerGetChatsOverviewResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *[]ChatSummary
}

// ChatsControllerGetChatsOverview Get chats overview. Includes all necessary things to build UI "your chats overview" page - chat id, name, picture, last message. Sorting by last message timestamp.
func (c *Client) ChatsControllerGetChatsOverview(ctx context.Context, request ChatsControllerGetChatsOverviewRequest) (*ChatsControllerGetChatsOverviewResponse, error) {
	path := RouteChatsControllerGetChatsOverview
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	if request.Merge != nil {
		query.Add("merge", formatParameter(*request.Merge))
	}
	if request.Limit != nil {
		query.Add("limit", formatParameter(*request.Limit))
	}
	if request.Offset != nil {
		query.Add("offset", formatParameter(*request.Offset))
	}
	if request.IDs != nil {
		for _, item := range *request.IDs {
			query.Add("ids", formatParameter(item))
		}
	}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ChatsControllerGetChatsOverviewResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded []ChatSummary
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// ChatsControllerPinMessageRequest contains all path, query, and body inputs for ChatsController_pinMessage.
type ChatsControllerPinMessageRequest struct {
	// Session Session name.
	Session string
	// ChatID Chat ID.
	ChatID    string
	MessageID string
	Body      PinMessageRequest
}

// ChatsControllerPinMessageResponse contains every response variant declared for ChatsController_pinMessage.
type ChatsControllerPinMessageResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ChatsControllerPinMessage Pins a message in the chat.
func (c *Client) ChatsControllerPinMessage(ctx context.Context, request ChatsControllerPinMessageRequest) (*ChatsControllerPinMessageResponse, error) {
	path := RouteChatsControllerPinMessage
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{chatId}", url.PathEscape(formatParameter(request.ChatID)))
	path = strings.ReplaceAll(path, "{messageId}", url.PathEscape(formatParameter(request.MessageID)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ChatsControllerPinMessageResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChatsControllerPostChatsOverviewRequest contains all path, query, and body inputs for ChatsController_postChatsOverview.
type ChatsControllerPostChatsOverviewRequest struct {
	// Session Session name.
	Session string
	Body    OverviewBodyRequest
}

// ChatsControllerPostChatsOverviewResponse contains every response variant declared for ChatsController_postChatsOverview.
type ChatsControllerPostChatsOverviewResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON201      *[]ChatSummary
}

// ChatsControllerPostChatsOverview Get chats overview. Use POST if you have too many "ids" params - GET can limit it.
func (c *Client) ChatsControllerPostChatsOverview(ctx context.Context, request ChatsControllerPostChatsOverviewRequest) (*ChatsControllerPostChatsOverviewResponse, error) {
	path := RouteChatsControllerPostChatsOverview
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ChatsControllerPostChatsOverviewResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		var decoded []ChatSummary
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON201 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChatsControllerReadChatMessagesRequest contains all path, query, and body inputs for ChatsController_readChatMessages.
type ChatsControllerReadChatMessagesRequest struct {
	// Messages How much messages to read (latest first).
	Messages *float64
	// Days How much days to read (latest first).
	Days *float64
	// Session Session name.
	Session string
	// ChatID Chat ID.
	ChatID string
}

// ChatsControllerReadChatMessagesResponse contains every response variant declared for ChatsController_readChatMessages.
type ChatsControllerReadChatMessagesResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON201      *ReadChatMessagesResponse
}

// ChatsControllerReadChatMessages Read unread messages in the chat.
func (c *Client) ChatsControllerReadChatMessages(ctx context.Context, request ChatsControllerReadChatMessagesRequest) (*ChatsControllerReadChatMessagesResponse, error) {
	path := RouteChatsControllerReadChatMessages
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{chatId}", url.PathEscape(formatParameter(request.ChatID)))
	query := url.Values{}
	if request.Messages != nil {
		query.Add("messages", formatParameter(*request.Messages))
	}
	if request.Days != nil {
		query.Add("days", formatParameter(*request.Days))
	}
	raw, err := c.do(ctx, "POST", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ChatsControllerReadChatMessagesResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		var decoded ReadChatMessagesResponse
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON201 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChatsControllerUnarchiveChatRequest contains all path, query, and body inputs for ChatsController_unarchiveChat.
type ChatsControllerUnarchiveChatRequest struct {
	// Session Session name.
	Session string
	// ChatID Chat ID.
	ChatID string
}

// ChatsControllerUnarchiveChatResponse contains every response variant declared for ChatsController_unarchiveChat.
type ChatsControllerUnarchiveChatResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON201      *map[string]any
}

// ChatsControllerUnarchiveChat Unarchive the chat.
func (c *Client) ChatsControllerUnarchiveChat(ctx context.Context, request ChatsControllerUnarchiveChatRequest) (*ChatsControllerUnarchiveChatResponse, error) {
	path := RouteChatsControllerUnarchiveChat
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{chatId}", url.PathEscape(formatParameter(request.ChatID)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ChatsControllerUnarchiveChatResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		var decoded map[string]any
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON201 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChatsControllerUnpinMessageRequest contains all path, query, and body inputs for ChatsController_unpinMessage.
type ChatsControllerUnpinMessageRequest struct {
	// Session Session name.
	Session string
	// ChatID Chat ID.
	ChatID    string
	MessageID string
}

// ChatsControllerUnpinMessageResponse contains every response variant declared for ChatsController_unpinMessage.
type ChatsControllerUnpinMessageResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ChatsControllerUnpinMessage Unpins a message in the chat.
func (c *Client) ChatsControllerUnpinMessage(ctx context.Context, request ChatsControllerUnpinMessageRequest) (*ChatsControllerUnpinMessageResponse, error) {
	path := RouteChatsControllerUnpinMessage
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{chatId}", url.PathEscape(formatParameter(request.ChatID)))
	path = strings.ReplaceAll(path, "{messageId}", url.PathEscape(formatParameter(request.MessageID)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ChatsControllerUnpinMessageResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChatsControllerUnreadChatRequest contains all path, query, and body inputs for ChatsController_unreadChat.
type ChatsControllerUnreadChatRequest struct {
	// Session Session name.
	Session string
	// ChatID Chat ID.
	ChatID string
}

// ChatsControllerUnreadChatResponse contains every response variant declared for ChatsController_unreadChat.
type ChatsControllerUnreadChatResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON201      *map[string]any
}

// ChatsControllerUnreadChat Unread the chat.
func (c *Client) ChatsControllerUnreadChat(ctx context.Context, request ChatsControllerUnreadChatRequest) (*ChatsControllerUnreadChatResponse, error) {
	path := RouteChatsControllerUnreadChat
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{chatId}", url.PathEscape(formatParameter(request.ChatID)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ChatsControllerUnreadChatResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		var decoded map[string]any
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON201 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChattingControllerDEPRECATEDCheckNumberStatusRequest contains all path, query, and body inputs for ChattingController_DEPRECATED_checkNumberStatus.
type ChattingControllerDEPRECATEDCheckNumberStatusRequest struct {
	// Phone The phone number to check.
	Phone   string
	Session string
}

// ChattingControllerDEPRECATEDCheckNumberStatusResponse contains every response variant declared for ChattingController_DEPRECATED_checkNumberStatus.
type ChattingControllerDEPRECATEDCheckNumberStatusResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *WANumberExistResult
}

// ChattingControllerDEPRECATEDCheckNumberStatus Deprecated: Check number status.
func (c *Client) ChattingControllerDEPRECATEDCheckNumberStatus(ctx context.Context, request ChattingControllerDEPRECATEDCheckNumberStatusRequest) (*ChattingControllerDEPRECATEDCheckNumberStatusResponse, error) {
	path := RouteChattingControllerDEPRECATEDCheckNumberStatus
	query := url.Values{}
	query.Add("phone", formatParameter(request.Phone))
	query.Add("session", formatParameter(request.Session))
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ChattingControllerDEPRECATEDCheckNumberStatusResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded WANumberExistResult
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// ChattingControllerForwardMessageRequest contains all path, query, and body inputs for ChattingController_forwardMessage.
type ChattingControllerForwardMessageRequest struct {
	Body MessageForwardRequest
}

// ChattingControllerForwardMessageResponse contains every response variant declared for ChattingController_forwardMessage.
type ChattingControllerForwardMessageResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON201      *WAMessage
}

// ChattingControllerForwardMessage calls POST /api/forwardMessage.
func (c *Client) ChattingControllerForwardMessage(ctx context.Context, request ChattingControllerForwardMessageRequest) (*ChattingControllerForwardMessageResponse, error) {
	path := RouteChattingControllerForwardMessage
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ChattingControllerForwardMessageResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		var decoded WAMessage
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON201 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChattingControllerGetMessagesRequest contains all path, query, and body inputs for ChattingController_getMessages.
type ChattingControllerGetMessagesRequest struct {
	// SortBy Sort by field.
	SortBy *ChattingControllerGetMessagesRequestSortBy
	// SortOrder Sort order - <b>desc</b>ending (Z => A, New first) or <b>asc</b>ending (A => Z, Old first).
	SortOrder *ChattingControllerGetMessagesRequestSortOrder
	// DownloadMedia Download media for messages.
	DownloadMedia *bool
	// Merge Merge LID (@lid) and phone-number (@c.us) chats referencing the same contact.
	Merge   *bool
	ChatID  string
	Session string
	Limit   float64
	Offset  *float64
	// FilterTimestampLte Filter messages before this timestamp (inclusive).
	FilterTimestampLte *float64
	// FilterTimestampGte Filter messages after this timestamp (inclusive).
	FilterTimestampGte *float64
	// FilterFromMe From me filter (by default shows all messages).
	FilterFromMe *bool
	// FilterAck Filter messages by acknowledgment status.
	FilterAck *ChattingControllerGetMessagesRequestFilterAck
}

// ChattingControllerGetMessagesResponse contains every response variant declared for ChattingController_getMessages.
type ChattingControllerGetMessagesResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *[]WAMessage
}

// ChattingControllerGetMessages Deprecated: Get messages in a chat.
func (c *Client) ChattingControllerGetMessages(ctx context.Context, request ChattingControllerGetMessagesRequest) (*ChattingControllerGetMessagesResponse, error) {
	path := RouteChattingControllerGetMessages
	query := url.Values{}
	if request.SortBy != nil {
		query.Add("sortBy", formatParameter(*request.SortBy))
	}
	if request.SortOrder != nil {
		query.Add("sortOrder", formatParameter(*request.SortOrder))
	}
	if request.DownloadMedia != nil {
		query.Add("downloadMedia", formatParameter(*request.DownloadMedia))
	}
	if request.Merge != nil {
		query.Add("merge", formatParameter(*request.Merge))
	}
	query.Add("chatId", formatParameter(request.ChatID))
	query.Add("session", formatParameter(request.Session))
	query.Add("limit", formatParameter(request.Limit))
	if request.Offset != nil {
		query.Add("offset", formatParameter(*request.Offset))
	}
	if request.FilterTimestampLte != nil {
		query.Add("filter.timestamp.lte", formatParameter(*request.FilterTimestampLte))
	}
	if request.FilterTimestampGte != nil {
		query.Add("filter.timestamp.gte", formatParameter(*request.FilterTimestampGte))
	}
	if request.FilterFromMe != nil {
		query.Add("filter.fromMe", formatParameter(*request.FilterFromMe))
	}
	if request.FilterAck != nil {
		query.Add("filter.ack", formatParameter(*request.FilterAck))
	}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ChattingControllerGetMessagesResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded []WAMessage
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// ChattingControllerGetNewMessageIDRequest contains all path, query, and body inputs for ChattingController_getNewMessageId.
type ChattingControllerGetNewMessageIDRequest struct {
	// Session Session name.
	Session string
}

// ChattingControllerGetNewMessageIDResponse contains every response variant declared for ChattingController_getNewMessageId.
type ChattingControllerGetNewMessageIDResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *NewMessageIDResponse
}

// ChattingControllerGetNewMessageID Generate a new message ID.
func (c *Client) ChattingControllerGetNewMessageID(ctx context.Context, request ChattingControllerGetNewMessageIDRequest) (*ChattingControllerGetNewMessageIDResponse, error) {
	path := RouteChattingControllerGetNewMessageID
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ChattingControllerGetNewMessageIDResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded NewMessageIDResponse
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// ChattingControllerReplyRequest contains all path, query, and body inputs for ChattingController_reply.
type ChattingControllerReplyRequest struct {
	Body MessageReplyRequest
}

// ChattingControllerReplyResponse contains every response variant declared for ChattingController_reply.
type ChattingControllerReplyResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON201      *map[string]any
}

// ChattingControllerReply Deprecated: DEPRECATED - you can set "reply_to" field when sending text, image, etc.
func (c *Client) ChattingControllerReply(ctx context.Context, request ChattingControllerReplyRequest) (*ChattingControllerReplyResponse, error) {
	path := RouteChattingControllerReply
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ChattingControllerReplyResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		var decoded map[string]any
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON201 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChattingControllerSendButtonsRequest contains all path, query, and body inputs for ChattingController_sendButtons.
type ChattingControllerSendButtonsRequest struct {
	Body SendButtonsRequest
}

// ChattingControllerSendButtonsResponse contains every response variant declared for ChattingController_sendButtons.
type ChattingControllerSendButtonsResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ChattingControllerSendButtons Deprecated: Send buttons message (interactive).
func (c *Client) ChattingControllerSendButtons(ctx context.Context, request ChattingControllerSendButtonsRequest) (*ChattingControllerSendButtonsResponse, error) {
	path := RouteChattingControllerSendButtons
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ChattingControllerSendButtonsResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChattingControllerSendButtonsReplyRequest contains all path, query, and body inputs for ChattingController_sendButtonsReply.
type ChattingControllerSendButtonsReplyRequest struct {
	Body MessageButtonReply
}

// ChattingControllerSendButtonsReplyResponse contains every response variant declared for ChattingController_sendButtonsReply.
type ChattingControllerSendButtonsReplyResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ChattingControllerSendButtonsReply Reply on a button message.
func (c *Client) ChattingControllerSendButtonsReply(ctx context.Context, request ChattingControllerSendButtonsReplyRequest) (*ChattingControllerSendButtonsReplyResponse, error) {
	path := RouteChattingControllerSendButtonsReply
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ChattingControllerSendButtonsReplyResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChattingControllerSendContactVcardRequest contains all path, query, and body inputs for ChattingController_sendContactVcard.
type ChattingControllerSendContactVcardRequest struct {
	Body MessageContactVcardRequest
}

// ChattingControllerSendContactVcardResponse contains every response variant declared for ChattingController_sendContactVcard.
type ChattingControllerSendContactVcardResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ChattingControllerSendContactVcard calls POST /api/sendContactVcard.
func (c *Client) ChattingControllerSendContactVcard(ctx context.Context, request ChattingControllerSendContactVcardRequest) (*ChattingControllerSendContactVcardResponse, error) {
	path := RouteChattingControllerSendContactVcard
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ChattingControllerSendContactVcardResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChattingControllerSendFileRequest contains all path, query, and body inputs for ChattingController_sendFile.
type ChattingControllerSendFileRequest struct {
	Body MessageFileRequest
}

// ChattingControllerSendFileResponse contains every response variant declared for ChattingController_sendFile.
type ChattingControllerSendFileResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON201      *map[string]any
}

// ChattingControllerSendFile Send a file.
func (c *Client) ChattingControllerSendFile(ctx context.Context, request ChattingControllerSendFileRequest) (*ChattingControllerSendFileResponse, error) {
	path := RouteChattingControllerSendFile
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ChattingControllerSendFileResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		var decoded map[string]any
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON201 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChattingControllerSendImageRequest contains all path, query, and body inputs for ChattingController_sendImage.
type ChattingControllerSendImageRequest struct {
	Body MessageImageRequest
}

// ChattingControllerSendImageResponse contains every response variant declared for ChattingController_sendImage.
type ChattingControllerSendImageResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON201      *map[string]any
}

// ChattingControllerSendImage Send an image.
func (c *Client) ChattingControllerSendImage(ctx context.Context, request ChattingControllerSendImageRequest) (*ChattingControllerSendImageResponse, error) {
	path := RouteChattingControllerSendImage
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ChattingControllerSendImageResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		var decoded map[string]any
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON201 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChattingControllerSendLinkCustomPreviewRequest contains all path, query, and body inputs for ChattingController_sendLinkCustomPreview.
type ChattingControllerSendLinkCustomPreviewRequest struct {
	Body MessageLinkCustomPreviewRequest
}

// ChattingControllerSendLinkCustomPreviewResponse contains every response variant declared for ChattingController_sendLinkCustomPreview.
type ChattingControllerSendLinkCustomPreviewResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON201      *map[string]any
}

// ChattingControllerSendLinkCustomPreview Send a text message with a CUSTOM link preview.
func (c *Client) ChattingControllerSendLinkCustomPreview(ctx context.Context, request ChattingControllerSendLinkCustomPreviewRequest) (*ChattingControllerSendLinkCustomPreviewResponse, error) {
	path := RouteChattingControllerSendLinkCustomPreview
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ChattingControllerSendLinkCustomPreviewResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		var decoded map[string]any
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON201 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChattingControllerSendLinkPreviewDEPRECATEDRequest contains all path, query, and body inputs for ChattingController_sendLinkPreview_DEPRECATED.
type ChattingControllerSendLinkPreviewDEPRECATEDRequest struct {
	Body MessageLinkPreviewRequest
}

// ChattingControllerSendLinkPreviewDEPRECATEDResponse contains every response variant declared for ChattingController_sendLinkPreview_DEPRECATED.
type ChattingControllerSendLinkPreviewDEPRECATEDResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ChattingControllerSendLinkPreviewDEPRECATED Deprecated: calls POST /api/sendLinkPreview.
func (c *Client) ChattingControllerSendLinkPreviewDEPRECATED(ctx context.Context, request ChattingControllerSendLinkPreviewDEPRECATEDRequest) (*ChattingControllerSendLinkPreviewDEPRECATEDResponse, error) {
	path := RouteChattingControllerSendLinkPreviewDEPRECATED
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ChattingControllerSendLinkPreviewDEPRECATEDResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChattingControllerSendListRequest contains all path, query, and body inputs for ChattingController_sendList.
type ChattingControllerSendListRequest struct {
	Body SendListRequest
}

// ChattingControllerSendListResponse contains every response variant declared for ChattingController_sendList.
type ChattingControllerSendListResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON201      *map[string]any
}

// ChattingControllerSendList Send a list message (interactive).
func (c *Client) ChattingControllerSendList(ctx context.Context, request ChattingControllerSendListRequest) (*ChattingControllerSendListResponse, error) {
	path := RouteChattingControllerSendList
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ChattingControllerSendListResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		var decoded map[string]any
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON201 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChattingControllerSendLocationRequest contains all path, query, and body inputs for ChattingController_sendLocation.
type ChattingControllerSendLocationRequest struct {
	Body MessageLocationRequest
}

// ChattingControllerSendLocationResponse contains every response variant declared for ChattingController_sendLocation.
type ChattingControllerSendLocationResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON201      *map[string]any
}

// ChattingControllerSendLocation calls POST /api/sendLocation.
func (c *Client) ChattingControllerSendLocation(ctx context.Context, request ChattingControllerSendLocationRequest) (*ChattingControllerSendLocationResponse, error) {
	path := RouteChattingControllerSendLocation
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ChattingControllerSendLocationResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		var decoded map[string]any
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON201 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChattingControllerSendPollRequest contains all path, query, and body inputs for ChattingController_sendPoll.
type ChattingControllerSendPollRequest struct {
	Body MessagePollRequest
}

// ChattingControllerSendPollResponse contains every response variant declared for ChattingController_sendPoll.
type ChattingControllerSendPollResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ChattingControllerSendPoll Send a poll with options.
func (c *Client) ChattingControllerSendPoll(ctx context.Context, request ChattingControllerSendPollRequest) (*ChattingControllerSendPollResponse, error) {
	path := RouteChattingControllerSendPoll
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ChattingControllerSendPollResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChattingControllerSendPollVoteRequest contains all path, query, and body inputs for ChattingController_sendPollVote.
type ChattingControllerSendPollVoteRequest struct {
	Body MessagePollVoteRequest
}

// ChattingControllerSendPollVoteResponse contains every response variant declared for ChattingController_sendPollVote.
type ChattingControllerSendPollVoteResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ChattingControllerSendPollVote Vote on a poll.
func (c *Client) ChattingControllerSendPollVote(ctx context.Context, request ChattingControllerSendPollVoteRequest) (*ChattingControllerSendPollVoteResponse, error) {
	path := RouteChattingControllerSendPollVote
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ChattingControllerSendPollVoteResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChattingControllerSendSeenRequest contains all path, query, and body inputs for ChattingController_sendSeen.
type ChattingControllerSendSeenRequest struct {
	Body SendSeenRequest
}

// ChattingControllerSendSeenResponse contains every response variant declared for ChattingController_sendSeen.
type ChattingControllerSendSeenResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON201      *map[string]any
}

// ChattingControllerSendSeen calls POST /api/sendSeen.
func (c *Client) ChattingControllerSendSeen(ctx context.Context, request ChattingControllerSendSeenRequest) (*ChattingControllerSendSeenResponse, error) {
	path := RouteChattingControllerSendSeen
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ChattingControllerSendSeenResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		var decoded map[string]any
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON201 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChattingControllerSendTextRequest contains all path, query, and body inputs for ChattingController_sendText.
type ChattingControllerSendTextRequest struct {
	Body MessageTextRequest
}

// ChattingControllerSendTextResponse contains every response variant declared for ChattingController_sendText.
type ChattingControllerSendTextResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON201      *WAMessage
}

// ChattingControllerSendText Send a text message.
func (c *Client) ChattingControllerSendText(ctx context.Context, request ChattingControllerSendTextRequest) (*ChattingControllerSendTextResponse, error) {
	path := RouteChattingControllerSendText
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ChattingControllerSendTextResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		var decoded WAMessage
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON201 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChattingControllerSendTextGetRequest contains all path, query, and body inputs for ChattingController_sendTextGet.
type ChattingControllerSendTextGetRequest struct {
	Phone   string
	Text    string
	Session string
}

// ChattingControllerSendTextGetResponse contains every response variant declared for ChattingController_sendTextGet.
type ChattingControllerSendTextGetResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *map[string]any
}

// ChattingControllerSendTextGet Deprecated: Send a text message.
func (c *Client) ChattingControllerSendTextGet(ctx context.Context, request ChattingControllerSendTextGetRequest) (*ChattingControllerSendTextGetResponse, error) {
	path := RouteChattingControllerSendTextGet
	query := url.Values{}
	query.Add("phone", formatParameter(request.Phone))
	query.Add("text", formatParameter(request.Text))
	query.Add("session", formatParameter(request.Session))
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ChattingControllerSendTextGetResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded map[string]any
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// ChattingControllerSendVideoRequest contains all path, query, and body inputs for ChattingController_sendVideo.
type ChattingControllerSendVideoRequest struct {
	Body MessageVideoRequest
}

// ChattingControllerSendVideoResponse contains every response variant declared for ChattingController_sendVideo.
type ChattingControllerSendVideoResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ChattingControllerSendVideo Send a video.
func (c *Client) ChattingControllerSendVideo(ctx context.Context, request ChattingControllerSendVideoRequest) (*ChattingControllerSendVideoResponse, error) {
	path := RouteChattingControllerSendVideo
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ChattingControllerSendVideoResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChattingControllerSendVoiceRequest contains all path, query, and body inputs for ChattingController_sendVoice.
type ChattingControllerSendVoiceRequest struct {
	Body MessageVoiceRequest
}

// ChattingControllerSendVoiceResponse contains every response variant declared for ChattingController_sendVoice.
type ChattingControllerSendVoiceResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON201      *map[string]any
}

// ChattingControllerSendVoice Send an voice message.
func (c *Client) ChattingControllerSendVoice(ctx context.Context, request ChattingControllerSendVoiceRequest) (*ChattingControllerSendVoiceResponse, error) {
	path := RouteChattingControllerSendVoice
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ChattingControllerSendVoiceResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		var decoded map[string]any
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON201 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChattingControllerSetReactionRequest contains all path, query, and body inputs for ChattingController_setReaction.
type ChattingControllerSetReactionRequest struct {
	Body MessageReactionRequest
}

// ChattingControllerSetReactionResponse contains every response variant declared for ChattingController_setReaction.
type ChattingControllerSetReactionResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *map[string]any
}

// ChattingControllerSetReaction React to a message with an emoji.
func (c *Client) ChattingControllerSetReaction(ctx context.Context, request ChattingControllerSetReactionRequest) (*ChattingControllerSetReactionResponse, error) {
	path := RouteChattingControllerSetReaction
	query := url.Values{}
	raw, err := c.do(ctx, "PUT", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ChattingControllerSetReactionResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded map[string]any
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("PUT", path, raw)
	}
}

// ChattingControllerSetStarRequest contains all path, query, and body inputs for ChattingController_setStar.
type ChattingControllerSetStarRequest struct {
	Body MessageStarRequest
}

// ChattingControllerSetStarResponse contains every response variant declared for ChattingController_setStar.
type ChattingControllerSetStarResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ChattingControllerSetStar Star or unstar a message.
func (c *Client) ChattingControllerSetStar(ctx context.Context, request ChattingControllerSetStarRequest) (*ChattingControllerSetStarResponse, error) {
	path := RouteChattingControllerSetStar
	query := url.Values{}
	raw, err := c.do(ctx, "PUT", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ChattingControllerSetStarResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("PUT", path, raw)
	}
}

// ChattingControllerStartTypingRequest contains all path, query, and body inputs for ChattingController_startTyping.
type ChattingControllerStartTypingRequest struct {
	Body ChatRequest
}

// ChattingControllerStartTypingResponse contains every response variant declared for ChattingController_startTyping.
type ChattingControllerStartTypingResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ChattingControllerStartTyping calls POST /api/startTyping.
func (c *Client) ChattingControllerStartTyping(ctx context.Context, request ChattingControllerStartTypingRequest) (*ChattingControllerStartTypingResponse, error) {
	path := RouteChattingControllerStartTyping
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ChattingControllerStartTypingResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ChattingControllerStopTypingRequest contains all path, query, and body inputs for ChattingController_stopTyping.
type ChattingControllerStopTypingRequest struct {
	Body ChatRequest
}

// ChattingControllerStopTypingResponse contains every response variant declared for ChattingController_stopTyping.
type ChattingControllerStopTypingResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ChattingControllerStopTyping calls POST /api/stopTyping.
func (c *Client) ChattingControllerStopTyping(ctx context.Context, request ChattingControllerStopTypingRequest) (*ChattingControllerStopTypingResponse, error) {
	path := RouteChattingControllerStopTyping
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ChattingControllerStopTypingResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ContactsControllerBlockRequest contains all path, query, and body inputs for ContactsController_block.
type ContactsControllerBlockRequest struct {
	Body ContactRequest
}

// ContactsControllerBlockResponse contains every response variant declared for ContactsController_block.
type ContactsControllerBlockResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ContactsControllerBlock Block contact.
func (c *Client) ContactsControllerBlock(ctx context.Context, request ContactsControllerBlockRequest) (*ContactsControllerBlockResponse, error) {
	path := RouteContactsControllerBlock
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ContactsControllerBlockResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ContactsControllerCheckExistsRequest contains all path, query, and body inputs for ContactsController_checkExists.
type ContactsControllerCheckExistsRequest struct {
	// Phone The phone number to check.
	Phone   string
	Session string
}

// ContactsControllerCheckExistsResponse contains every response variant declared for ContactsController_checkExists.
type ContactsControllerCheckExistsResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *WANumberExistResult
}

// ContactsControllerCheckExists Check phone number is registered in WhatsApp.
func (c *Client) ContactsControllerCheckExists(ctx context.Context, request ContactsControllerCheckExistsRequest) (*ContactsControllerCheckExistsResponse, error) {
	path := RouteContactsControllerCheckExists
	query := url.Values{}
	query.Add("phone", formatParameter(request.Phone))
	query.Add("session", formatParameter(request.Session))
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ContactsControllerCheckExistsResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded WANumberExistResult
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// ContactsControllerGetRequest contains all path, query, and body inputs for ContactsController_get.
type ContactsControllerGetRequest struct {
	ContactID string
	Session   string
}

// ContactsControllerGetResponse contains every response variant declared for ContactsController_get.
type ContactsControllerGetResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ContactsControllerGet Get contact basic info.
func (c *Client) ContactsControllerGet(ctx context.Context, request ContactsControllerGetRequest) (*ContactsControllerGetResponse, error) {
	path := RouteContactsControllerGet
	query := url.Values{}
	query.Add("contactId", formatParameter(request.ContactID))
	query.Add("session", formatParameter(request.Session))
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ContactsControllerGetResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// ContactsControllerGetAboutRequest contains all path, query, and body inputs for ContactsController_getAbout.
type ContactsControllerGetAboutRequest struct {
	ContactID string
	Session   string
}

// ContactsControllerGetAboutResponse contains every response variant declared for ContactsController_getAbout.
type ContactsControllerGetAboutResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ContactsControllerGetAbout Gets the Contact's "about" info.
func (c *Client) ContactsControllerGetAbout(ctx context.Context, request ContactsControllerGetAboutRequest) (*ContactsControllerGetAboutResponse, error) {
	path := RouteContactsControllerGetAbout
	query := url.Values{}
	query.Add("contactId", formatParameter(request.ContactID))
	query.Add("session", formatParameter(request.Session))
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ContactsControllerGetAboutResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// ContactsControllerGetAllRequest contains all path, query, and body inputs for ContactsController_getAll.
type ContactsControllerGetAllRequest struct {
	Session string
	// SortBy Sort by field.
	SortBy *ContactsControllerGetAllRequestSortBy
	// SortOrder Sort order - <b>desc</b>ending (Z => A, New first) or <b>asc</b>ending (A => Z, Old first).
	SortOrder *ContactsControllerGetAllRequestSortOrder
	Limit     *float64
	Offset    *float64
}

// ContactsControllerGetAllResponse contains every response variant declared for ContactsController_getAll.
type ContactsControllerGetAllResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ContactsControllerGetAll Get all contacts.
func (c *Client) ContactsControllerGetAll(ctx context.Context, request ContactsControllerGetAllRequest) (*ContactsControllerGetAllResponse, error) {
	path := RouteContactsControllerGetAll
	query := url.Values{}
	query.Add("session", formatParameter(request.Session))
	if request.SortBy != nil {
		query.Add("sortBy", formatParameter(*request.SortBy))
	}
	if request.SortOrder != nil {
		query.Add("sortOrder", formatParameter(*request.SortOrder))
	}
	if request.Limit != nil {
		query.Add("limit", formatParameter(*request.Limit))
	}
	if request.Offset != nil {
		query.Add("offset", formatParameter(*request.Offset))
	}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ContactsControllerGetAllResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// ContactsControllerGetProfilePictureRequest contains all path, query, and body inputs for ContactsController_getProfilePicture.
type ContactsControllerGetProfilePictureRequest struct {
	ContactID string
	// Refresh Refresh the picture from the server (24h cache by default). Do not refresh if not needed, you can get rate limit error.
	Refresh *bool
	Session string
}

// ContactsControllerGetProfilePictureResponse contains every response variant declared for ContactsController_getProfilePicture.
type ContactsControllerGetProfilePictureResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ContactsControllerGetProfilePicture Get contact's profile picture URL.
func (c *Client) ContactsControllerGetProfilePicture(ctx context.Context, request ContactsControllerGetProfilePictureRequest) (*ContactsControllerGetProfilePictureResponse, error) {
	path := RouteContactsControllerGetProfilePicture
	query := url.Values{}
	query.Add("contactId", formatParameter(request.ContactID))
	if request.Refresh != nil {
		query.Add("refresh", formatParameter(*request.Refresh))
	}
	query.Add("session", formatParameter(request.Session))
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ContactsControllerGetProfilePictureResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// ContactsControllerUnblockRequest contains all path, query, and body inputs for ContactsController_unblock.
type ContactsControllerUnblockRequest struct {
	Body ContactRequest
}

// ContactsControllerUnblockResponse contains every response variant declared for ContactsController_unblock.
type ContactsControllerUnblockResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ContactsControllerUnblock Unblock contact.
func (c *Client) ContactsControllerUnblock(ctx context.Context, request ContactsControllerUnblockRequest) (*ContactsControllerUnblockResponse, error) {
	path := RouteContactsControllerUnblock
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ContactsControllerUnblockResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ContactsSessionControllerGetRequest contains all path, query, and body inputs for ContactsSessionController_get.
type ContactsSessionControllerGetRequest struct {
	// Session Session name.
	Session string
	// ID Contact ID.
	ID string
}

// ContactsSessionControllerGetResponse contains every response variant declared for ContactsSessionController_get.
type ContactsSessionControllerGetResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ContactsSessionControllerGet Get contact basic info.
func (c *Client) ContactsSessionControllerGet(ctx context.Context, request ContactsSessionControllerGetRequest) (*ContactsSessionControllerGetResponse, error) {
	path := RouteContactsSessionControllerGet
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ContactsSessionControllerGetResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// ContactsSessionControllerPutRequest contains all path, query, and body inputs for ContactsSessionController_put.
type ContactsSessionControllerPutRequest struct {
	// Session Session name.
	Session string
	// ChatID Chat ID.
	ChatID string
	Body   ContactUpdateBody
}

// ContactsSessionControllerPutResponse contains every response variant declared for ContactsSessionController_put.
type ContactsSessionControllerPutResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *Result
}

// ContactsSessionControllerPut Create or update contact.
func (c *Client) ContactsSessionControllerPut(ctx context.Context, request ContactsSessionControllerPutRequest) (*ContactsSessionControllerPutResponse, error) {
	path := RouteContactsSessionControllerPut
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{chatId}", url.PathEscape(formatParameter(request.ChatID)))
	query := url.Values{}
	raw, err := c.do(ctx, "PUT", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ContactsSessionControllerPutResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded Result
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("PUT", path, raw)
	}
}

// EventsControllerSendEventRequest contains all path, query, and body inputs for EventsController_sendEvent.
type EventsControllerSendEventRequest struct {
	// Session Session name.
	Session string
	Body    EventMessageRequest
}

// EventsControllerSendEventResponse contains every response variant declared for EventsController_sendEvent.
type EventsControllerSendEventResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON201      *WAMessage
}

// EventsControllerSendEvent Send an event message.
func (c *Client) EventsControllerSendEvent(ctx context.Context, request EventsControllerSendEventRequest) (*EventsControllerSendEventResponse, error) {
	path := RouteEventsControllerSendEvent
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &EventsControllerSendEventResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		var decoded WAMessage
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON201 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// GroupsControllerAddParticipantsRequest contains all path, query, and body inputs for GroupsController_addParticipants.
type GroupsControllerAddParticipantsRequest struct {
	// Session Session name.
	Session string
	// ID Group ID.
	ID   string
	Body ParticipantsRequest
}

// GroupsControllerAddParticipantsResponse contains every response variant declared for GroupsController_addParticipants.
type GroupsControllerAddParticipantsResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// GroupsControllerAddParticipants Add participants.
func (c *Client) GroupsControllerAddParticipants(ctx context.Context, request GroupsControllerAddParticipantsRequest) (*GroupsControllerAddParticipantsResponse, error) {
	path := RouteGroupsControllerAddParticipants
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &GroupsControllerAddParticipantsResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// GroupsControllerCreateGroupRequest contains all path, query, and body inputs for GroupsController_createGroup.
type GroupsControllerCreateGroupRequest struct {
	// Session Session name.
	Session string
	Body    CreateGroupRequest
}

// GroupsControllerCreateGroupResponse contains every response variant declared for GroupsController_createGroup.
type GroupsControllerCreateGroupResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// GroupsControllerCreateGroup Create a new group.
func (c *Client) GroupsControllerCreateGroup(ctx context.Context, request GroupsControllerCreateGroupRequest) (*GroupsControllerCreateGroupResponse, error) {
	path := RouteGroupsControllerCreateGroup
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &GroupsControllerCreateGroupResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// GroupsControllerDeleteGroupRequest contains all path, query, and body inputs for GroupsController_deleteGroup.
type GroupsControllerDeleteGroupRequest struct {
	// Session Session name.
	Session string
	// ID Group ID.
	ID string
}

// GroupsControllerDeleteGroupResponse contains every response variant declared for GroupsController_deleteGroup.
type GroupsControllerDeleteGroupResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// GroupsControllerDeleteGroup Delete the group.
func (c *Client) GroupsControllerDeleteGroup(ctx context.Context, request GroupsControllerDeleteGroupRequest) (*GroupsControllerDeleteGroupResponse, error) {
	path := RouteGroupsControllerDeleteGroup
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	raw, err := c.do(ctx, "DELETE", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &GroupsControllerDeleteGroupResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("DELETE", path, raw)
	}
}

// GroupsControllerDeletePictureRequest contains all path, query, and body inputs for GroupsController_deletePicture.
type GroupsControllerDeletePictureRequest struct {
	// ID Group ID.
	ID string
	// Session Session name.
	Session string
}

// GroupsControllerDeletePictureResponse contains every response variant declared for GroupsController_deletePicture.
type GroupsControllerDeletePictureResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *Result
}

// GroupsControllerDeletePicture Delete group picture.
func (c *Client) GroupsControllerDeletePicture(ctx context.Context, request GroupsControllerDeletePictureRequest) (*GroupsControllerDeletePictureResponse, error) {
	path := RouteGroupsControllerDeletePicture
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "DELETE", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &GroupsControllerDeletePictureResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded Result
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("DELETE", path, raw)
	}
}

// GroupsControllerDemoteToAdminRequest contains all path, query, and body inputs for GroupsController_demoteToAdmin.
type GroupsControllerDemoteToAdminRequest struct {
	// Session Session name.
	Session string
	// ID Group ID.
	ID   string
	Body ParticipantsRequest
}

// GroupsControllerDemoteToAdminResponse contains every response variant declared for GroupsController_demoteToAdmin.
type GroupsControllerDemoteToAdminResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// GroupsControllerDemoteToAdmin Demotes participants to regular users.
func (c *Client) GroupsControllerDemoteToAdmin(ctx context.Context, request GroupsControllerDemoteToAdminRequest) (*GroupsControllerDemoteToAdminResponse, error) {
	path := RouteGroupsControllerDemoteToAdmin
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &GroupsControllerDemoteToAdminResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// GroupsControllerGetChatPictureRequest contains all path, query, and body inputs for GroupsController_getChatPicture.
type GroupsControllerGetChatPictureRequest struct {
	// Session Session name.
	Session string
	// ID Group ID.
	ID string
	// Refresh Refresh the picture from the server (24h cache by default). Do not refresh if not needed, you can get rate limit error.
	Refresh *bool
}

// GroupsControllerGetChatPictureResponse contains every response variant declared for GroupsController_getChatPicture.
type GroupsControllerGetChatPictureResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *ChatPictureResponse
}

// GroupsControllerGetChatPicture Get group picture.
func (c *Client) GroupsControllerGetChatPicture(ctx context.Context, request GroupsControllerGetChatPictureRequest) (*GroupsControllerGetChatPictureResponse, error) {
	path := RouteGroupsControllerGetChatPicture
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	if request.Refresh != nil {
		query.Add("refresh", formatParameter(*request.Refresh))
	}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &GroupsControllerGetChatPictureResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded ChatPictureResponse
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// GroupsControllerGetGroupRequest contains all path, query, and body inputs for GroupsController_getGroup.
type GroupsControllerGetGroupRequest struct {
	// Session Session name.
	Session string
	// ID Group ID.
	ID string
}

// GroupsControllerGetGroupResponse contains every response variant declared for GroupsController_getGroup.
type GroupsControllerGetGroupResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// GroupsControllerGetGroup Get the group.
func (c *Client) GroupsControllerGetGroup(ctx context.Context, request GroupsControllerGetGroupRequest) (*GroupsControllerGetGroupResponse, error) {
	path := RouteGroupsControllerGetGroup
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &GroupsControllerGetGroupResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// GroupsControllerGetGroupParticipantsRequest contains all path, query, and body inputs for GroupsController_getGroupParticipants.
type GroupsControllerGetGroupParticipantsRequest struct {
	// Session Session name.
	Session string
	// ID Group ID.
	ID string
}

// GroupsControllerGetGroupParticipantsResponse contains every response variant declared for GroupsController_getGroupParticipants.
type GroupsControllerGetGroupParticipantsResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *[]GroupParticipant
}

// GroupsControllerGetGroupParticipants Get group participants.
func (c *Client) GroupsControllerGetGroupParticipants(ctx context.Context, request GroupsControllerGetGroupParticipantsRequest) (*GroupsControllerGetGroupParticipantsResponse, error) {
	path := RouteGroupsControllerGetGroupParticipants
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &GroupsControllerGetGroupParticipantsResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded []GroupParticipant
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// GroupsControllerGetGroupsRequest contains all path, query, and body inputs for GroupsController_getGroups.
type GroupsControllerGetGroupsRequest struct {
	// Session Session name.
	Session string
	// SortBy Sort by field.
	SortBy *GroupsControllerGetGroupsRequestSortBy
	// SortOrder Sort order - <b>desc</b>ending (Z => A, New first) or <b>asc</b>ending (A => Z, Old first).
	SortOrder *GroupsControllerGetGroupsRequestSortOrder
	Limit     *float64
	Offset    *float64
	// Exclude Exclude fields.
	Exclude *[]GroupsControllerGetGroupsRequestExcludeItem
}

// GroupsControllerGetGroupsResponse contains every response variant declared for GroupsController_getGroups.
type GroupsControllerGetGroupsResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *map[string]any
}

// GroupsControllerGetGroups Get all groups.
func (c *Client) GroupsControllerGetGroups(ctx context.Context, request GroupsControllerGetGroupsRequest) (*GroupsControllerGetGroupsResponse, error) {
	path := RouteGroupsControllerGetGroups
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	if request.SortBy != nil {
		query.Add("sortBy", formatParameter(*request.SortBy))
	}
	if request.SortOrder != nil {
		query.Add("sortOrder", formatParameter(*request.SortOrder))
	}
	if request.Limit != nil {
		query.Add("limit", formatParameter(*request.Limit))
	}
	if request.Offset != nil {
		query.Add("offset", formatParameter(*request.Offset))
	}
	if request.Exclude != nil {
		for _, item := range *request.Exclude {
			query.Add("exclude", formatParameter(item))
		}
	}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &GroupsControllerGetGroupsResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded map[string]any
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// GroupsControllerGetGroupsCountRequest contains all path, query, and body inputs for GroupsController_getGroupsCount.
type GroupsControllerGetGroupsCountRequest struct {
	// Session Session name.
	Session string
}

// GroupsControllerGetGroupsCountResponse contains every response variant declared for GroupsController_getGroupsCount.
type GroupsControllerGetGroupsCountResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *CountResponse
}

// GroupsControllerGetGroupsCount Get the number of groups.
func (c *Client) GroupsControllerGetGroupsCount(ctx context.Context, request GroupsControllerGetGroupsCountRequest) (*GroupsControllerGetGroupsCountResponse, error) {
	path := RouteGroupsControllerGetGroupsCount
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &GroupsControllerGetGroupsCountResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded CountResponse
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// GroupsControllerGetInfoAdminOnlyRequest contains all path, query, and body inputs for GroupsController_getInfoAdminOnly.
type GroupsControllerGetInfoAdminOnlyRequest struct {
	// Session Session name.
	Session string
	// ID Group ID.
	ID string
}

// GroupsControllerGetInfoAdminOnlyResponse contains every response variant declared for GroupsController_getInfoAdminOnly.
type GroupsControllerGetInfoAdminOnlyResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *SettingsSecurityChangeInfo
}

// GroupsControllerGetInfoAdminOnly Get the group's 'info admin only' settings.
func (c *Client) GroupsControllerGetInfoAdminOnly(ctx context.Context, request GroupsControllerGetInfoAdminOnlyRequest) (*GroupsControllerGetInfoAdminOnlyResponse, error) {
	path := RouteGroupsControllerGetInfoAdminOnly
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &GroupsControllerGetInfoAdminOnlyResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded SettingsSecurityChangeInfo
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// GroupsControllerGetInviteCodeRequest contains all path, query, and body inputs for GroupsController_getInviteCode.
type GroupsControllerGetInviteCodeRequest struct {
	// Session Session name.
	Session string
	// ID Group ID.
	ID string
}

// GroupsControllerGetInviteCodeResponse contains every response variant declared for GroupsController_getInviteCode.
type GroupsControllerGetInviteCodeResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *string
}

// GroupsControllerGetInviteCode Gets the invite code for the group.
func (c *Client) GroupsControllerGetInviteCode(ctx context.Context, request GroupsControllerGetInviteCodeRequest) (*GroupsControllerGetInviteCodeResponse, error) {
	path := RouteGroupsControllerGetInviteCode
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &GroupsControllerGetInviteCodeResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded string
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// GroupsControllerGetMessagesAdminOnlyRequest contains all path, query, and body inputs for GroupsController_getMessagesAdminOnly.
type GroupsControllerGetMessagesAdminOnlyRequest struct {
	// Session Session name.
	Session string
	// ID Group ID.
	ID string
}

// GroupsControllerGetMessagesAdminOnlyResponse contains every response variant declared for GroupsController_getMessagesAdminOnly.
type GroupsControllerGetMessagesAdminOnlyResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *SettingsSecurityChangeInfo
}

// GroupsControllerGetMessagesAdminOnly Get settings - who can send messages.
func (c *Client) GroupsControllerGetMessagesAdminOnly(ctx context.Context, request GroupsControllerGetMessagesAdminOnlyRequest) (*GroupsControllerGetMessagesAdminOnlyResponse, error) {
	path := RouteGroupsControllerGetMessagesAdminOnly
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &GroupsControllerGetMessagesAdminOnlyResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded SettingsSecurityChangeInfo
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// GroupsControllerGetParticipantsRequest contains all path, query, and body inputs for GroupsController_getParticipants.
type GroupsControllerGetParticipantsRequest struct {
	// Session Session name.
	Session string
	// ID Group ID.
	ID string
}

// GroupsControllerGetParticipantsResponse contains every response variant declared for GroupsController_getParticipants.
type GroupsControllerGetParticipantsResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// GroupsControllerGetParticipants Get participants.
func (c *Client) GroupsControllerGetParticipants(ctx context.Context, request GroupsControllerGetParticipantsRequest) (*GroupsControllerGetParticipantsResponse, error) {
	path := RouteGroupsControllerGetParticipants
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &GroupsControllerGetParticipantsResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// GroupsControllerJoinGroupRequest contains all path, query, and body inputs for GroupsController_joinGroup.
type GroupsControllerJoinGroupRequest struct {
	// Session Session name.
	Session string
	Body    JoinGroupRequest
}

// GroupsControllerJoinGroupResponse contains every response variant declared for GroupsController_joinGroup.
type GroupsControllerJoinGroupResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *JoinGroupResponse
}

// GroupsControllerJoinGroup Join group via code.
func (c *Client) GroupsControllerJoinGroup(ctx context.Context, request GroupsControllerJoinGroupRequest) (*GroupsControllerJoinGroupResponse, error) {
	path := RouteGroupsControllerJoinGroup
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &GroupsControllerJoinGroupResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded JoinGroupResponse
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// GroupsControllerJoinInfoGroupRequest contains all path, query, and body inputs for GroupsController_joinInfoGroup.
type GroupsControllerJoinInfoGroupRequest struct {
	// Session Session name.
	Session string
	// Code Group code (123) or url (https://chat.whatsapp.com/123).
	Code string
}

// GroupsControllerJoinInfoGroupResponse contains every response variant declared for GroupsController_joinInfoGroup.
type GroupsControllerJoinInfoGroupResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *map[string]any
}

// GroupsControllerJoinInfoGroup Get info about the group before joining.
func (c *Client) GroupsControllerJoinInfoGroup(ctx context.Context, request GroupsControllerJoinInfoGroupRequest) (*GroupsControllerJoinInfoGroupResponse, error) {
	path := RouteGroupsControllerJoinInfoGroup
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	query.Add("code", formatParameter(request.Code))
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &GroupsControllerJoinInfoGroupResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded map[string]any
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// GroupsControllerLeaveGroupRequest contains all path, query, and body inputs for GroupsController_leaveGroup.
type GroupsControllerLeaveGroupRequest struct {
	// Session Session name.
	Session string
	// ID Group ID.
	ID string
}

// GroupsControllerLeaveGroupResponse contains every response variant declared for GroupsController_leaveGroup.
type GroupsControllerLeaveGroupResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// GroupsControllerLeaveGroup Leave the group.
func (c *Client) GroupsControllerLeaveGroup(ctx context.Context, request GroupsControllerLeaveGroupRequest) (*GroupsControllerLeaveGroupResponse, error) {
	path := RouteGroupsControllerLeaveGroup
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &GroupsControllerLeaveGroupResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// GroupsControllerPromoteToAdminRequest contains all path, query, and body inputs for GroupsController_promoteToAdmin.
type GroupsControllerPromoteToAdminRequest struct {
	// Session Session name.
	Session string
	// ID Group ID.
	ID   string
	Body ParticipantsRequest
}

// GroupsControllerPromoteToAdminResponse contains every response variant declared for GroupsController_promoteToAdmin.
type GroupsControllerPromoteToAdminResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// GroupsControllerPromoteToAdmin Promote participants to admin users.
func (c *Client) GroupsControllerPromoteToAdmin(ctx context.Context, request GroupsControllerPromoteToAdminRequest) (*GroupsControllerPromoteToAdminResponse, error) {
	path := RouteGroupsControllerPromoteToAdmin
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &GroupsControllerPromoteToAdminResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// GroupsControllerRefreshGroupsRequest contains all path, query, and body inputs for GroupsController_refreshGroups.
type GroupsControllerRefreshGroupsRequest struct {
	// Session Session name.
	Session string
}

// GroupsControllerRefreshGroupsResponse contains every response variant declared for GroupsController_refreshGroups.
type GroupsControllerRefreshGroupsResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// GroupsControllerRefreshGroups Refresh groups from the server.
func (c *Client) GroupsControllerRefreshGroups(ctx context.Context, request GroupsControllerRefreshGroupsRequest) (*GroupsControllerRefreshGroupsResponse, error) {
	path := RouteGroupsControllerRefreshGroups
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &GroupsControllerRefreshGroupsResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// GroupsControllerRemoveParticipantsRequest contains all path, query, and body inputs for GroupsController_removeParticipants.
type GroupsControllerRemoveParticipantsRequest struct {
	// Session Session name.
	Session string
	// ID Group ID.
	ID   string
	Body ParticipantsRequest
}

// GroupsControllerRemoveParticipantsResponse contains every response variant declared for GroupsController_removeParticipants.
type GroupsControllerRemoveParticipantsResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// GroupsControllerRemoveParticipants Remove participants.
func (c *Client) GroupsControllerRemoveParticipants(ctx context.Context, request GroupsControllerRemoveParticipantsRequest) (*GroupsControllerRemoveParticipantsResponse, error) {
	path := RouteGroupsControllerRemoveParticipants
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &GroupsControllerRemoveParticipantsResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// GroupsControllerRevokeInviteCodeRequest contains all path, query, and body inputs for GroupsController_revokeInviteCode.
type GroupsControllerRevokeInviteCodeRequest struct {
	// Session Session name.
	Session string
	// ID Group ID.
	ID string
}

// GroupsControllerRevokeInviteCodeResponse contains every response variant declared for GroupsController_revokeInviteCode.
type GroupsControllerRevokeInviteCodeResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *string
}

// GroupsControllerRevokeInviteCode Invalidates the current group invite code and generates a new one.
func (c *Client) GroupsControllerRevokeInviteCode(ctx context.Context, request GroupsControllerRevokeInviteCodeRequest) (*GroupsControllerRevokeInviteCodeResponse, error) {
	path := RouteGroupsControllerRevokeInviteCode
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &GroupsControllerRevokeInviteCodeResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded string
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// GroupsControllerSetDescriptionRequest contains all path, query, and body inputs for GroupsController_setDescription.
type GroupsControllerSetDescriptionRequest struct {
	// Session Session name.
	Session string
	// ID Group ID.
	ID   string
	Body DescriptionRequest
}

// GroupsControllerSetDescriptionResponse contains every response variant declared for GroupsController_setDescription.
type GroupsControllerSetDescriptionResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// GroupsControllerSetDescription Updates the group description.
func (c *Client) GroupsControllerSetDescription(ctx context.Context, request GroupsControllerSetDescriptionRequest) (*GroupsControllerSetDescriptionResponse, error) {
	path := RouteGroupsControllerSetDescription
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	raw, err := c.do(ctx, "PUT", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &GroupsControllerSetDescriptionResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("PUT", path, raw)
	}
}

// GroupsControllerSetInfoAdminOnlyRequest contains all path, query, and body inputs for GroupsController_setInfoAdminOnly.
type GroupsControllerSetInfoAdminOnlyRequest struct {
	// Session Session name.
	Session string
	// ID Group ID.
	ID   string
	Body SettingsSecurityChangeInfo
}

// GroupsControllerSetInfoAdminOnlyResponse contains every response variant declared for GroupsController_setInfoAdminOnly.
type GroupsControllerSetInfoAdminOnlyResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// GroupsControllerSetInfoAdminOnly Updates the group "info admin only" settings.
func (c *Client) GroupsControllerSetInfoAdminOnly(ctx context.Context, request GroupsControllerSetInfoAdminOnlyRequest) (*GroupsControllerSetInfoAdminOnlyResponse, error) {
	path := RouteGroupsControllerSetInfoAdminOnly
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	raw, err := c.do(ctx, "PUT", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &GroupsControllerSetInfoAdminOnlyResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("PUT", path, raw)
	}
}

// GroupsControllerSetMessagesAdminOnlyRequest contains all path, query, and body inputs for GroupsController_setMessagesAdminOnly.
type GroupsControllerSetMessagesAdminOnlyRequest struct {
	// Session Session name.
	Session string
	// ID Group ID.
	ID   string
	Body SettingsSecurityChangeInfo
}

// GroupsControllerSetMessagesAdminOnlyResponse contains every response variant declared for GroupsController_setMessagesAdminOnly.
type GroupsControllerSetMessagesAdminOnlyResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// GroupsControllerSetMessagesAdminOnly Update settings - who can send messages.
func (c *Client) GroupsControllerSetMessagesAdminOnly(ctx context.Context, request GroupsControllerSetMessagesAdminOnlyRequest) (*GroupsControllerSetMessagesAdminOnlyResponse, error) {
	path := RouteGroupsControllerSetMessagesAdminOnly
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	raw, err := c.do(ctx, "PUT", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &GroupsControllerSetMessagesAdminOnlyResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("PUT", path, raw)
	}
}

// GroupsControllerSetPictureRequest contains all path, query, and body inputs for GroupsController_setPicture.
type GroupsControllerSetPictureRequest struct {
	// ID Group ID.
	ID string
	// Session Session name.
	Session string
	Body    ProfilePictureRequest
}

// GroupsControllerSetPictureResponse contains every response variant declared for GroupsController_setPicture.
type GroupsControllerSetPictureResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *Result
}

// GroupsControllerSetPicture Set group picture.
func (c *Client) GroupsControllerSetPicture(ctx context.Context, request GroupsControllerSetPictureRequest) (*GroupsControllerSetPictureResponse, error) {
	path := RouteGroupsControllerSetPicture
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "PUT", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &GroupsControllerSetPictureResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded Result
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("PUT", path, raw)
	}
}

// GroupsControllerSetSubjectRequest contains all path, query, and body inputs for GroupsController_setSubject.
type GroupsControllerSetSubjectRequest struct {
	// Session Session name.
	Session string
	// ID Group ID.
	ID   string
	Body SubjectRequest
}

// GroupsControllerSetSubjectResponse contains every response variant declared for GroupsController_setSubject.
type GroupsControllerSetSubjectResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// GroupsControllerSetSubject Updates the group subject.
func (c *Client) GroupsControllerSetSubject(ctx context.Context, request GroupsControllerSetSubjectRequest) (*GroupsControllerSetSubjectResponse, error) {
	path := RouteGroupsControllerSetSubject
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{id}", url.PathEscape(formatParameter(request.ID)))
	query := url.Values{}
	raw, err := c.do(ctx, "PUT", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &GroupsControllerSetSubjectResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("PUT", path, raw)
	}
}

// HealthControllerCheckResponse contains every response variant declared for HealthController_check.
type HealthControllerCheckResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *HealthControllerCheckJSON200
	JSON503      *HealthControllerCheckJSON503
}

// HealthControllerCheck Check the health of the server.
func (c *Client) HealthControllerCheck(ctx context.Context) (*HealthControllerCheckResponse, error) {
	path := RouteHealthControllerCheck
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &HealthControllerCheckResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded HealthControllerCheckJSON200
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	case 503:
		var decoded HealthControllerCheckJSON503
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON503 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// LabelsControllerCreateRequest contains all path, query, and body inputs for LabelsController_create.
type LabelsControllerCreateRequest struct {
	// Session Session name.
	Session string
	Body    LabelBody
}

// LabelsControllerCreateResponse contains every response variant declared for LabelsController_create.
type LabelsControllerCreateResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON201      *Label
}

// LabelsControllerCreate Create a new label.
func (c *Client) LabelsControllerCreate(ctx context.Context, request LabelsControllerCreateRequest) (*LabelsControllerCreateResponse, error) {
	path := RouteLabelsControllerCreate
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &LabelsControllerCreateResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		var decoded Label
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON201 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// LabelsControllerDeleteRequest contains all path, query, and body inputs for LabelsController_delete.
type LabelsControllerDeleteRequest struct {
	// Session Session name.
	Session string
	LabelID string
}

// LabelsControllerDeleteResponse contains every response variant declared for LabelsController_delete.
type LabelsControllerDeleteResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *map[string]any
}

// LabelsControllerDelete Delete a label.
func (c *Client) LabelsControllerDelete(ctx context.Context, request LabelsControllerDeleteRequest) (*LabelsControllerDeleteResponse, error) {
	path := RouteLabelsControllerDelete
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{labelId}", url.PathEscape(formatParameter(request.LabelID)))
	query := url.Values{}
	raw, err := c.do(ctx, "DELETE", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &LabelsControllerDeleteResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded map[string]any
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("DELETE", path, raw)
	}
}

// LabelsControllerGetAllRequest contains all path, query, and body inputs for LabelsController_getAll.
type LabelsControllerGetAllRequest struct {
	// Session Session name.
	Session string
}

// LabelsControllerGetAllResponse contains every response variant declared for LabelsController_getAll.
type LabelsControllerGetAllResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *[]Label
}

// LabelsControllerGetAll Get all labels.
func (c *Client) LabelsControllerGetAll(ctx context.Context, request LabelsControllerGetAllRequest) (*LabelsControllerGetAllResponse, error) {
	path := RouteLabelsControllerGetAll
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &LabelsControllerGetAllResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded []Label
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// LabelsControllerGetChatLabelsRequest contains all path, query, and body inputs for LabelsController_getChatLabels.
type LabelsControllerGetChatLabelsRequest struct {
	// Session Session name.
	Session string
	// ChatID Chat ID.
	ChatID string
}

// LabelsControllerGetChatLabelsResponse contains every response variant declared for LabelsController_getChatLabels.
type LabelsControllerGetChatLabelsResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *[]Label
}

// LabelsControllerGetChatLabels Get labels for the chat.
func (c *Client) LabelsControllerGetChatLabels(ctx context.Context, request LabelsControllerGetChatLabelsRequest) (*LabelsControllerGetChatLabelsResponse, error) {
	path := RouteLabelsControllerGetChatLabels
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{chatId}", url.PathEscape(formatParameter(request.ChatID)))
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &LabelsControllerGetChatLabelsResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded []Label
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// LabelsControllerGetChatsByLabelRequest contains all path, query, and body inputs for LabelsController_getChatsByLabel.
type LabelsControllerGetChatsByLabelRequest struct {
	// Session Session name.
	Session string
	LabelID string
}

// LabelsControllerGetChatsByLabelResponse contains every response variant declared for LabelsController_getChatsByLabel.
type LabelsControllerGetChatsByLabelResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// LabelsControllerGetChatsByLabel Get chats by label.
func (c *Client) LabelsControllerGetChatsByLabel(ctx context.Context, request LabelsControllerGetChatsByLabelRequest) (*LabelsControllerGetChatsByLabelResponse, error) {
	path := RouteLabelsControllerGetChatsByLabel
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{labelId}", url.PathEscape(formatParameter(request.LabelID)))
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &LabelsControllerGetChatsByLabelResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// LabelsControllerPutChatLabelsRequest contains all path, query, and body inputs for LabelsController_putChatLabels.
type LabelsControllerPutChatLabelsRequest struct {
	// Session Session name.
	Session string
	// ChatID Chat ID.
	ChatID string
	Body   SetLabelsRequest
}

// LabelsControllerPutChatLabelsResponse contains every response variant declared for LabelsController_putChatLabels.
type LabelsControllerPutChatLabelsResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// LabelsControllerPutChatLabels Save labels for the chat.
func (c *Client) LabelsControllerPutChatLabels(ctx context.Context, request LabelsControllerPutChatLabelsRequest) (*LabelsControllerPutChatLabelsResponse, error) {
	path := RouteLabelsControllerPutChatLabels
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{chatId}", url.PathEscape(formatParameter(request.ChatID)))
	query := url.Values{}
	raw, err := c.do(ctx, "PUT", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &LabelsControllerPutChatLabelsResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("PUT", path, raw)
	}
}

// LabelsControllerUpdateRequest contains all path, query, and body inputs for LabelsController_update.
type LabelsControllerUpdateRequest struct {
	// Session Session name.
	Session string
	LabelID string
	Body    LabelBody
}

// LabelsControllerUpdateResponse contains every response variant declared for LabelsController_update.
type LabelsControllerUpdateResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *Label
}

// LabelsControllerUpdate Update a label.
func (c *Client) LabelsControllerUpdate(ctx context.Context, request LabelsControllerUpdateRequest) (*LabelsControllerUpdateResponse, error) {
	path := RouteLabelsControllerUpdate
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{labelId}", url.PathEscape(formatParameter(request.LabelID)))
	query := url.Values{}
	raw, err := c.do(ctx, "PUT", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &LabelsControllerUpdateResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded Label
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("PUT", path, raw)
	}
}

// LIDsControllerFindLIDByPhoneNumberRequest contains all path, query, and body inputs for LidsController_findLIDByPhoneNumber.
type LIDsControllerFindLIDByPhoneNumberRequest struct {
	// Session Session name.
	Session     string
	PhoneNumber string
}

// LIDsControllerFindLIDByPhoneNumberResponse contains every response variant declared for LidsController_findLIDByPhoneNumber.
type LIDsControllerFindLIDByPhoneNumberResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *LIDToPhoneNumber
}

// LIDsControllerFindLIDByPhoneNumber Get lid by phone number (chat id).
func (c *Client) LIDsControllerFindLIDByPhoneNumber(ctx context.Context, request LIDsControllerFindLIDByPhoneNumberRequest) (*LIDsControllerFindLIDByPhoneNumberResponse, error) {
	path := RouteLIDsControllerFindLIDByPhoneNumber
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{phoneNumber}", url.PathEscape(formatParameter(request.PhoneNumber)))
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &LIDsControllerFindLIDByPhoneNumberResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded LIDToPhoneNumber
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// LIDsControllerFindPNByLIDRequest contains all path, query, and body inputs for LidsController_findPNByLid.
type LIDsControllerFindPNByLIDRequest struct {
	// Session Session name.
	Session string
	LID     string
}

// LIDsControllerFindPNByLIDResponse contains every response variant declared for LidsController_findPNByLid.
type LIDsControllerFindPNByLIDResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *LIDToPhoneNumber
}

// LIDsControllerFindPNByLID Get phone number by lid.
func (c *Client) LIDsControllerFindPNByLID(ctx context.Context, request LIDsControllerFindPNByLIDRequest) (*LIDsControllerFindPNByLIDResponse, error) {
	path := RouteLIDsControllerFindPNByLID
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{lid}", url.PathEscape(formatParameter(request.LID)))
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &LIDsControllerFindPNByLIDResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded LIDToPhoneNumber
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// LIDsControllerGetAllRequest contains all path, query, and body inputs for LidsController_getAll.
type LIDsControllerGetAllRequest struct {
	// Session Session name.
	Session string
	Limit   *float64
	Offset  *float64
}

// LIDsControllerGetAllResponse contains every response variant declared for LidsController_getAll.
type LIDsControllerGetAllResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *[]LIDToPhoneNumber
}

// LIDsControllerGetAll Get all known lids to phone number mapping.
func (c *Client) LIDsControllerGetAll(ctx context.Context, request LIDsControllerGetAllRequest) (*LIDsControllerGetAllResponse, error) {
	path := RouteLIDsControllerGetAll
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	if request.Limit != nil {
		query.Add("limit", formatParameter(*request.Limit))
	}
	if request.Offset != nil {
		query.Add("offset", formatParameter(*request.Offset))
	}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &LIDsControllerGetAllResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded []LIDToPhoneNumber
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// LIDsControllerGetLIDsCountRequest contains all path, query, and body inputs for LidsController_getLidsCount.
type LIDsControllerGetLIDsCountRequest struct {
	// Session Session name.
	Session string
}

// LIDsControllerGetLIDsCountResponse contains every response variant declared for LidsController_getLidsCount.
type LIDsControllerGetLIDsCountResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *CountResponse
}

// LIDsControllerGetLIDsCount Get the number of known lids.
func (c *Client) LIDsControllerGetLIDsCount(ctx context.Context, request LIDsControllerGetLIDsCountRequest) (*LIDsControllerGetLIDsCountResponse, error) {
	path := RouteLIDsControllerGetLIDsCount
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &LIDsControllerGetLIDsCountResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded CountResponse
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// McpControllerPostResponse contains every response variant declared for McpController_post.
type McpControllerPostResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// McpControllerPost calls POST /mcp.
func (c *Client) McpControllerPost(ctx context.Context) (*McpControllerPostResponse, error) {
	path := RouteMcpControllerPost
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, nil, false)
	if err != nil {
		return nil, err
	}
	result := &McpControllerPostResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// MediaControllerConvertVideoRequest contains all path, query, and body inputs for MediaController_convertVideo.
type MediaControllerConvertVideoRequest struct {
	// Session Session name.
	Session string
	Body    VideoFileDTO
}

// MediaControllerConvertVideoResponse contains every response variant declared for MediaController_convertVideo.
type MediaControllerConvertVideoResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *Base64File
	Binary200    []byte
}

// MediaControllerConvertVideo Convert video to WhatsApp format (mp4).
func (c *Client) MediaControllerConvertVideo(ctx context.Context, request MediaControllerConvertVideoRequest) (*MediaControllerConvertVideoResponse, error) {
	path := RouteMediaControllerConvertVideo
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &MediaControllerConvertVideoResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		if strings.HasPrefix(result.ContentType, MediaTypeJSON) {
			var decoded Base64File
			if err := decodeJSON(raw.body, &decoded); err != nil {
				return nil, err
			}
			result.JSON200 = &decoded
		} else {
			result.Binary200 = append([]byte(nil), raw.body...)
		}
		return result, nil
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// MediaControllerConvertVoiceRequest contains all path, query, and body inputs for MediaController_convertVoice.
type MediaControllerConvertVoiceRequest struct {
	// Session Session name.
	Session string
	Body    VoiceFileDTO
}

// MediaControllerConvertVoiceResponse contains every response variant declared for MediaController_convertVoice.
type MediaControllerConvertVoiceResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *Base64File
	Binary200    []byte
}

// MediaControllerConvertVoice Convert voice to WhatsApp format (opus).
func (c *Client) MediaControllerConvertVoice(ctx context.Context, request MediaControllerConvertVoiceRequest) (*MediaControllerConvertVoiceResponse, error) {
	path := RouteMediaControllerConvertVoice
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &MediaControllerConvertVoiceResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		if strings.HasPrefix(result.ContentType, MediaTypeJSON) {
			var decoded Base64File
			if err := decodeJSON(raw.body, &decoded); err != nil {
				return nil, err
			}
			result.JSON200 = &decoded
		} else {
			result.Binary200 = append([]byte(nil), raw.body...)
		}
		return result, nil
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// PingControllerPingResponse contains every response variant declared for PingController_ping.
type PingControllerPingResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *PingResponse
}

// PingControllerPing Ping the server.
func (c *Client) PingControllerPing(ctx context.Context) (*PingControllerPingResponse, error) {
	path := RoutePingControllerPing
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, false)
	if err != nil {
		return nil, err
	}
	result := &PingControllerPingResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded PingResponse
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// PresenceControllerGetPresenceRequest contains all path, query, and body inputs for PresenceController_getPresence.
type PresenceControllerGetPresenceRequest struct {
	// Session Session name.
	Session string
	// ChatID Chat ID.
	ChatID string
}

// PresenceControllerGetPresenceResponse contains every response variant declared for PresenceController_getPresence.
type PresenceControllerGetPresenceResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *WAHAChatPresences
}

// PresenceControllerGetPresence Get the presence for the chat id. If it hasn't been subscribed - it also subscribes to it.
func (c *Client) PresenceControllerGetPresence(ctx context.Context, request PresenceControllerGetPresenceRequest) (*PresenceControllerGetPresenceResponse, error) {
	path := RoutePresenceControllerGetPresence
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{chatId}", url.PathEscape(formatParameter(request.ChatID)))
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &PresenceControllerGetPresenceResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded WAHAChatPresences
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// PresenceControllerGetPresenceAllRequest contains all path, query, and body inputs for PresenceController_getPresenceAll.
type PresenceControllerGetPresenceAllRequest struct {
	// Session Session name.
	Session string
}

// PresenceControllerGetPresenceAllResponse contains every response variant declared for PresenceController_getPresenceAll.
type PresenceControllerGetPresenceAllResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *[]WAHAChatPresences
}

// PresenceControllerGetPresenceAll Get all subscribed presence information.
func (c *Client) PresenceControllerGetPresenceAll(ctx context.Context, request PresenceControllerGetPresenceAllRequest) (*PresenceControllerGetPresenceAllResponse, error) {
	path := RoutePresenceControllerGetPresenceAll
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &PresenceControllerGetPresenceAllResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded []WAHAChatPresences
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// PresenceControllerSetPresenceRequest contains all path, query, and body inputs for PresenceController_setPresence.
type PresenceControllerSetPresenceRequest struct {
	// Session Session name.
	Session string
	Body    WAHASessionPresence
}

// PresenceControllerSetPresenceResponse contains every response variant declared for PresenceController_setPresence.
type PresenceControllerSetPresenceResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// PresenceControllerSetPresence Set session presence.
func (c *Client) PresenceControllerSetPresence(ctx context.Context, request PresenceControllerSetPresenceRequest) (*PresenceControllerSetPresenceResponse, error) {
	path := RoutePresenceControllerSetPresence
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &PresenceControllerSetPresenceResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// PresenceControllerSubscribeRequest contains all path, query, and body inputs for PresenceController_subscribe.
type PresenceControllerSubscribeRequest struct {
	// Session Session name.
	Session string
	// ChatID Chat ID.
	ChatID string
}

// PresenceControllerSubscribeResponse contains every response variant declared for PresenceController_subscribe.
type PresenceControllerSubscribeResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// PresenceControllerSubscribe Subscribe to presence events for the chat.
func (c *Client) PresenceControllerSubscribe(ctx context.Context, request PresenceControllerSubscribeRequest) (*PresenceControllerSubscribeResponse, error) {
	path := RoutePresenceControllerSubscribe
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	path = strings.ReplaceAll(path, "{chatId}", url.PathEscape(formatParameter(request.ChatID)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &PresenceControllerSubscribeResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ProfileControllerDeleteProfilePictureRequest contains all path, query, and body inputs for ProfileController_deleteProfilePicture.
type ProfileControllerDeleteProfilePictureRequest struct {
	// Session Session name.
	Session string
}

// ProfileControllerDeleteProfilePictureResponse contains every response variant declared for ProfileController_deleteProfilePicture.
type ProfileControllerDeleteProfilePictureResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *Result
}

// ProfileControllerDeleteProfilePicture Delete profile picture.
func (c *Client) ProfileControllerDeleteProfilePicture(ctx context.Context, request ProfileControllerDeleteProfilePictureRequest) (*ProfileControllerDeleteProfilePictureResponse, error) {
	path := RouteProfileControllerDeleteProfilePicture
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "DELETE", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ProfileControllerDeleteProfilePictureResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded Result
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("DELETE", path, raw)
	}
}

// ProfileControllerGetMyProfileRequest contains all path, query, and body inputs for ProfileController_getMyProfile.
type ProfileControllerGetMyProfileRequest struct {
	// Session Session name.
	Session string
}

// ProfileControllerGetMyProfileResponse contains every response variant declared for ProfileController_getMyProfile.
type ProfileControllerGetMyProfileResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *MyProfile
}

// ProfileControllerGetMyProfile Get my profile.
func (c *Client) ProfileControllerGetMyProfile(ctx context.Context, request ProfileControllerGetMyProfileRequest) (*ProfileControllerGetMyProfileResponse, error) {
	path := RouteProfileControllerGetMyProfile
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ProfileControllerGetMyProfileResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded MyProfile
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// ProfileControllerSetProfileNameRequest contains all path, query, and body inputs for ProfileController_setProfileName.
type ProfileControllerSetProfileNameRequest struct {
	// Session Session name.
	Session string
	Body    ProfileNameRequest
}

// ProfileControllerSetProfileNameResponse contains every response variant declared for ProfileController_setProfileName.
type ProfileControllerSetProfileNameResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *Result
}

// ProfileControllerSetProfileName Set my profile name.
func (c *Client) ProfileControllerSetProfileName(ctx context.Context, request ProfileControllerSetProfileNameRequest) (*ProfileControllerSetProfileNameResponse, error) {
	path := RouteProfileControllerSetProfileName
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "PUT", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ProfileControllerSetProfileNameResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded Result
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("PUT", path, raw)
	}
}

// ProfileControllerSetProfilePictureRequest contains all path, query, and body inputs for ProfileController_setProfilePicture.
type ProfileControllerSetProfilePictureRequest struct {
	// Session Session name.
	Session string
	Body    ProfilePictureRequest
}

// ProfileControllerSetProfilePictureResponse contains every response variant declared for ProfileController_setProfilePicture.
type ProfileControllerSetProfilePictureResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *Result
}

// ProfileControllerSetProfilePicture Set profile picture.
func (c *Client) ProfileControllerSetProfilePicture(ctx context.Context, request ProfileControllerSetProfilePictureRequest) (*ProfileControllerSetProfilePictureResponse, error) {
	path := RouteProfileControllerSetProfilePicture
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "PUT", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ProfileControllerSetProfilePictureResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded Result
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("PUT", path, raw)
	}
}

// ProfileControllerSetProfileStatusRequest contains all path, query, and body inputs for ProfileController_setProfileStatus.
type ProfileControllerSetProfileStatusRequest struct {
	// Session Session name.
	Session string
	Body    ProfileStatusRequest
}

// ProfileControllerSetProfileStatusResponse contains every response variant declared for ProfileController_setProfileStatus.
type ProfileControllerSetProfileStatusResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *Result
}

// ProfileControllerSetProfileStatus Set profile status (About).
func (c *Client) ProfileControllerSetProfileStatus(ctx context.Context, request ProfileControllerSetProfileStatusRequest) (*ProfileControllerSetProfileStatusResponse, error) {
	path := RouteProfileControllerSetProfileStatus
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "PUT", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ProfileControllerSetProfileStatusResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded Result
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("PUT", path, raw)
	}
}

// ScreenshotControllerScreenshotRequest contains all path, query, and body inputs for ScreenshotController_screenshot.
type ScreenshotControllerScreenshotRequest struct {
	Session string
}

// ScreenshotControllerScreenshotResponse contains every response variant declared for ScreenshotController_screenshot.
type ScreenshotControllerScreenshotResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *Base64File
	Binary200    []byte
}

// ScreenshotControllerScreenshot Get a screenshot of the current WhatsApp session (**WEBJS/WPP** only).
func (c *Client) ScreenshotControllerScreenshot(ctx context.Context, request ScreenshotControllerScreenshotRequest) (*ScreenshotControllerScreenshotResponse, error) {
	path := RouteScreenshotControllerScreenshot
	query := url.Values{}
	query.Add("session", formatParameter(request.Session))
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ScreenshotControllerScreenshotResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		if strings.HasPrefix(result.ContentType, MediaTypeJSON) {
			var decoded Base64File
			if err := decodeJSON(raw.body, &decoded); err != nil {
				return nil, err
			}
			result.JSON200 = &decoded
		} else {
			result.Binary200 = append([]byte(nil), raw.body...)
		}
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// ServerControllerEnvironmentRequest contains all path, query, and body inputs for ServerController_environment.
type ServerControllerEnvironmentRequest struct {
	// All Include all environment variables.
	All *bool
}

// ServerControllerEnvironmentResponse contains every response variant declared for ServerController_environment.
type ServerControllerEnvironmentResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *map[string]any
}

// ServerControllerEnvironment Get the server environment.
func (c *Client) ServerControllerEnvironment(ctx context.Context, request ServerControllerEnvironmentRequest) (*ServerControllerEnvironmentResponse, error) {
	path := RouteServerControllerEnvironment
	query := url.Values{}
	if request.All != nil {
		query.Add("all", formatParameter(*request.All))
	}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ServerControllerEnvironmentResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded map[string]any
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// ServerControllerGetResponse contains every response variant declared for ServerController_get.
type ServerControllerGetResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *WAHAEnvironment
}

// ServerControllerGet Get the version of the server.
func (c *Client) ServerControllerGet(ctx context.Context) (*ServerControllerGetResponse, error) {
	path := RouteServerControllerGet
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ServerControllerGetResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded WAHAEnvironment
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// ServerControllerStatusResponse contains every response variant declared for ServerController_status.
type ServerControllerStatusResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *ServerStatusResponse
}

// ServerControllerStatus Get the server status.
func (c *Client) ServerControllerStatus(ctx context.Context) (*ServerControllerStatusResponse, error) {
	path := RouteServerControllerStatus
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ServerControllerStatusResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded ServerStatusResponse
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// ServerControllerStopRequest contains all path, query, and body inputs for ServerController_stop.
type ServerControllerStopRequest struct {
	Body StopRequest
}

// ServerControllerStopResponse contains every response variant declared for ServerController_stop.
type ServerControllerStopResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON201      *StopResponse
}

// ServerControllerStop Stop (and restart) the server.
func (c *Client) ServerControllerStop(ctx context.Context, request ServerControllerStopRequest) (*ServerControllerStopResponse, error) {
	path := RouteServerControllerStop
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &ServerControllerStopResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		var decoded StopResponse
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON201 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// ServerDebugControllerBrowserTraceRequest contains all path, query, and body inputs for ServerDebugController_browserTrace.
type ServerDebugControllerBrowserTraceRequest struct {
	// Session Session name.
	Session string
	// Seconds How many seconds to trace.
	Seconds float64
	// Categories Categories to trace (all by default).
	Categories []string
}

// ServerDebugControllerBrowserTraceResponse contains every response variant declared for ServerDebugController_browserTrace.
type ServerDebugControllerBrowserTraceResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ServerDebugControllerBrowserTrace Collect and get a trace.json for Chrome DevTools.
func (c *Client) ServerDebugControllerBrowserTrace(ctx context.Context, request ServerDebugControllerBrowserTraceRequest) (*ServerDebugControllerBrowserTraceResponse, error) {
	path := RouteServerDebugControllerBrowserTrace
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	query.Add("seconds", formatParameter(request.Seconds))
	for _, item := range request.Categories {
		query.Add("categories", formatParameter(item))
	}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ServerDebugControllerBrowserTraceResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// ServerDebugControllerCPUProfileRequest contains all path, query, and body inputs for ServerDebugController_cpuProfile.
type ServerDebugControllerCPUProfileRequest struct {
	// Seconds How many seconds to sample CPU.
	Seconds *float64
}

// ServerDebugControllerCPUProfileResponse contains every response variant declared for ServerDebugController_cpuProfile.
type ServerDebugControllerCPUProfileResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ServerDebugControllerCPUProfile Collect and return a CPU profile for the current nodejs process.
func (c *Client) ServerDebugControllerCPUProfile(ctx context.Context, request ServerDebugControllerCPUProfileRequest) (*ServerDebugControllerCPUProfileResponse, error) {
	path := RouteServerDebugControllerCPUProfile
	query := url.Values{}
	if request.Seconds != nil {
		query.Add("seconds", formatParameter(*request.Seconds))
	}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ServerDebugControllerCPUProfileResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// ServerDebugControllerHeapsnapshotResponse contains every response variant declared for ServerDebugController_heapsnapshot.
type ServerDebugControllerHeapsnapshotResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// ServerDebugControllerHeapsnapshot Return a heapsnapshot for the current nodejs process.
func (c *Client) ServerDebugControllerHeapsnapshot(ctx context.Context) (*ServerDebugControllerHeapsnapshotResponse, error) {
	path := RouteServerDebugControllerHeapsnapshot
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &ServerDebugControllerHeapsnapshotResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// SessionsControllerDEPRACATEDStartRequest contains all path, query, and body inputs for SessionsController_DEPRACATED_start.
type SessionsControllerDEPRACATEDStartRequest struct {
	Body SessionStartDeprecatedRequest
}

// SessionsControllerDEPRACATEDStartResponse contains every response variant declared for SessionsController_DEPRACATED_start.
type SessionsControllerDEPRACATEDStartResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON201      *SessionDTO
}

// SessionsControllerDEPRACATEDStart Deprecated: Upsert and Start session.
func (c *Client) SessionsControllerDEPRACATEDStart(ctx context.Context, request SessionsControllerDEPRACATEDStartRequest) (*SessionsControllerDEPRACATEDStartResponse, error) {
	path := RouteSessionsControllerDEPRACATEDStart
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &SessionsControllerDEPRACATEDStartResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		var decoded SessionDTO
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON201 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// SessionsControllerDEPRECATEDLogoutRequest contains all path, query, and body inputs for SessionsController_DEPRECATED_logout.
type SessionsControllerDEPRECATEDLogoutRequest struct {
	Body SessionLogoutDeprecatedRequest
}

// SessionsControllerDEPRECATEDLogoutResponse contains every response variant declared for SessionsController_DEPRECATED_logout.
type SessionsControllerDEPRECATEDLogoutResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// SessionsControllerDEPRECATEDLogout Deprecated: Logout and Delete session.
func (c *Client) SessionsControllerDEPRECATEDLogout(ctx context.Context, request SessionsControllerDEPRECATEDLogoutRequest) (*SessionsControllerDEPRECATEDLogoutResponse, error) {
	path := RouteSessionsControllerDEPRECATEDLogout
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &SessionsControllerDEPRECATEDLogoutResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// SessionsControllerDEPRECATEDStopRequest contains all path, query, and body inputs for SessionsController_DEPRECATED_stop.
type SessionsControllerDEPRECATEDStopRequest struct {
	Body SessionStopDeprecatedRequest
}

// SessionsControllerDEPRECATEDStopResponse contains every response variant declared for SessionsController_DEPRECATED_stop.
type SessionsControllerDEPRECATEDStopResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// SessionsControllerDEPRECATEDStop Deprecated: Stop (and Logout if asked) session.
func (c *Client) SessionsControllerDEPRECATEDStop(ctx context.Context, request SessionsControllerDEPRECATEDStopRequest) (*SessionsControllerDEPRECATEDStopResponse, error) {
	path := RouteSessionsControllerDEPRECATEDStop
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &SessionsControllerDEPRECATEDStopResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// SessionsControllerCreateRequest contains all path, query, and body inputs for SessionsController_create.
type SessionsControllerCreateRequest struct {
	Body SessionCreateRequest
}

// SessionsControllerCreateResponse contains every response variant declared for SessionsController_create.
type SessionsControllerCreateResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON201      *SessionDTO
}

// SessionsControllerCreate Create a session.
func (c *Client) SessionsControllerCreate(ctx context.Context, request SessionsControllerCreateRequest) (*SessionsControllerCreateResponse, error) {
	path := RouteSessionsControllerCreate
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &SessionsControllerCreateResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		var decoded SessionDTO
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON201 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// SessionsControllerDeleteRequest contains all path, query, and body inputs for SessionsController_delete.
type SessionsControllerDeleteRequest struct {
	// Session Session name.
	Session string
}

// SessionsControllerDeleteResponse contains every response variant declared for SessionsController_delete.
type SessionsControllerDeleteResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// SessionsControllerDelete Delete the session.
func (c *Client) SessionsControllerDelete(ctx context.Context, request SessionsControllerDeleteRequest) (*SessionsControllerDeleteResponse, error) {
	path := RouteSessionsControllerDelete
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "DELETE", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &SessionsControllerDeleteResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		return result, nil
	default:
		return nil, unexpectedStatus("DELETE", path, raw)
	}
}

// SessionsControllerGetRequest contains all path, query, and body inputs for SessionsController_get.
type SessionsControllerGetRequest struct {
	// Session Session name.
	Session string
	// Expand Expand additional session details.
	Expand *[]SessionsControllerGetRequestExpandItem
}

// SessionsControllerGetResponse contains every response variant declared for SessionsController_get.
type SessionsControllerGetResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *SessionInfo
}

// SessionsControllerGet Get session information.
func (c *Client) SessionsControllerGet(ctx context.Context, request SessionsControllerGetRequest) (*SessionsControllerGetResponse, error) {
	path := RouteSessionsControllerGet
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	if request.Expand != nil {
		for _, item := range *request.Expand {
			query.Add("expand", formatParameter(item))
		}
	}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &SessionsControllerGetResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded SessionInfo
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// SessionsControllerGetMeRequest contains all path, query, and body inputs for SessionsController_getMe.
type SessionsControllerGetMeRequest struct {
	// Session Session name.
	Session string
}

// SessionsControllerGetMeResponse contains every response variant declared for SessionsController_getMe.
type SessionsControllerGetMeResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *MeInfo
}

// SessionsControllerGetMe Get information about the authenticated account.
func (c *Client) SessionsControllerGetMe(ctx context.Context, request SessionsControllerGetMeRequest) (*SessionsControllerGetMeResponse, error) {
	path := RouteSessionsControllerGetMe
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &SessionsControllerGetMeResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded MeInfo
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// SessionsControllerListRequest contains all path, query, and body inputs for SessionsController_list.
type SessionsControllerListRequest struct {
	// Expand Expand additional session details.
	Expand *[]SessionsControllerListRequestExpandItem
	// All Return all sessions, including those that are in the STOPPED state.
	All *bool
}

// SessionsControllerListResponse contains every response variant declared for SessionsController_list.
type SessionsControllerListResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *[]SessionInfo
}

// SessionsControllerList List all sessions.
func (c *Client) SessionsControllerList(ctx context.Context, request SessionsControllerListRequest) (*SessionsControllerListResponse, error) {
	path := RouteSessionsControllerList
	query := url.Values{}
	if request.Expand != nil {
		for _, item := range *request.Expand {
			query.Add("expand", formatParameter(item))
		}
	}
	if request.All != nil {
		query.Add("all", formatParameter(*request.All))
	}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &SessionsControllerListResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded []SessionInfo
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// SessionsControllerLogoutRequest contains all path, query, and body inputs for SessionsController_logout.
type SessionsControllerLogoutRequest struct {
	// Session Session name.
	Session string
}

// SessionsControllerLogoutResponse contains every response variant declared for SessionsController_logout.
type SessionsControllerLogoutResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON201      *SessionDTO
}

// SessionsControllerLogout Logout from the session.
func (c *Client) SessionsControllerLogout(ctx context.Context, request SessionsControllerLogoutRequest) (*SessionsControllerLogoutResponse, error) {
	path := RouteSessionsControllerLogout
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &SessionsControllerLogoutResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		var decoded SessionDTO
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON201 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// SessionsControllerRestartRequest contains all path, query, and body inputs for SessionsController_restart.
type SessionsControllerRestartRequest struct {
	// Session Session name.
	Session string
}

// SessionsControllerRestartResponse contains every response variant declared for SessionsController_restart.
type SessionsControllerRestartResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON201      *SessionDTO
}

// SessionsControllerRestart Restart the session.
func (c *Client) SessionsControllerRestart(ctx context.Context, request SessionsControllerRestartRequest) (*SessionsControllerRestartResponse, error) {
	path := RouteSessionsControllerRestart
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &SessionsControllerRestartResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		var decoded SessionDTO
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON201 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// SessionsControllerStartRequest contains all path, query, and body inputs for SessionsController_start.
type SessionsControllerStartRequest struct {
	// Session Session name.
	Session string
}

// SessionsControllerStartResponse contains every response variant declared for SessionsController_start.
type SessionsControllerStartResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON201      *SessionDTO
}

// SessionsControllerStart Start the session.
func (c *Client) SessionsControllerStart(ctx context.Context, request SessionsControllerStartRequest) (*SessionsControllerStartResponse, error) {
	path := RouteSessionsControllerStart
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &SessionsControllerStartResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		var decoded SessionDTO
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON201 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// SessionsControllerStopRequest contains all path, query, and body inputs for SessionsController_stop.
type SessionsControllerStopRequest struct {
	// Session Session name.
	Session string
}

// SessionsControllerStopResponse contains every response variant declared for SessionsController_stop.
type SessionsControllerStopResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON201      *SessionDTO
}

// SessionsControllerStop Stop the session.
func (c *Client) SessionsControllerStop(ctx context.Context, request SessionsControllerStopRequest) (*SessionsControllerStopResponse, error) {
	path := RouteSessionsControllerStop
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &SessionsControllerStopResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		var decoded SessionDTO
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON201 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// SessionsControllerUpdateRequest contains all path, query, and body inputs for SessionsController_update.
type SessionsControllerUpdateRequest struct {
	// Session Session name.
	Session string
	Body    SessionUpdateRequest
}

// SessionsControllerUpdateResponse contains every response variant declared for SessionsController_update.
type SessionsControllerUpdateResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *SessionDTO
}

// SessionsControllerUpdate Update a session.
func (c *Client) SessionsControllerUpdate(ctx context.Context, request SessionsControllerUpdateRequest) (*SessionsControllerUpdateResponse, error) {
	path := RouteSessionsControllerUpdate
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "PUT", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &SessionsControllerUpdateResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded SessionDTO
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("PUT", path, raw)
	}
}

// StatusControllerDeleteStatusRequest contains all path, query, and body inputs for StatusController_deleteStatus.
type StatusControllerDeleteStatusRequest struct {
	// Session Session name.
	Session string
	Body    DeleteStatusRequest
}

// StatusControllerDeleteStatusResponse contains every response variant declared for StatusController_deleteStatus.
type StatusControllerDeleteStatusResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// StatusControllerDeleteStatus DELETE sent status.
func (c *Client) StatusControllerDeleteStatus(ctx context.Context, request StatusControllerDeleteStatusRequest) (*StatusControllerDeleteStatusResponse, error) {
	path := RouteStatusControllerDeleteStatus
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &StatusControllerDeleteStatusResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// StatusControllerGetNewMessageIDRequest contains all path, query, and body inputs for StatusController_getNewMessageId.
type StatusControllerGetNewMessageIDRequest struct {
	// Session Session name.
	Session string
}

// StatusControllerGetNewMessageIDResponse contains every response variant declared for StatusController_getNewMessageId.
type StatusControllerGetNewMessageIDResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *NewMessageIDResponse
}

// StatusControllerGetNewMessageID Generate message ID you can use to batch contacts.
func (c *Client) StatusControllerGetNewMessageID(ctx context.Context, request StatusControllerGetNewMessageIDRequest) (*StatusControllerGetNewMessageIDResponse, error) {
	path := RouteStatusControllerGetNewMessageID
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &StatusControllerGetNewMessageIDResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded NewMessageIDResponse
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}

// StatusControllerSendImageStatusRequest contains all path, query, and body inputs for StatusController_sendImageStatus.
type StatusControllerSendImageStatusRequest struct {
	// Session Session name.
	Session string
	Body    ImageStatus
}

// StatusControllerSendImageStatusResponse contains every response variant declared for StatusController_sendImageStatus.
type StatusControllerSendImageStatusResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// StatusControllerSendImageStatus Send image status.
func (c *Client) StatusControllerSendImageStatus(ctx context.Context, request StatusControllerSendImageStatusRequest) (*StatusControllerSendImageStatusResponse, error) {
	path := RouteStatusControllerSendImageStatus
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &StatusControllerSendImageStatusResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// StatusControllerSendTextStatusRequest contains all path, query, and body inputs for StatusController_sendTextStatus.
type StatusControllerSendTextStatusRequest struct {
	// Session Session name.
	Session string
	Body    TextStatus
}

// StatusControllerSendTextStatusResponse contains every response variant declared for StatusController_sendTextStatus.
type StatusControllerSendTextStatusResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// StatusControllerSendTextStatus Send text status.
func (c *Client) StatusControllerSendTextStatus(ctx context.Context, request StatusControllerSendTextStatusRequest) (*StatusControllerSendTextStatusResponse, error) {
	path := RouteStatusControllerSendTextStatus
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &StatusControllerSendTextStatusResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// StatusControllerSendVideoStatusRequest contains all path, query, and body inputs for StatusController_sendVideoStatus.
type StatusControllerSendVideoStatusRequest struct {
	// Session Session name.
	Session string
	Body    VideoStatus
}

// StatusControllerSendVideoStatusResponse contains every response variant declared for StatusController_sendVideoStatus.
type StatusControllerSendVideoStatusResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// StatusControllerSendVideoStatus Send video status.
func (c *Client) StatusControllerSendVideoStatus(ctx context.Context, request StatusControllerSendVideoStatusRequest) (*StatusControllerSendVideoStatusResponse, error) {
	path := RouteStatusControllerSendVideoStatus
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &StatusControllerSendVideoStatusResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// StatusControllerSendVoiceStatusRequest contains all path, query, and body inputs for StatusController_sendVoiceStatus.
type StatusControllerSendVoiceStatusRequest struct {
	// Session Session name.
	Session string
	Body    VoiceStatus
}

// StatusControllerSendVoiceStatusResponse contains every response variant declared for StatusController_sendVoiceStatus.
type StatusControllerSendVoiceStatusResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
}

// StatusControllerSendVoiceStatus Send voice status.
func (c *Client) StatusControllerSendVoiceStatus(ctx context.Context, request StatusControllerSendVoiceStatusRequest) (*StatusControllerSendVoiceStatusResponse, error) {
	path := RouteStatusControllerSendVoiceStatus
	path = strings.ReplaceAll(path, "{session}", url.PathEscape(formatParameter(request.Session)))
	query := url.Values{}
	raw, err := c.do(ctx, "POST", path, query, request.Body, true)
	if err != nil {
		return nil, err
	}
	result := &StatusControllerSendVoiceStatusResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 201:
		return result, nil
	default:
		return nil, unexpectedStatus("POST", path, raw)
	}
}

// VersionControllerGetResponse contains every response variant declared for VersionController_get.
type VersionControllerGetResponse struct {
	StatusCode   int
	ContentType  string
	Header       http.Header
	Body         []byte
	HTTPResponse *http.Response
	JSON200      *WAHAEnvironment
}

// VersionControllerGet Deprecated: Get the server version.
func (c *Client) VersionControllerGet(ctx context.Context) (*VersionControllerGetResponse, error) {
	path := RouteVersionControllerGet
	query := url.Values{}
	raw, err := c.do(ctx, "GET", path, query, nil, true)
	if err != nil {
		return nil, err
	}
	result := &VersionControllerGetResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}
	switch raw.response.StatusCode {
	case 200:
		var decoded WAHAEnvironment
		if err := decodeJSON(raw.body, &decoded); err != nil {
			return nil, err
		}
		result.JSON200 = &decoded
		return result, nil
	default:
		return nil, unexpectedStatus("GET", path, raw)
	}
}
