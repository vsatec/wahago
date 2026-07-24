<!-- Code generated from internal/spec/openapi.json; DO NOT EDIT. -->
# wahago API reference

OpenAPI version: `2026.7.1`  
OpenAPI SHA-256: `3ad7163a00d9abce2294fce142ad2a00a4e21df3c3e4c2238d11d08d157ab72f`

This reference documents every client method and generated model in the bundled WAHA contract. Regenerate it with `go generate ./...`.

## Client construction

```go
client, err := wahago.NewClient(options ...wahago.ClientOption)
```

`NewClient` uses `DefaultBaseURL` and `http.DefaultClient`. Nil options are ignored. The resulting client is safe for concurrent use after construction.

| Option | Input | Effect | Errors |
|---|---|---|---|
| `WithBaseURL` | `rawURL string` | Sets an absolute server URL; a trailing slash is optional. | Invalid URL or a URL without scheme/host. |
| `WithHTTPClient` | `HTTPClient` | Replaces the HTTP transport, for example to add timeouts, tracing, or retries. | Nil client. |
| `WithAPIKey` | `apiKey string` | Sends the value as `X-Api-Key` on secured operations. | None. An empty key omits the header. |
| `WithRequestEditor` | `RequestEditor` | Appends a hook invoked immediately before each request is sent. | Nil editor; hook failures are wrapped and returned by the operation. |

## Responses and errors

Every successful call returns an operation-specific response envelope. Declared HTTP statuses, including declared error statuses, return a response and a nil error. Inspect the matching `JSON<status>` or `Binary<status>` field.

| Field | Type | Meaning |
|---|---|---|
| `StatusCode` | `int` | HTTP status declared by the operation. |
| `ContentType` | `string` | Response `Content-Type` header. |
| `Header` | `http.Header` | Clone of all response headers. |
| `Body` | `[]byte` | Unmodified response body. |
| `HTTPResponse` | `*http.Response` | Original response with a readable, restored body. |
| `JSON<status>` | operation-specific pointer | Decoded JSON for a declared status. |
| `Binary<status>` | `[]byte` | Binary payload for a declared status. |

An undeclared HTTP status returns `*APIError`; its `StatusCode`, `Method`, route `URL`, cloned `Header`, and raw `Body` remain available through `errors.As`. Other errors cover a nil context, JSON encoding, request creation, request editors, transport execution, a nil transport response, body reads, and JSON decoding. Wrapped errors support `errors.Is`/`errors.As` where the underlying error does. The client does not validate required request fields before sending.

```go
var apiErr *wahago.APIError
if errors.As(err, &apiErr) {
    log.Printf("WAHA returned %d: %s", apiErr.StatusCode, apiErr.Body)
}
```

## Operations

### ✅ Presence

<!-- OpenAPI operation: PresenceController_getPresence -->
#### PresenceControllerGetPresence

Get the presence for the chat id. If it hasn't been subscribed - it also subscribes to it.

- HTTP: `GET /api/{session}/presence/{chatId}`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) PresenceControllerGetPresence(ctx context.Context, request PresenceControllerGetPresenceRequest) (*PresenceControllerGetPresenceResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ChatID` | `chatId` | `path` | `string` | yes | no | Chat ID |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*WAHAChatPresences`](#type-wahachatpresences) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: PresenceController_getPresenceAll -->
#### PresenceControllerGetPresenceAll

Get all subscribed presence information.

- HTTP: `GET /api/{session}/presence`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) PresenceControllerGetPresenceAll(ctx context.Context, request PresenceControllerGetPresenceAllRequest) (*PresenceControllerGetPresenceAllResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*[]WAHAChatPresences`](#type-wahachatpresences) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: PresenceController_setPresence -->
#### PresenceControllerSetPresence

Set session presence

- HTTP: `POST /api/{session}/presence`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) PresenceControllerSetPresence(ctx context.Context, request PresenceControllerSetPresenceRequest) (*PresenceControllerSetPresenceResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Body` | JSON document | `body` | [`WAHASessionPresence`](#type-wahasessionpresence) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: PresenceController_subscribe -->
#### PresenceControllerSubscribe

Subscribe to presence events for the chat.

- HTTP: `POST /api/{session}/presence/{chatId}/subscribe`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) PresenceControllerSubscribe(ctx context.Context, request PresenceControllerSubscribeRequest) (*PresenceControllerSubscribeResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ChatID` | `chatId` | `path` | `string` | yes | no | Chat ID |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

### 🆔 Profile

<!-- OpenAPI operation: ProfileController_deleteProfilePicture -->
#### ProfileControllerDeleteProfilePicture

Delete profile picture

- HTTP: `DELETE /api/{session}/profile/picture`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ProfileControllerDeleteProfilePicture(ctx context.Context, request ProfileControllerDeleteProfilePictureRequest) (*ProfileControllerDeleteProfilePictureResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*Result`](#type-result) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ProfileController_getMyProfile -->
#### ProfileControllerGetMyProfile

Get my profile

- HTTP: `GET /api/{session}/profile`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ProfileControllerGetMyProfile(ctx context.Context, request ProfileControllerGetMyProfileRequest) (*ProfileControllerGetMyProfileResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*MyProfile`](#type-myprofile) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ProfileController_setProfileName -->
#### ProfileControllerSetProfileName

Set my profile name

- HTTP: `PUT /api/{session}/profile/name`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ProfileControllerSetProfileName(ctx context.Context, request ProfileControllerSetProfileNameRequest) (*ProfileControllerSetProfileNameResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Body` | JSON document | `body` | [`ProfileNameRequest`](#type-profilenamerequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*Result`](#type-result) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ProfileController_setProfilePicture -->
#### ProfileControllerSetProfilePicture

Set profile picture

- HTTP: `PUT /api/{session}/profile/picture`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ProfileControllerSetProfilePicture(ctx context.Context, request ProfileControllerSetProfilePictureRequest) (*ProfileControllerSetProfilePictureResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Body` | JSON document | `body` | [`ProfilePictureRequest`](#type-profilepicturerequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*Result`](#type-result) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ProfileController_setProfileStatus -->
#### ProfileControllerSetProfileStatus

Set profile status (About)

- HTTP: `PUT /api/{session}/profile/status`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ProfileControllerSetProfileStatus(ctx context.Context, request ProfileControllerSetProfileStatusRequest) (*ProfileControllerSetProfileStatusResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Body` | JSON document | `body` | [`ProfileStatusRequest`](#type-profilestatusrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*Result`](#type-result) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

### 🏷️ Labels

<!-- OpenAPI operation: LabelsController_create -->
#### LabelsControllerCreate

Create a new label

- HTTP: `POST /api/{session}/labels`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) LabelsControllerCreate(ctx context.Context, request LabelsControllerCreateRequest) (*LabelsControllerCreateResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Body` | JSON document | `body` | [`LabelBody`](#type-labelbody) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | `application/json` | `JSON201` | [`*Label`](#type-label) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: LabelsController_delete -->
#### LabelsControllerDelete

Delete a label

- HTTP: `DELETE /api/{session}/labels/{labelId}`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) LabelsControllerDelete(ctx context.Context, request LabelsControllerDeleteRequest) (*LabelsControllerDeleteResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `LabelID` | `labelId` | `path` | `string` | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | `*map[string]any` | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: LabelsController_getAll -->
#### LabelsControllerGetAll

Get all labels

- HTTP: `GET /api/{session}/labels`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) LabelsControllerGetAll(ctx context.Context, request LabelsControllerGetAllRequest) (*LabelsControllerGetAllResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*[]Label`](#type-label) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: LabelsController_getChatLabels -->
#### LabelsControllerGetChatLabels

Get labels for the chat

- HTTP: `GET /api/{session}/labels/chats/{chatId}`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) LabelsControllerGetChatLabels(ctx context.Context, request LabelsControllerGetChatLabelsRequest) (*LabelsControllerGetChatLabelsResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ChatID` | `chatId` | `path` | `string` | yes | no | Chat ID |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*[]Label`](#type-label) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: LabelsController_getChatsByLabel -->
#### LabelsControllerGetChatsByLabel

Get chats by label

- HTTP: `GET /api/{session}/labels/{labelId}/chats`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) LabelsControllerGetChatsByLabel(ctx context.Context, request LabelsControllerGetChatsByLabelRequest) (*LabelsControllerGetChatsByLabelResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `LabelID` | `labelId` | `path` | `string` | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: LabelsController_putChatLabels -->
#### LabelsControllerPutChatLabels

Save labels for the chat

- HTTP: `PUT /api/{session}/labels/chats/{chatId}`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) LabelsControllerPutChatLabels(ctx context.Context, request LabelsControllerPutChatLabelsRequest) (*LabelsControllerPutChatLabelsResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ChatID` | `chatId` | `path` | `string` | yes | no | Chat ID |
| `Body` | JSON document | `body` | [`SetLabelsRequest`](#type-setlabelsrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: LabelsController_update -->
#### LabelsControllerUpdate

Update a label

- HTTP: `PUT /api/{session}/labels/{labelId}`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) LabelsControllerUpdate(ctx context.Context, request LabelsControllerUpdateRequest) (*LabelsControllerUpdateResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `LabelID` | `labelId` | `path` | `string` | yes | no | — |
| `Body` | JSON document | `body` | [`LabelBody`](#type-labelbody) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*Label`](#type-label) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

### 👤 Contacts

<!-- OpenAPI operation: ContactsController_block -->
#### ContactsControllerBlock

Block contact

- HTTP: `POST /api/contacts/block`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ContactsControllerBlock(ctx context.Context, request ContactsControllerBlockRequest) (*ContactsControllerBlockResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`ContactRequest`](#type-contactrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ContactsController_checkExists -->
#### ContactsControllerCheckExists

Check phone number is registered in WhatsApp.

- HTTP: `GET /api/contacts/check-exists`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ContactsControllerCheckExists(ctx context.Context, request ContactsControllerCheckExistsRequest) (*ContactsControllerCheckExistsResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Phone` | `phone` | `query` | `string` | yes | no | The phone number to check |
| `Session` | `session` | `query` | `string` | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*WANumberExistResult`](#type-wanumberexistresult) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ContactsController_get -->
#### ContactsControllerGet

The method always return result, even if the phone number is not registered in WhatsApp. For that - use /contacts/check-exists endpoint below.

- HTTP: `GET /api/contacts`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ContactsControllerGet(ctx context.Context, request ContactsControllerGetRequest) (*ContactsControllerGetResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `ContactID` | `contactId` | `query` | `string` | yes | no | — |
| `Session` | `session` | `query` | `string` | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ContactsController_getAbout -->
#### ContactsControllerGetAbout

Returns null if you do not have permission to read their status.

- HTTP: `GET /api/contacts/about`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ContactsControllerGetAbout(ctx context.Context, request ContactsControllerGetAboutRequest) (*ContactsControllerGetAboutResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `ContactID` | `contactId` | `query` | `string` | yes | no | — |
| `Session` | `session` | `query` | `string` | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ContactsController_getAll -->
#### ContactsControllerGetAll

Get all contacts

- HTTP: `GET /api/contacts/all`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ContactsControllerGetAll(ctx context.Context, request ContactsControllerGetAllRequest) (*ContactsControllerGetAllResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `query` | `string` | yes | no | — |
| `SortBy` | `sortBy` | `query` | [`*ContactsControllerGetAllRequestSortBy`](#type-contactscontrollergetallrequestsortby) | no | no | Sort by field |
| `SortOrder` | `sortOrder` | `query` | [`*ContactsControllerGetAllRequestSortOrder`](#type-contactscontrollergetallrequestsortorder) | no | no | Sort order - <b>desc</b>ending (Z => A, New first) or <b>asc</b>ending (A => Z, Old first) |
| `Limit` | `limit` | `query` | `*float64` | no | no | — |
| `Offset` | `offset` | `query` | `*float64` | no | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ContactsController_getProfilePicture -->
#### ContactsControllerGetProfilePicture

If privacy settings do not allow to get the picture, the method will return null.

- HTTP: `GET /api/contacts/profile-picture`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ContactsControllerGetProfilePicture(ctx context.Context, request ContactsControllerGetProfilePictureRequest) (*ContactsControllerGetProfilePictureResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `ContactID` | `contactId` | `query` | `string` | yes | no | — |
| `Refresh` | `refresh` | `query` | `*bool` | no | no | Refresh the picture from the server (24h cache by default). Do not refresh if not needed, you can get rate limit error |
| `Session` | `session` | `query` | `string` | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ContactsController_unblock -->
#### ContactsControllerUnblock

Unblock contact

- HTTP: `POST /api/contacts/unblock`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ContactsControllerUnblock(ctx context.Context, request ContactsControllerUnblockRequest) (*ContactsControllerUnblockResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`ContactRequest`](#type-contactrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ContactsSessionController_get -->
#### ContactsSessionControllerGet

The method always return result, even if the phone number is not registered in WhatsApp. For that - use /contacts/check-exists endpoint below.

- HTTP: `GET /api/{session}/contacts/{id}`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ContactsSessionControllerGet(ctx context.Context, request ContactsSessionControllerGetRequest) (*ContactsSessionControllerGetResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ID` | `id` | `path` | `string` | yes | no | Contact ID |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ContactsSessionController_put -->
#### ContactsSessionControllerPut

Create or update contact on the phone address book. May not work if you have installed many WhatsApp apps on the same phone

- HTTP: `PUT /api/{session}/contacts/{chatId}`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ContactsSessionControllerPut(ctx context.Context, request ContactsSessionControllerPutRequest) (*ContactsSessionControllerPutResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ChatID` | `chatId` | `path` | `string` | yes | no | Chat ID |
| `Body` | JSON document | `body` | [`ContactUpdateBody`](#type-contactupdatebody) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*Result`](#type-result) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: LidsController_findLIDByPhoneNumber -->
#### LIDsControllerFindLIDByPhoneNumber

Get lid by phone number (chat id)

- HTTP: `GET /api/{session}/lids/pn/{phoneNumber}`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) LIDsControllerFindLIDByPhoneNumber(ctx context.Context, request LIDsControllerFindLIDByPhoneNumberRequest) (*LIDsControllerFindLIDByPhoneNumberResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `PhoneNumber` | `phoneNumber` | `path` | `string` | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*LIDToPhoneNumber`](#type-lidtophonenumber) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: LidsController_findPNByLid -->
#### LIDsControllerFindPNByLID

Get phone number by lid

- HTTP: `GET /api/{session}/lids/{lid}`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) LIDsControllerFindPNByLID(ctx context.Context, request LIDsControllerFindPNByLIDRequest) (*LIDsControllerFindPNByLIDResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `LID` | `lid` | `path` | `string` | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*LIDToPhoneNumber`](#type-lidtophonenumber) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: LidsController_getAll -->
#### LIDsControllerGetAll

Get all known lids to phone number mapping

- HTTP: `GET /api/{session}/lids`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) LIDsControllerGetAll(ctx context.Context, request LIDsControllerGetAllRequest) (*LIDsControllerGetAllResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Limit` | `limit` | `query` | `*float64` | no | no | — |
| `Offset` | `offset` | `query` | `*float64` | no | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*[]LIDToPhoneNumber`](#type-lidtophonenumber) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: LidsController_getLidsCount -->
#### LIDsControllerGetLIDsCount

Get the number of known lids

- HTTP: `GET /api/{session}/lids/count`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) LIDsControllerGetLIDsCount(ctx context.Context, request LIDsControllerGetLIDsCountRequest) (*LIDsControllerGetLIDsCountResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*CountResponse`](#type-countresponse) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

### 👥 Groups

<!-- OpenAPI operation: GroupsController_addParticipants -->
#### GroupsControllerAddParticipants

Add participants

- HTTP: `POST /api/{session}/groups/{id}/participants/add`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) GroupsControllerAddParticipants(ctx context.Context, request GroupsControllerAddParticipantsRequest) (*GroupsControllerAddParticipantsResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ID` | `id` | `path` | `string` | yes | no | Group ID |
| `Body` | JSON document | `body` | [`ParticipantsRequest`](#type-participantsrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: GroupsController_createGroup -->
#### GroupsControllerCreateGroup

Create a new group.

- HTTP: `POST /api/{session}/groups`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) GroupsControllerCreateGroup(ctx context.Context, request GroupsControllerCreateGroupRequest) (*GroupsControllerCreateGroupResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Body` | JSON document | `body` | [`CreateGroupRequest`](#type-creategrouprequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: GroupsController_deleteGroup -->
#### GroupsControllerDeleteGroup

Delete the group.

- HTTP: `DELETE /api/{session}/groups/{id}`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) GroupsControllerDeleteGroup(ctx context.Context, request GroupsControllerDeleteGroupRequest) (*GroupsControllerDeleteGroupResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ID` | `id` | `path` | `string` | yes | no | Group ID |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: GroupsController_deletePicture -->
#### GroupsControllerDeletePicture

Delete group picture

- HTTP: `DELETE /api/{session}/groups/{id}/picture`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) GroupsControllerDeletePicture(ctx context.Context, request GroupsControllerDeletePictureRequest) (*GroupsControllerDeletePictureResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `ID` | `id` | `path` | `string` | yes | no | Group ID |
| `Session` | `session` | `path` | `string` | yes | no | Session name |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*Result`](#type-result) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: GroupsController_demoteToAdmin -->
#### GroupsControllerDemoteToAdmin

Demotes participants to regular users.

- HTTP: `POST /api/{session}/groups/{id}/admin/demote`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) GroupsControllerDemoteToAdmin(ctx context.Context, request GroupsControllerDemoteToAdminRequest) (*GroupsControllerDemoteToAdminResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ID` | `id` | `path` | `string` | yes | no | Group ID |
| `Body` | JSON document | `body` | [`ParticipantsRequest`](#type-participantsrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: GroupsController_getChatPicture -->
#### GroupsControllerGetChatPicture

Get group picture

- HTTP: `GET /api/{session}/groups/{id}/picture`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) GroupsControllerGetChatPicture(ctx context.Context, request GroupsControllerGetChatPictureRequest) (*GroupsControllerGetChatPictureResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ID` | `id` | `path` | `string` | yes | no | Group ID |
| `Refresh` | `refresh` | `query` | `*bool` | no | no | Refresh the picture from the server (24h cache by default). Do not refresh if not needed, you can get rate limit error |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*ChatPictureResponse`](#type-chatpictureresponse) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: GroupsController_getGroup -->
#### GroupsControllerGetGroup

Get the group.

- HTTP: `GET /api/{session}/groups/{id}`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) GroupsControllerGetGroup(ctx context.Context, request GroupsControllerGetGroupRequest) (*GroupsControllerGetGroupResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ID` | `id` | `path` | `string` | yes | no | Group ID |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: GroupsController_getGroupParticipants -->
#### GroupsControllerGetGroupParticipants

Get group participants.

- HTTP: `GET /api/{session}/groups/{id}/participants/v2`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) GroupsControllerGetGroupParticipants(ctx context.Context, request GroupsControllerGetGroupParticipantsRequest) (*GroupsControllerGetGroupParticipantsResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ID` | `id` | `path` | `string` | yes | no | Group ID |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*[]GroupParticipant`](#type-groupparticipant) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: GroupsController_getGroups -->
#### GroupsControllerGetGroups

Get all groups.

- HTTP: `GET /api/{session}/groups`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) GroupsControllerGetGroups(ctx context.Context, request GroupsControllerGetGroupsRequest) (*GroupsControllerGetGroupsResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `SortBy` | `sortBy` | `query` | [`*GroupsControllerGetGroupsRequestSortBy`](#type-groupscontrollergetgroupsrequestsortby) | no | no | Sort by field |
| `SortOrder` | `sortOrder` | `query` | [`*GroupsControllerGetGroupsRequestSortOrder`](#type-groupscontrollergetgroupsrequestsortorder) | no | no | Sort order - <b>desc</b>ending (Z => A, New first) or <b>asc</b>ending (A => Z, Old first) |
| `Limit` | `limit` | `query` | `*float64` | no | no | — |
| `Offset` | `offset` | `query` | `*float64` | no | no | — |
| `Exclude` | `exclude` | `query` | [`*[]GroupsControllerGetGroupsRequestExcludeItem`](#type-groupscontrollergetgroupsrequestexcludeitem) | no | no | Exclude fields |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | `*map[string]any` | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: GroupsController_getGroupsCount -->
#### GroupsControllerGetGroupsCount

Get the number of groups.

- HTTP: `GET /api/{session}/groups/count`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) GroupsControllerGetGroupsCount(ctx context.Context, request GroupsControllerGetGroupsCountRequest) (*GroupsControllerGetGroupsCountResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*CountResponse`](#type-countresponse) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: GroupsController_getInfoAdminOnly -->
#### GroupsControllerGetInfoAdminOnly

You can allow only admins to edit group info (title, description, photo).

- HTTP: `GET /api/{session}/groups/{id}/settings/security/info-admin-only`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) GroupsControllerGetInfoAdminOnly(ctx context.Context, request GroupsControllerGetInfoAdminOnlyRequest) (*GroupsControllerGetInfoAdminOnlyResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ID` | `id` | `path` | `string` | yes | no | Group ID |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*SettingsSecurityChangeInfo`](#type-settingssecuritychangeinfo) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: GroupsController_getInviteCode -->
#### GroupsControllerGetInviteCode

Gets the invite code for the group.

- HTTP: `GET /api/{session}/groups/{id}/invite-code`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) GroupsControllerGetInviteCode(ctx context.Context, request GroupsControllerGetInviteCodeRequest) (*GroupsControllerGetInviteCodeResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ID` | `id` | `path` | `string` | yes | no | Group ID |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | `*string` | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: GroupsController_getMessagesAdminOnly -->
#### GroupsControllerGetMessagesAdminOnly

The group settings to only allow admins to send messages.

- HTTP: `GET /api/{session}/groups/{id}/settings/security/messages-admin-only`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) GroupsControllerGetMessagesAdminOnly(ctx context.Context, request GroupsControllerGetMessagesAdminOnlyRequest) (*GroupsControllerGetMessagesAdminOnlyResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ID` | `id` | `path` | `string` | yes | no | Group ID |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*SettingsSecurityChangeInfo`](#type-settingssecuritychangeinfo) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: GroupsController_getParticipants -->
#### GroupsControllerGetParticipants

Get participants

- HTTP: `GET /api/{session}/groups/{id}/participants`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) GroupsControllerGetParticipants(ctx context.Context, request GroupsControllerGetParticipantsRequest) (*GroupsControllerGetParticipantsResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ID` | `id` | `path` | `string` | yes | no | Group ID |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: GroupsController_joinGroup -->
#### GroupsControllerJoinGroup

Join group via code

- HTTP: `POST /api/{session}/groups/join`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) GroupsControllerJoinGroup(ctx context.Context, request GroupsControllerJoinGroupRequest) (*GroupsControllerJoinGroupResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Body` | JSON document | `body` | [`JoinGroupRequest`](#type-joingrouprequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*JoinGroupResponse`](#type-joingroupresponse) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: GroupsController_joinInfoGroup -->
#### GroupsControllerJoinInfoGroup

Get info about the group before joining.

- HTTP: `GET /api/{session}/groups/join-info`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) GroupsControllerJoinInfoGroup(ctx context.Context, request GroupsControllerJoinInfoGroupRequest) (*GroupsControllerJoinInfoGroupResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Code` | `code` | `query` | `string` | yes | no | Group code (123) or url (https://chat.whatsapp.com/123) |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | `*map[string]any` | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: GroupsController_leaveGroup -->
#### GroupsControllerLeaveGroup

Leave the group.

- HTTP: `POST /api/{session}/groups/{id}/leave`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) GroupsControllerLeaveGroup(ctx context.Context, request GroupsControllerLeaveGroupRequest) (*GroupsControllerLeaveGroupResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ID` | `id` | `path` | `string` | yes | no | Group ID |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: GroupsController_promoteToAdmin -->
#### GroupsControllerPromoteToAdmin

Promote participants to admin users.

- HTTP: `POST /api/{session}/groups/{id}/admin/promote`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) GroupsControllerPromoteToAdmin(ctx context.Context, request GroupsControllerPromoteToAdminRequest) (*GroupsControllerPromoteToAdminResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ID` | `id` | `path` | `string` | yes | no | Group ID |
| `Body` | JSON document | `body` | [`ParticipantsRequest`](#type-participantsrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: GroupsController_refreshGroups -->
#### GroupsControllerRefreshGroups

Refresh groups from the server.

- HTTP: `POST /api/{session}/groups/refresh`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) GroupsControllerRefreshGroups(ctx context.Context, request GroupsControllerRefreshGroupsRequest) (*GroupsControllerRefreshGroupsResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: GroupsController_removeParticipants -->
#### GroupsControllerRemoveParticipants

Remove participants

- HTTP: `POST /api/{session}/groups/{id}/participants/remove`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) GroupsControllerRemoveParticipants(ctx context.Context, request GroupsControllerRemoveParticipantsRequest) (*GroupsControllerRemoveParticipantsResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ID` | `id` | `path` | `string` | yes | no | Group ID |
| `Body` | JSON document | `body` | [`ParticipantsRequest`](#type-participantsrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: GroupsController_revokeInviteCode -->
#### GroupsControllerRevokeInviteCode

Invalidates the current group invite code and generates a new one.

- HTTP: `POST /api/{session}/groups/{id}/invite-code/revoke`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) GroupsControllerRevokeInviteCode(ctx context.Context, request GroupsControllerRevokeInviteCodeRequest) (*GroupsControllerRevokeInviteCodeResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ID` | `id` | `path` | `string` | yes | no | Group ID |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | `*string` | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: GroupsController_setDescription -->
#### GroupsControllerSetDescription

Returns "true" if the subject was properly updated. This can return "false" if the user does not have the necessary permissions.

- HTTP: `PUT /api/{session}/groups/{id}/description`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) GroupsControllerSetDescription(ctx context.Context, request GroupsControllerSetDescriptionRequest) (*GroupsControllerSetDescriptionResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ID` | `id` | `path` | `string` | yes | no | Group ID |
| `Body` | JSON document | `body` | [`DescriptionRequest`](#type-descriptionrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: GroupsController_setInfoAdminOnly -->
#### GroupsControllerSetInfoAdminOnly

You can allow only admins to edit group info (title, description, photo).

- HTTP: `PUT /api/{session}/groups/{id}/settings/security/info-admin-only`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) GroupsControllerSetInfoAdminOnly(ctx context.Context, request GroupsControllerSetInfoAdminOnlyRequest) (*GroupsControllerSetInfoAdminOnlyResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ID` | `id` | `path` | `string` | yes | no | Group ID |
| `Body` | JSON document | `body` | [`SettingsSecurityChangeInfo`](#type-settingssecuritychangeinfo) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: GroupsController_setMessagesAdminOnly -->
#### GroupsControllerSetMessagesAdminOnly

Updates the group settings to only allow admins to send messages.

- HTTP: `PUT /api/{session}/groups/{id}/settings/security/messages-admin-only`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) GroupsControllerSetMessagesAdminOnly(ctx context.Context, request GroupsControllerSetMessagesAdminOnlyRequest) (*GroupsControllerSetMessagesAdminOnlyResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ID` | `id` | `path` | `string` | yes | no | Group ID |
| `Body` | JSON document | `body` | [`SettingsSecurityChangeInfo`](#type-settingssecuritychangeinfo) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: GroupsController_setPicture -->
#### GroupsControllerSetPicture

Set group picture

- HTTP: `PUT /api/{session}/groups/{id}/picture`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) GroupsControllerSetPicture(ctx context.Context, request GroupsControllerSetPictureRequest) (*GroupsControllerSetPictureResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `ID` | `id` | `path` | `string` | yes | no | Group ID |
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Body` | JSON document | `body` | [`ProfilePictureRequest`](#type-profilepicturerequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*Result`](#type-result) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: GroupsController_setSubject -->
#### GroupsControllerSetSubject

Returns "true" if the subject was properly updated. This can return "false" if the user does not have the necessary permissions.

- HTTP: `PUT /api/{session}/groups/{id}/subject`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) GroupsControllerSetSubject(ctx context.Context, request GroupsControllerSetSubjectRequest) (*GroupsControllerSetSubjectResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ID` | `id` | `path` | `string` | yes | no | Group ID |
| `Body` | JSON document | `body` | [`SubjectRequest`](#type-subjectrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

### 💬 Chats

<!-- OpenAPI operation: ChatsController_archiveChat -->
#### ChatsControllerArchiveChat

Archive the chat

- HTTP: `POST /api/{session}/chats/{chatId}/archive`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChatsControllerArchiveChat(ctx context.Context, request ChatsControllerArchiveChatRequest) (*ChatsControllerArchiveChatResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ChatID` | `chatId` | `path` | `string` | yes | no | Chat ID |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | `application/json` | `JSON201` | `*map[string]any` | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChatsController_clearMessages -->
#### ChatsControllerClearMessages

Clears all messages from the chat

- HTTP: `DELETE /api/{session}/chats/{chatId}/messages`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChatsControllerClearMessages(ctx context.Context, request ChatsControllerClearMessagesRequest) (*ChatsControllerClearMessagesResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ChatID` | `chatId` | `path` | `string` | yes | no | Chat ID |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChatsController_deleteChat -->
#### ChatsControllerDeleteChat

Deletes the chat

- HTTP: `DELETE /api/{session}/chats/{chatId}`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChatsControllerDeleteChat(ctx context.Context, request ChatsControllerDeleteChatRequest) (*ChatsControllerDeleteChatResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ChatID` | `chatId` | `path` | `string` | yes | no | Chat ID |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChatsController_deleteMessage -->
#### ChatsControllerDeleteMessage

Deletes a message from the chat

- HTTP: `DELETE /api/{session}/chats/{chatId}/messages/{messageId}`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChatsControllerDeleteMessage(ctx context.Context, request ChatsControllerDeleteMessageRequest) (*ChatsControllerDeleteMessageResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ChatID` | `chatId` | `path` | `string` | yes | no | Chat ID |
| `MessageID` | `messageId` | `path` | `string` | yes | no | Message ID in format <code>{fromMe}_{chat}_{message_id}[_{participant}]</code> |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChatsController_editMessage -->
#### ChatsControllerEditMessage

Edits a message in the chat

- HTTP: `PUT /api/{session}/chats/{chatId}/messages/{messageId}`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChatsControllerEditMessage(ctx context.Context, request ChatsControllerEditMessageRequest) (*ChatsControllerEditMessageResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ChatID` | `chatId` | `path` | `string` | yes | no | Chat ID |
| `MessageID` | `messageId` | `path` | `string` | yes | no | Message ID in format <code>{fromMe}_{chat}_{message_id}[_{participant}]</code> |
| `Body` | JSON document | `body` | [`EditMessageRequest`](#type-editmessagerequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChatsController_getChatMessage -->
#### ChatsControllerGetChatMessage

Gets message by id

- HTTP: `GET /api/{session}/chats/{chatId}/messages/{messageId}`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChatsControllerGetChatMessage(ctx context.Context, request ChatsControllerGetChatMessageRequest) (*ChatsControllerGetChatMessageResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `DownloadMedia` | `downloadMedia` | `query` | `*bool` | no | no | Download media for messages |
| `Merge` | `merge` | `query` | `*bool` | no | no | Merge LID (@lid) and phone-number (@c.us) chats referencing the same contact |
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ChatID` | `chatId` | `path` | `string` | yes | no | Chat ID |
| `MessageID` | `messageId` | `path` | `string` | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*WAMessage`](#type-wamessage) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChatsController_getChatMessages -->
#### ChatsControllerGetChatMessages

Gets messages in the chat

- HTTP: `GET /api/{session}/chats/{chatId}/messages`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChatsControllerGetChatMessages(ctx context.Context, request ChatsControllerGetChatMessagesRequest) (*ChatsControllerGetChatMessagesResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `SortBy` | `sortBy` | `query` | [`*ChatsControllerGetChatMessagesRequestSortBy`](#type-chatscontrollergetchatmessagesrequestsortby) | no | no | Sort by field |
| `SortOrder` | `sortOrder` | `query` | [`*ChatsControllerGetChatMessagesRequestSortOrder`](#type-chatscontrollergetchatmessagesrequestsortorder) | no | no | Sort order - <b>desc</b>ending (Z => A, New first) or <b>asc</b>ending (A => Z, Old first) |
| `DownloadMedia` | `downloadMedia` | `query` | `*bool` | no | no | Download media for messages |
| `Merge` | `merge` | `query` | `*bool` | no | no | Merge LID (@lid) and phone-number (@c.us) chats referencing the same contact |
| `Limit` | `limit` | `query` | `float64` | yes | no | — |
| `Offset` | `offset` | `query` | `*float64` | no | no | — |
| `FilterTimestampLte` | `filter.timestamp.lte` | `query` | `*float64` | no | no | Filter messages before this timestamp (inclusive) |
| `FilterTimestampGte` | `filter.timestamp.gte` | `query` | `*float64` | no | no | Filter messages after this timestamp (inclusive) |
| `FilterFromMe` | `filter.fromMe` | `query` | `*bool` | no | no | From me filter (by default shows all messages) |
| `FilterAck` | `filter.ack` | `query` | [`*ChatsControllerGetChatMessagesRequestFilterAck`](#type-chatscontrollergetchatmessagesrequestfilterack) | no | no | Filter messages by acknowledgment status |
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ChatID` | `chatId` | `path` | `string` | yes | no | Chat ID |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*[]WAMessage`](#type-wamessage) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChatsController_getChatPicture -->
#### ChatsControllerGetChatPicture

Gets chat picture

- HTTP: `GET /api/{session}/chats/{chatId}/picture`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChatsControllerGetChatPicture(ctx context.Context, request ChatsControllerGetChatPictureRequest) (*ChatsControllerGetChatPictureResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ChatID` | `chatId` | `path` | `string` | yes | no | — |
| `Refresh` | `refresh` | `query` | `*bool` | no | no | Refresh the picture from the server (24h cache by default). Do not refresh if not needed, you can get rate limit error |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*ChatPictureResponse`](#type-chatpictureresponse) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChatsController_getChats -->
#### ChatsControllerGetChats

Get chats

- HTTP: `GET /api/{session}/chats`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChatsControllerGetChats(ctx context.Context, request ChatsControllerGetChatsRequest) (*ChatsControllerGetChatsResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `SortBy` | `sortBy` | `query` | [`*ChatsControllerGetChatsRequestSortBy`](#type-chatscontrollergetchatsrequestsortby) | no | no | Sort by field |
| `SortOrder` | `sortOrder` | `query` | [`*ChatsControllerGetChatsRequestSortOrder`](#type-chatscontrollergetchatsrequestsortorder) | no | no | Sort order - <b>desc</b>ending (Z => A, New first) or <b>asc</b>ending (A => Z, Old first) |
| `Merge` | `merge` | `query` | `*bool` | no | no | Merge LID (@lid) and phone-number (@c.us) chats referencing the same contact |
| `Limit` | `limit` | `query` | `*float64` | no | no | — |
| `Offset` | `offset` | `query` | `*float64` | no | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChatsController_getChatsOverview -->
#### ChatsControllerGetChatsOverview

Get chats overview. Includes all necessary things to build UI "your chats overview" page - chat id, name, picture, last message. Sorting by last message timestamp

- HTTP: `GET /api/{session}/chats/overview`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChatsControllerGetChatsOverview(ctx context.Context, request ChatsControllerGetChatsOverviewRequest) (*ChatsControllerGetChatsOverviewResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Merge` | `merge` | `query` | `*bool` | no | no | Merge LID (@lid) and phone-number (@c.us) chats referencing the same contact |
| `Limit` | `limit` | `query` | `*float64` | no | no | — |
| `Offset` | `offset` | `query` | `*float64` | no | no | — |
| `IDs` | `ids` | `query` | `*[]string` | no | no | Filter by chat ids |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*[]ChatSummary`](#type-chatsummary) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChatsController_pinMessage -->
#### ChatsControllerPinMessage

Pins a message in the chat

- HTTP: `POST /api/{session}/chats/{chatId}/messages/{messageId}/pin`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChatsControllerPinMessage(ctx context.Context, request ChatsControllerPinMessageRequest) (*ChatsControllerPinMessageResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ChatID` | `chatId` | `path` | `string` | yes | no | Chat ID |
| `MessageID` | `messageId` | `path` | `string` | yes | no | — |
| `Body` | JSON document | `body` | [`PinMessageRequest`](#type-pinmessagerequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChatsController_postChatsOverview -->
#### ChatsControllerPostChatsOverview

Get chats overview. Use POST if you have too many "ids" params - GET can limit it

- HTTP: `POST /api/{session}/chats/overview`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChatsControllerPostChatsOverview(ctx context.Context, request ChatsControllerPostChatsOverviewRequest) (*ChatsControllerPostChatsOverviewResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Body` | JSON document | `body` | [`OverviewBodyRequest`](#type-overviewbodyrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | `application/json` | `JSON201` | [`*[]ChatSummary`](#type-chatsummary) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChatsController_readChatMessages -->
#### ChatsControllerReadChatMessages

Read unread messages in the chat

- HTTP: `POST /api/{session}/chats/{chatId}/messages/read`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChatsControllerReadChatMessages(ctx context.Context, request ChatsControllerReadChatMessagesRequest) (*ChatsControllerReadChatMessagesResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Messages` | `messages` | `query` | `*float64` | no | no | How much messages to read (latest first) |
| `Days` | `days` | `query` | `*float64` | no | no | How much days to read (latest first) |
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ChatID` | `chatId` | `path` | `string` | yes | no | Chat ID |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | `application/json` | `JSON201` | [`*ReadChatMessagesResponse`](#type-readchatmessagesresponse) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChatsController_unarchiveChat -->
#### ChatsControllerUnarchiveChat

Unarchive the chat

- HTTP: `POST /api/{session}/chats/{chatId}/unarchive`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChatsControllerUnarchiveChat(ctx context.Context, request ChatsControllerUnarchiveChatRequest) (*ChatsControllerUnarchiveChatResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ChatID` | `chatId` | `path` | `string` | yes | no | Chat ID |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | `application/json` | `JSON201` | `*map[string]any` | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChatsController_unpinMessage -->
#### ChatsControllerUnpinMessage

Unpins a message in the chat

- HTTP: `POST /api/{session}/chats/{chatId}/messages/{messageId}/unpin`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChatsControllerUnpinMessage(ctx context.Context, request ChatsControllerUnpinMessageRequest) (*ChatsControllerUnpinMessageResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ChatID` | `chatId` | `path` | `string` | yes | no | Chat ID |
| `MessageID` | `messageId` | `path` | `string` | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChatsController_unreadChat -->
#### ChatsControllerUnreadChat

Unread the chat

- HTTP: `POST /api/{session}/chats/{chatId}/unread`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChatsControllerUnreadChat(ctx context.Context, request ChatsControllerUnreadChatRequest) (*ChatsControllerUnreadChatResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ChatID` | `chatId` | `path` | `string` | yes | no | Chat ID |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | `application/json` | `JSON201` | `*map[string]any` | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

### 📅 Events

<!-- OpenAPI operation: EventsController_sendEvent -->
#### EventsControllerSendEvent

Send an event message

- HTTP: `POST /api/{session}/events`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) EventsControllerSendEvent(ctx context.Context, request EventsControllerSendEventRequest) (*EventsControllerSendEventResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Body` | JSON document | `body` | [`EventMessageRequest`](#type-eventmessagerequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | `application/json` | `JSON201` | [`*WAMessage`](#type-wamessage) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

### 📞 Calls

<!-- OpenAPI operation: CallsController_rejectCall -->
#### CallsControllerRejectCall

Reject incoming call

- HTTP: `POST /api/{session}/calls/reject`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) CallsControllerRejectCall(ctx context.Context, request CallsControllerRejectCallRequest) (*CallsControllerRejectCallResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Body` | JSON document | `body` | [`RejectCallRequest`](#type-rejectcallrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

### 📢 Channels

<!-- OpenAPI operation: ChannelsController_create -->
#### ChannelsControllerCreate

Create a new channel.

- HTTP: `POST /api/{session}/channels`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChannelsControllerCreate(ctx context.Context, request ChannelsControllerCreateRequest) (*ChannelsControllerCreateResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Body` | JSON document | `body` | [`CreateChannelRequest`](#type-createchannelrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | `application/json` | `JSON201` | [`*Channel`](#type-channel) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChannelsController_delete -->
#### ChannelsControllerDelete

Delete the channel.

- HTTP: `DELETE /api/{session}/channels/{id}`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChannelsControllerDelete(ctx context.Context, request ChannelsControllerDeleteRequest) (*ChannelsControllerDeleteResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ID` | `id` | `path` | `string` | yes | no | WhatsApp Channel ID |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChannelsController_follow -->
#### ChannelsControllerFollow

Follow the channel.

- HTTP: `POST /api/{session}/channels/{id}/follow`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChannelsControllerFollow(ctx context.Context, request ChannelsControllerFollowRequest) (*ChannelsControllerFollowResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ID` | `id` | `path` | `string` | yes | no | WhatsApp Channel ID |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChannelsController_get -->
#### ChannelsControllerGet

You can use either id (123@newsletter) OR invite code (https://www.whatsapp.com/channel/123)

- HTTP: `GET /api/{session}/channels/{id}`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChannelsControllerGet(ctx context.Context, request ChannelsControllerGetRequest) (*ChannelsControllerGetResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ID` | `id` | `path` | `string` | yes | no | WhatsApp Channel ID or invite code from invite link https://www.whatsapp.com/channel/11111 |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*Channel`](#type-channel) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChannelsController_getSearchCategories -->
#### ChannelsControllerGetSearchCategories

Get list of categories for channel search

- HTTP: `GET /api/{session}/channels/search/categories`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChannelsControllerGetSearchCategories(ctx context.Context, request ChannelsControllerGetSearchCategoriesRequest) (*ChannelsControllerGetSearchCategoriesResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*[]ChannelCategory`](#type-channelcategory) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChannelsController_getSearchCountries -->
#### ChannelsControllerGetSearchCountries

Get list of countries for channel search

- HTTP: `GET /api/{session}/channels/search/countries`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChannelsControllerGetSearchCountries(ctx context.Context, request ChannelsControllerGetSearchCountriesRequest) (*ChannelsControllerGetSearchCountriesResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*[]ChannelCountry`](#type-channelcountry) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChannelsController_getSearchViews -->
#### ChannelsControllerGetSearchViews

Get list of views for channel search

- HTTP: `GET /api/{session}/channels/search/views`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChannelsControllerGetSearchViews(ctx context.Context, request ChannelsControllerGetSearchViewsRequest) (*ChannelsControllerGetSearchViewsResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*[]ChannelView`](#type-channelview) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChannelsController_list -->
#### ChannelsControllerList

Get list of know channels

- HTTP: `GET /api/{session}/channels`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChannelsControllerList(ctx context.Context, request ChannelsControllerListRequest) (*ChannelsControllerListResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Role` | `role` | `query` | [`*ChannelsControllerListRequestRole`](#type-channelscontrollerlistrequestrole) | no | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*[]Channel`](#type-channel) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChannelsController_mute -->
#### ChannelsControllerMute

Mute the channel.

- HTTP: `POST /api/{session}/channels/{id}/mute`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChannelsControllerMute(ctx context.Context, request ChannelsControllerMuteRequest) (*ChannelsControllerMuteResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ID` | `id` | `path` | `string` | yes | no | WhatsApp Channel ID |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChannelsController_previewChannelMessages -->
#### ChannelsControllerPreviewChannelMessages

You can use either invite code (https://www.whatsapp.com/channel/123) or (123)ORChannel ID (123@newsletter).

- HTTP: `GET /api/{session}/channels/{id}/messages/preview`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChannelsControllerPreviewChannelMessages(ctx context.Context, request ChannelsControllerPreviewChannelMessagesRequest) (*ChannelsControllerPreviewChannelMessagesResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ID` | `id` | `path` | `string` | yes | no | Channel id or invite code |
| `DownloadMedia` | `downloadMedia` | `query` | `bool` | yes | no | — |
| `Limit` | `limit` | `query` | `float64` | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*[]ChannelMessage`](#type-channelmessage) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChannelsController_searchByText -->
#### ChannelsControllerSearchByText

Search for channels (by text)

- HTTP: `POST /api/{session}/channels/search/by-text`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChannelsControllerSearchByText(ctx context.Context, request ChannelsControllerSearchByTextRequest) (*ChannelsControllerSearchByTextResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Body` | JSON document | `body` | [`ChannelSearchByText`](#type-channelsearchbytext) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*ChannelListResult`](#type-channellistresult) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChannelsController_searchByView -->
#### ChannelsControllerSearchByView

Search for channels (by view)

- HTTP: `POST /api/{session}/channels/search/by-view`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChannelsControllerSearchByView(ctx context.Context, request ChannelsControllerSearchByViewRequest) (*ChannelsControllerSearchByViewResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Body` | JSON document | `body` | [`ChannelSearchByView`](#type-channelsearchbyview) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*ChannelListResult`](#type-channellistresult) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChannelsController_unfollow -->
#### ChannelsControllerUnfollow

Unfollow the channel.

- HTTP: `POST /api/{session}/channels/{id}/unfollow`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChannelsControllerUnfollow(ctx context.Context, request ChannelsControllerUnfollowRequest) (*ChannelsControllerUnfollowResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ID` | `id` | `path` | `string` | yes | no | WhatsApp Channel ID |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChannelsController_unmute -->
#### ChannelsControllerUnmute

Unmute the channel.

- HTTP: `POST /api/{session}/channels/{id}/unmute`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChannelsControllerUnmute(ctx context.Context, request ChannelsControllerUnmuteRequest) (*ChannelsControllerUnmuteResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `ID` | `id` | `path` | `string` | yes | no | WhatsApp Channel ID |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

### 📤 Chatting

<!-- OpenAPI operation: ChattingController_DEPRECATED_checkNumberStatus -->
#### ChattingControllerDEPRECATEDCheckNumberStatus

DEPRECATED. Use "POST /contacts/check-exists" instead

- HTTP: `GET /api/checkNumberStatus`
- Authentication: `X-Api-Key` when configured
- Deprecated: yes
- Go: `func (c *Client) ChattingControllerDEPRECATEDCheckNumberStatus(ctx context.Context, request ChattingControllerDEPRECATEDCheckNumberStatusRequest) (*ChattingControllerDEPRECATEDCheckNumberStatusResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Phone` | `phone` | `query` | `string` | yes | no | The phone number to check |
| `Session` | `session` | `query` | `string` | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*WANumberExistResult`](#type-wanumberexistresult) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChattingController_forwardMessage -->
#### ChattingControllerForwardMessage

Calls POST /api/forwardMessage.

- HTTP: `POST /api/forwardMessage`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChattingControllerForwardMessage(ctx context.Context, request ChattingControllerForwardMessageRequest) (*ChattingControllerForwardMessageResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`MessageForwardRequest`](#type-messageforwardrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | `application/json` | `JSON201` | [`*WAMessage`](#type-wamessage) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChattingController_getMessages -->
#### ChattingControllerGetMessages

DEPRECATED. Use "GET /api/chats/{id}/messages" instead

- HTTP: `GET /api/messages`
- Authentication: `X-Api-Key` when configured
- Deprecated: yes
- Go: `func (c *Client) ChattingControllerGetMessages(ctx context.Context, request ChattingControllerGetMessagesRequest) (*ChattingControllerGetMessagesResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `SortBy` | `sortBy` | `query` | [`*ChattingControllerGetMessagesRequestSortBy`](#type-chattingcontrollergetmessagesrequestsortby) | no | no | Sort by field |
| `SortOrder` | `sortOrder` | `query` | [`*ChattingControllerGetMessagesRequestSortOrder`](#type-chattingcontrollergetmessagesrequestsortorder) | no | no | Sort order - <b>desc</b>ending (Z => A, New first) or <b>asc</b>ending (A => Z, Old first) |
| `DownloadMedia` | `downloadMedia` | `query` | `*bool` | no | no | Download media for messages |
| `Merge` | `merge` | `query` | `*bool` | no | no | Merge LID (@lid) and phone-number (@c.us) chats referencing the same contact |
| `ChatID` | `chatId` | `query` | `string` | yes | no | — |
| `Session` | `session` | `query` | `string` | yes | no | — |
| `Limit` | `limit` | `query` | `float64` | yes | no | — |
| `Offset` | `offset` | `query` | `*float64` | no | no | — |
| `FilterTimestampLte` | `filter.timestamp.lte` | `query` | `*float64` | no | no | Filter messages before this timestamp (inclusive) |
| `FilterTimestampGte` | `filter.timestamp.gte` | `query` | `*float64` | no | no | Filter messages after this timestamp (inclusive) |
| `FilterFromMe` | `filter.fromMe` | `query` | `*bool` | no | no | From me filter (by default shows all messages) |
| `FilterAck` | `filter.ack` | `query` | [`*ChattingControllerGetMessagesRequestFilterAck`](#type-chattingcontrollergetmessagesrequestfilterack) | no | no | Filter messages by acknowledgment status |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*[]WAMessage`](#type-wamessage) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChattingController_getNewMessageId -->
#### ChattingControllerGetNewMessageID

Generate a new message ID

- HTTP: `GET /api/{session}/new-message-id`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChattingControllerGetNewMessageID(ctx context.Context, request ChattingControllerGetNewMessageIDRequest) (*ChattingControllerGetNewMessageIDResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*NewMessageIDResponse`](#type-newmessageidresponse) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChattingController_reply -->
#### ChattingControllerReply

DEPRECATED - you can set "reply_to" field when sending text, image, etc

- HTTP: `POST /api/reply`
- Authentication: `X-Api-Key` when configured
- Deprecated: yes
- Go: `func (c *Client) ChattingControllerReply(ctx context.Context, request ChattingControllerReplyRequest) (*ChattingControllerReplyResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`MessageReplyRequest`](#type-messagereplyrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | `application/json` | `JSON201` | `*map[string]any` | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChattingController_sendButtons -->
#### ChattingControllerSendButtons

Send Buttons

- HTTP: `POST /api/sendButtons`
- Authentication: `X-Api-Key` when configured
- Deprecated: yes
- Go: `func (c *Client) ChattingControllerSendButtons(ctx context.Context, request ChattingControllerSendButtonsRequest) (*ChattingControllerSendButtonsResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`SendButtonsRequest`](#type-sendbuttonsrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChattingController_sendButtonsReply -->
#### ChattingControllerSendButtonsReply

Reply on a button message

- HTTP: `POST /api/send/buttons/reply`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChattingControllerSendButtonsReply(ctx context.Context, request ChattingControllerSendButtonsReplyRequest) (*ChattingControllerSendButtonsReplyResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`MessageButtonReply`](#type-messagebuttonreply) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChattingController_sendContactVcard -->
#### ChattingControllerSendContactVcard

Calls POST /api/sendContactVcard.

- HTTP: `POST /api/sendContactVcard`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChattingControllerSendContactVcard(ctx context.Context, request ChattingControllerSendContactVcardRequest) (*ChattingControllerSendContactVcardResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`MessageContactVcardRequest`](#type-messagecontactvcardrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChattingController_sendFile -->
#### ChattingControllerSendFile

Either from an URL or base64 data - look at the request schemas for details.

- HTTP: `POST /api/sendFile`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChattingControllerSendFile(ctx context.Context, request ChattingControllerSendFileRequest) (*ChattingControllerSendFileResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`MessageFileRequest`](#type-messagefilerequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | `application/json` | `JSON201` | `*map[string]any` | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChattingController_sendImage -->
#### ChattingControllerSendImage

Either from an URL or base64 data - look at the request schemas for details.

- HTTP: `POST /api/sendImage`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChattingControllerSendImage(ctx context.Context, request ChattingControllerSendImageRequest) (*ChattingControllerSendImageResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`MessageImageRequest`](#type-messageimagerequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | `application/json` | `JSON201` | `*map[string]any` | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChattingController_sendLinkCustomPreview -->
#### ChattingControllerSendLinkCustomPreview

You can use regular /api/sendText if you wanna send auto-generated link preview.

- HTTP: `POST /api/send/link-custom-preview`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChattingControllerSendLinkCustomPreview(ctx context.Context, request ChattingControllerSendLinkCustomPreviewRequest) (*ChattingControllerSendLinkCustomPreviewResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`MessageLinkCustomPreviewRequest`](#type-messagelinkcustompreviewrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | `application/json` | `JSON201` | `*map[string]any` | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChattingController_sendLinkPreview_DEPRECATED -->
#### ChattingControllerSendLinkPreviewDEPRECATED

Calls POST /api/sendLinkPreview.

- HTTP: `POST /api/sendLinkPreview`
- Authentication: `X-Api-Key` when configured
- Deprecated: yes
- Go: `func (c *Client) ChattingControllerSendLinkPreviewDEPRECATED(ctx context.Context, request ChattingControllerSendLinkPreviewDEPRECATEDRequest) (*ChattingControllerSendLinkPreviewDEPRECATEDResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`MessageLinkPreviewRequest`](#type-messagelinkpreviewrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChattingController_sendList -->
#### ChattingControllerSendList

Send a List message with sections and rows

- HTTP: `POST /api/sendList`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChattingControllerSendList(ctx context.Context, request ChattingControllerSendListRequest) (*ChattingControllerSendListResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`SendListRequest`](#type-sendlistrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | `application/json` | `JSON201` | `*map[string]any` | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChattingController_sendLocation -->
#### ChattingControllerSendLocation

Calls POST /api/sendLocation.

- HTTP: `POST /api/sendLocation`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChattingControllerSendLocation(ctx context.Context, request ChattingControllerSendLocationRequest) (*ChattingControllerSendLocationResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`MessageLocationRequest`](#type-messagelocationrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | `application/json` | `JSON201` | `*map[string]any` | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChattingController_sendPoll -->
#### ChattingControllerSendPoll

You can use it as buttons or list replacement

- HTTP: `POST /api/sendPoll`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChattingControllerSendPoll(ctx context.Context, request ChattingControllerSendPollRequest) (*ChattingControllerSendPollResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`MessagePollRequest`](#type-messagepollrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChattingController_sendPollVote -->
#### ChattingControllerSendPollVote

Cast vote(s) on an existing poll message

- HTTP: `POST /api/sendPollVote`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChattingControllerSendPollVote(ctx context.Context, request ChattingControllerSendPollVoteRequest) (*ChattingControllerSendPollVoteResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`MessagePollVoteRequest`](#type-messagepollvoterequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChattingController_sendSeen -->
#### ChattingControllerSendSeen

Calls POST /api/sendSeen.

- HTTP: `POST /api/sendSeen`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChattingControllerSendSeen(ctx context.Context, request ChattingControllerSendSeenRequest) (*ChattingControllerSendSeenResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`SendSeenRequest`](#type-sendseenrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | `application/json` | `JSON201` | `*map[string]any` | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChattingController_sendText -->
#### ChattingControllerSendText

Send a text message

- HTTP: `POST /api/sendText`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChattingControllerSendText(ctx context.Context, request ChattingControllerSendTextRequest) (*ChattingControllerSendTextResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`MessageTextRequest`](#type-messagetextrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | `application/json` | `JSON201` | [`*WAMessage`](#type-wamessage) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChattingController_sendTextGet -->
#### ChattingControllerSendTextGet

Send a text message

- HTTP: `GET /api/sendText`
- Authentication: `X-Api-Key` when configured
- Deprecated: yes
- Go: `func (c *Client) ChattingControllerSendTextGet(ctx context.Context, request ChattingControllerSendTextGetRequest) (*ChattingControllerSendTextGetResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Phone` | `phone` | `query` | `string` | yes | no | — |
| `Text` | `text` | `query` | `string` | yes | no | — |
| `Session` | `session` | `query` | `string` | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | `*map[string]any` | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChattingController_sendVideo -->
#### ChattingControllerSendVideo

Either from an URL or base64 data - look at the request schemas for details.

- HTTP: `POST /api/sendVideo`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChattingControllerSendVideo(ctx context.Context, request ChattingControllerSendVideoRequest) (*ChattingControllerSendVideoResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`MessageVideoRequest`](#type-messagevideorequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChattingController_sendVoice -->
#### ChattingControllerSendVoice

Either from an URL or base64 data - look at the request schemas for details.

- HTTP: `POST /api/sendVoice`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChattingControllerSendVoice(ctx context.Context, request ChattingControllerSendVoiceRequest) (*ChattingControllerSendVoiceResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`MessageVoiceRequest`](#type-messagevoicerequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | `application/json` | `JSON201` | `*map[string]any` | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChattingController_setReaction -->
#### ChattingControllerSetReaction

React to a message with an emoji

- HTTP: `PUT /api/reaction`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChattingControllerSetReaction(ctx context.Context, request ChattingControllerSetReactionRequest) (*ChattingControllerSetReactionResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`MessageReactionRequest`](#type-messagereactionrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | `*map[string]any` | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChattingController_setStar -->
#### ChattingControllerSetStar

Star or unstar a message

- HTTP: `PUT /api/star`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChattingControllerSetStar(ctx context.Context, request ChattingControllerSetStarRequest) (*ChattingControllerSetStarResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`MessageStarRequest`](#type-messagestarrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChattingController_startTyping -->
#### ChattingControllerStartTyping

Calls POST /api/startTyping.

- HTTP: `POST /api/startTyping`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChattingControllerStartTyping(ctx context.Context, request ChattingControllerStartTypingRequest) (*ChattingControllerStartTypingResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`ChatRequest`](#type-chatrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ChattingController_stopTyping -->
#### ChattingControllerStopTyping

Calls POST /api/stopTyping.

- HTTP: `POST /api/stopTyping`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ChattingControllerStopTyping(ctx context.Context, request ChattingControllerStopTypingRequest) (*ChattingControllerStopTypingResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`ChatRequest`](#type-chatrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

### 📱 Pairing

<!-- OpenAPI operation: AuthController_confirmPasskey -->
#### AuthControllerConfirmPasskey

Confirm passkey pairing (only needed for the manual code case).

- HTTP: `POST /api/{session}/auth/passkey/confirm`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) AuthControllerConfirmPasskey(ctx context.Context, request AuthControllerConfirmPasskeyRequest) (*AuthControllerConfirmPasskeyResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: AuthController_getPasskeyChallenge -->
#### AuthControllerGetPasskeyChallenge

Available while the session is in PASSKEY_REQUIRED status. Pass the challenge to navigator.credentials.get({ publicKey: challenge }) on the https://web.whatsapp.com origin.

- HTTP: `GET /api/{session}/auth/passkey/challenge`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) AuthControllerGetPasskeyChallenge(ctx context.Context, request AuthControllerGetPasskeyChallengeRequest) (*AuthControllerGetPasskeyChallengeResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*PasskeyChallenge`](#type-passkeychallenge) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: AuthController_getPasskeyConfirmation -->
#### AuthControllerGetPasskeyConfirmation

Available while the session is in PASSKEY_CONFIRMATION_REQUIRED status. Most pairings skip this step - WhatsApp confirms them right after the assertion.

- HTTP: `GET /api/{session}/auth/passkey/confirmation`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) AuthControllerGetPasskeyConfirmation(ctx context.Context, request AuthControllerGetPasskeyConfirmationRequest) (*AuthControllerGetPasskeyConfirmationResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*PasskeyConfirmationResponse`](#type-passkeyconfirmationresponse) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: AuthController_getQR -->
#### AuthControllerGetQR

Get QR code for pairing WhatsApp API.

- HTTP: `GET /api/{session}/auth/qr`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) AuthControllerGetQR(ctx context.Context, request AuthControllerGetQRRequest) (*AuthControllerGetQRResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Format` | `format` | `query` | [`AuthControllerGetQRRequestFormat`](#type-authcontrollergetqrrequestformat) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*JSONUnion`](#type-jsonunion) | — |
| `200` | `image/png` | `Binary200` | `[]byte` | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: AuthController_requestCode -->
#### AuthControllerRequestCode

Request authentication code.

- HTTP: `POST /api/{session}/auth/request-code`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) AuthControllerRequestCode(ctx context.Context, request AuthControllerRequestCodeRequest) (*AuthControllerRequestCodeResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Body` | JSON document | `body` | [`RequestCodeRequest`](#type-requestcoderequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: AuthController_submitPasskey -->
#### AuthControllerSubmitPasskey

Submit a WebAuthn passkey assertion to finish pairing.

- HTTP: `POST /api/{session}/auth/passkey`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) AuthControllerSubmitPasskey(ctx context.Context, request AuthControllerSubmitPasskeyRequest) (*AuthControllerSubmitPasskeyResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Body` | JSON document | `body` | [`PasskeyAssertionRequest`](#type-passkeyassertionrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ScreenshotController_screenshot -->
#### ScreenshotControllerScreenshot

Get a screenshot of the current WhatsApp session (**WEBJS/WPP** only)

- HTTP: `GET /api/screenshot`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ScreenshotControllerScreenshot(ctx context.Context, request ScreenshotControllerScreenshotRequest) (*ScreenshotControllerScreenshotResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `query` | `string` | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*Base64File`](#type-base64file) | — |
| `200` | `image/jpeg` | `Binary200` | `[]byte` | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

### 🔍 Observability

<!-- OpenAPI operation: HealthController_check -->
#### HealthControllerCheck

Perform all health checks and return the server's health status.

- HTTP: `GET /health`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) HealthControllerCheck(ctx context.Context) (*HealthControllerCheckResponse, error)`

**Inputs**

No request value. The method only receives `context.Context`.

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*HealthControllerCheckJSON200`](#type-healthcontrollercheckjson200) | The Health Check is successful |
| `503` | `application/json` | `JSON503` | [`*HealthControllerCheckJSON503`](#type-healthcontrollercheckjson503) | The Health Check is not successful |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: PingController_ping -->
#### PingControllerPing

Check if the server is alive and responding to requests.

- HTTP: `GET /ping`
- Authentication: not required by the contract
- Go: `func (c *Client) PingControllerPing(ctx context.Context) (*PingControllerPingResponse, error)`

**Inputs**

No request value. The method only receives `context.Context`.

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*PingResponse`](#type-pingresponse) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ServerController_environment -->
#### ServerControllerEnvironment

Get the server environment

- HTTP: `GET /api/server/environment`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ServerControllerEnvironment(ctx context.Context, request ServerControllerEnvironmentRequest) (*ServerControllerEnvironmentResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `All` | `all` | `query` | `*bool` | no | no | Include all environment variables |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | `*map[string]any` | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ServerController_get -->
#### ServerControllerGet

Get the version of the server

- HTTP: `GET /api/server/version`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ServerControllerGet(ctx context.Context) (*ServerControllerGetResponse, error)`

**Inputs**

No request value. The method only receives `context.Context`.

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*WAHAEnvironment`](#type-wahaenvironment) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ServerController_status -->
#### ServerControllerStatus

Get the server status

- HTTP: `GET /api/server/status`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ServerControllerStatus(ctx context.Context) (*ServerControllerStatusResponse, error)`

**Inputs**

No request value. The method only receives `context.Context`.

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*ServerStatusResponse`](#type-serverstatusresponse) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ServerController_stop -->
#### ServerControllerStop

If you're using docker, after calling this endpoint Docker will start a new container, so you can use this endpoint to restart the server

- HTTP: `POST /api/server/stop`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ServerControllerStop(ctx context.Context, request ServerControllerStopRequest) (*ServerControllerStopResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`StopRequest`](#type-stoprequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | `application/json` | `JSON201` | [`*StopResponse`](#type-stopresponse) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ServerDebugController_browserTrace -->
#### ServerDebugControllerBrowserTrace

Uses https://pptr.dev/api/puppeteer.tracing

- HTTP: `GET /api/server/debug/browser/trace/{session}`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ServerDebugControllerBrowserTrace(ctx context.Context, request ServerDebugControllerBrowserTraceRequest) (*ServerDebugControllerBrowserTraceResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Seconds` | `seconds` | `query` | `float64` | yes | no | How many seconds to trace |
| `Categories` | `categories` | `query` | `[]string` | yes | no | Categories to trace (all by default) |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ServerDebugController_cpuProfile -->
#### ServerDebugControllerCPUProfile

Uses the Node.js inspector profiler to capture a .cpuprofile

- HTTP: `GET /api/server/debug/cpu`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ServerDebugControllerCPUProfile(ctx context.Context, request ServerDebugControllerCPUProfileRequest) (*ServerDebugControllerCPUProfileResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Seconds` | `seconds` | `query` | `*float64` | no | no | How many seconds to sample CPU |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ServerDebugController_heapsnapshot -->
#### ServerDebugControllerHeapsnapshot

Return a heapsnapshot of the server's memory

- HTTP: `GET /api/server/debug/heapsnapshot`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) ServerDebugControllerHeapsnapshot(ctx context.Context) (*ServerDebugControllerHeapsnapshotResponse, error)`

**Inputs**

No request value. The method only receives `context.Context`.

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: VersionController_get -->
#### VersionControllerGet

Use 'GET /api/server/version' instead

- HTTP: `GET /api/version`
- Authentication: `X-Api-Key` when configured
- Deprecated: yes
- Go: `func (c *Client) VersionControllerGet(ctx context.Context) (*VersionControllerGetResponse, error)`

**Inputs**

No request value. The method only receives `context.Context`.

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*WAHAEnvironment`](#type-wahaenvironment) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

### 🔑 Api Keys

<!-- OpenAPI operation: ApiKeysController_control -->
#### APIKeysControllerControl

Create or get a control-only API key for a session

- HTTP: `POST /api/keys/control`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) APIKeysControllerControl(ctx context.Context, request APIKeysControllerControlRequest) (*APIKeysControllerControlResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`ScopedAPIKeyRequest`](#type-scopedapikeyrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | `application/json` | `JSON201` | [`*APIKeyDTO`](#type-apikeydto) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ApiKeysController_create -->
#### APIKeysControllerCreate

Create a new API key

- HTTP: `POST /api/keys`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) APIKeysControllerCreate(ctx context.Context, request APIKeysControllerCreateRequest) (*APIKeysControllerCreateResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`APIKeyRequest`](#type-apikeyrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | `application/json` | `JSON201` | [`*APIKeyDTO`](#type-apikeydto) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ApiKeysController_delete -->
#### APIKeysControllerDelete

Delete an API key

- HTTP: `DELETE /api/keys/{id}`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) APIKeysControllerDelete(ctx context.Context, request APIKeysControllerDeleteRequest) (*APIKeysControllerDeleteResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `ID` | `id` | `path` | `string` | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ApiKeysController_list -->
#### APIKeysControllerList

Get all API keys

- HTTP: `GET /api/keys`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) APIKeysControllerList(ctx context.Context) (*APIKeysControllerListResponse, error)`

**Inputs**

No request value. The method only receives `context.Context`.

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*[]APIKeyDTO`](#type-apikeydto) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ApiKeysController_media -->
#### APIKeysControllerMedia

Create or get a media-download-only API key for a session

- HTTP: `POST /api/keys/media`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) APIKeysControllerMedia(ctx context.Context, request APIKeysControllerMediaRequest) (*APIKeysControllerMediaResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`ScopedAPIKeyRequest`](#type-scopedapikeyrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | `application/json` | `JSON201` | [`*APIKeyDTO`](#type-apikeydto) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: ApiKeysController_update -->
#### APIKeysControllerUpdate

Update an API key

- HTTP: `PUT /api/keys/{id}`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) APIKeysControllerUpdate(ctx context.Context, request APIKeysControllerUpdateRequest) (*APIKeysControllerUpdateResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `ID` | `id` | `path` | `string` | yes | no | — |
| `Body` | JSON document | `body` | [`APIKeyRequest`](#type-apikeyrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*APIKeyDTO`](#type-apikeydto) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

### 🖥️ Sessions

<!-- OpenAPI operation: SessionsController_DEPRACATED_start -->
#### SessionsControllerDEPRACATEDStart

Create session (if not exists) or update a config (if exists) and start it.

- HTTP: `POST /api/sessions/start`
- Authentication: `X-Api-Key` when configured
- Deprecated: yes
- Go: `func (c *Client) SessionsControllerDEPRACATEDStart(ctx context.Context, request SessionsControllerDEPRACATEDStartRequest) (*SessionsControllerDEPRACATEDStartResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`SessionStartDeprecatedRequest`](#type-sessionstartdeprecatedrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | `application/json` | `JSON201` | [`*SessionDTO`](#type-sessiondto) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: SessionsController_DEPRECATED_logout -->
#### SessionsControllerDEPRECATEDLogout

Stop, Logout and Delete session.

- HTTP: `POST /api/sessions/logout`
- Authentication: `X-Api-Key` when configured
- Deprecated: yes
- Go: `func (c *Client) SessionsControllerDEPRECATEDLogout(ctx context.Context, request SessionsControllerDEPRECATEDLogoutRequest) (*SessionsControllerDEPRECATEDLogoutResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`SessionLogoutDeprecatedRequest`](#type-sessionlogoutdeprecatedrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: SessionsController_DEPRECATED_stop -->
#### SessionsControllerDEPRECATEDStop

Stop session and Logout by default.

- HTTP: `POST /api/sessions/stop`
- Authentication: `X-Api-Key` when configured
- Deprecated: yes
- Go: `func (c *Client) SessionsControllerDEPRECATEDStop(ctx context.Context, request SessionsControllerDEPRECATEDStopRequest) (*SessionsControllerDEPRECATEDStopResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`SessionStopDeprecatedRequest`](#type-sessionstopdeprecatedrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: SessionsController_create -->
#### SessionsControllerCreate

Create session a new session (and start it at the same time if required).

- HTTP: `POST /api/sessions`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) SessionsControllerCreate(ctx context.Context, request SessionsControllerCreateRequest) (*SessionsControllerCreateResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`SessionCreateRequest`](#type-sessioncreaterequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | `application/json` | `JSON201` | [`*SessionDTO`](#type-sessiondto) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: SessionsController_delete -->
#### SessionsControllerDelete

Delete the session with the given name. Stop and logout as well. Idempotent operation.

- HTTP: `DELETE /api/sessions/{session}`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) SessionsControllerDelete(ctx context.Context, request SessionsControllerDeleteRequest) (*SessionsControllerDeleteResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: SessionsController_get -->
#### SessionsControllerGet

Get session information

- HTTP: `GET /api/sessions/{session}`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) SessionsControllerGet(ctx context.Context, request SessionsControllerGetRequest) (*SessionsControllerGetResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Expand` | `expand` | `query` | [`*[]SessionsControllerGetRequestExpandItem`](#type-sessionscontrollergetrequestexpanditem) | no | no | Expand additional session details. |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*SessionInfo`](#type-sessioninfo) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: SessionsController_getMe -->
#### SessionsControllerGetMe

Get information about the authenticated account

- HTTP: `GET /api/sessions/{session}/me`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) SessionsControllerGetMe(ctx context.Context, request SessionsControllerGetMeRequest) (*SessionsControllerGetMeResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*MeInfo`](#type-meinfo) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: SessionsController_list -->
#### SessionsControllerList

List all sessions

- HTTP: `GET /api/sessions`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) SessionsControllerList(ctx context.Context, request SessionsControllerListRequest) (*SessionsControllerListResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Expand` | `expand` | `query` | [`*[]SessionsControllerListRequestExpandItem`](#type-sessionscontrollerlistrequestexpanditem) | no | no | Expand additional session details. |
| `All` | `all` | `query` | `*bool` | no | no | Return all sessions, including those that are in the STOPPED state. |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*[]SessionInfo`](#type-sessioninfo) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: SessionsController_logout -->
#### SessionsControllerLogout

Logout the session, restart a session if it was not STOPPED

- HTTP: `POST /api/sessions/{session}/logout`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) SessionsControllerLogout(ctx context.Context, request SessionsControllerLogoutRequest) (*SessionsControllerLogoutResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | `application/json` | `JSON201` | [`*SessionDTO`](#type-sessiondto) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: SessionsController_restart -->
#### SessionsControllerRestart

Restart the session with the given name.

- HTTP: `POST /api/sessions/{session}/restart`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) SessionsControllerRestart(ctx context.Context, request SessionsControllerRestartRequest) (*SessionsControllerRestartResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | `application/json` | `JSON201` | [`*SessionDTO`](#type-sessiondto) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: SessionsController_start -->
#### SessionsControllerStart

Start the session with the given name. The session must exist. Idempotent operation.

- HTTP: `POST /api/sessions/{session}/start`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) SessionsControllerStart(ctx context.Context, request SessionsControllerStartRequest) (*SessionsControllerStartResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | `application/json` | `JSON201` | [`*SessionDTO`](#type-sessiondto) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: SessionsController_stop -->
#### SessionsControllerStop

Stop the session with the given name. Idempotent operation.

- HTTP: `POST /api/sessions/{session}/stop`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) SessionsControllerStop(ctx context.Context, request SessionsControllerStopRequest) (*SessionsControllerStopResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | `application/json` | `JSON201` | [`*SessionDTO`](#type-sessiondto) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: SessionsController_update -->
#### SessionsControllerUpdate

Update a session

- HTTP: `PUT /api/sessions/{session}`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) SessionsControllerUpdate(ctx context.Context, request SessionsControllerUpdateRequest) (*SessionsControllerUpdateResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Body` | JSON document | `body` | [`SessionUpdateRequest`](#type-sessionupdaterequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*SessionDTO`](#type-sessiondto) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

### 🖼️ Media

<!-- OpenAPI operation: MediaController_convertVideo -->
#### MediaControllerConvertVideo

Convert video to WhatsApp format (mp4)

- HTTP: `POST /api/{session}/media/convert/video`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) MediaControllerConvertVideo(ctx context.Context, request MediaControllerConvertVideoRequest) (*MediaControllerConvertVideoResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Body` | JSON document | `body` | [`VideoFileDTO`](#type-videofiledto) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*Base64File`](#type-base64file) | — |
| `200` | `video/mp4` | `Binary200` | `[]byte` | — |
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: MediaController_convertVoice -->
#### MediaControllerConvertVoice

Convert voice to WhatsApp format (opus)

- HTTP: `POST /api/{session}/media/convert/voice`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) MediaControllerConvertVoice(ctx context.Context, request MediaControllerConvertVoiceRequest) (*MediaControllerConvertVoiceResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Body` | JSON document | `body` | [`VoiceFileDTO`](#type-voicefiledto) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*Base64File`](#type-base64file) | — |
| `200` | `audio/ogg; codecs=opus` | `Binary200` | `[]byte` | — |
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

### 🟢 Status

<!-- OpenAPI operation: StatusController_deleteStatus -->
#### StatusControllerDeleteStatus

DELETE sent status

- HTTP: `POST /api/{session}/status/delete`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) StatusControllerDeleteStatus(ctx context.Context, request StatusControllerDeleteStatusRequest) (*StatusControllerDeleteStatusResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Body` | JSON document | `body` | [`DeleteStatusRequest`](#type-deletestatusrequest) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: StatusController_getNewMessageId -->
#### StatusControllerGetNewMessageID

Generate message ID you can use to batch contacts

- HTTP: `GET /api/{session}/status/new-message-id`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) StatusControllerGetNewMessageID(ctx context.Context, request StatusControllerGetNewMessageIDRequest) (*StatusControllerGetNewMessageIDResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | `application/json` | `JSON200` | [`*NewMessageIDResponse`](#type-newmessageidresponse) | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: StatusController_sendImageStatus -->
#### StatusControllerSendImageStatus

Send image status

- HTTP: `POST /api/{session}/status/image`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) StatusControllerSendImageStatus(ctx context.Context, request StatusControllerSendImageStatusRequest) (*StatusControllerSendImageStatusResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Body` | JSON document | `body` | [`ImageStatus`](#type-imagestatus) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: StatusController_sendTextStatus -->
#### StatusControllerSendTextStatus

Send text status

- HTTP: `POST /api/{session}/status/text`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) StatusControllerSendTextStatus(ctx context.Context, request StatusControllerSendTextStatusRequest) (*StatusControllerSendTextStatusResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Body` | JSON document | `body` | [`TextStatus`](#type-textstatus) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: StatusController_sendVideoStatus -->
#### StatusControllerSendVideoStatus

Send video status

- HTTP: `POST /api/{session}/status/video`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) StatusControllerSendVideoStatus(ctx context.Context, request StatusControllerSendVideoStatusRequest) (*StatusControllerSendVideoStatusResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Body` | JSON document | `body` | [`VideoStatus`](#type-videostatus) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: StatusController_sendVoiceStatus -->
#### StatusControllerSendVoiceStatus

Send voice status

- HTTP: `POST /api/{session}/status/voice`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) StatusControllerSendVoiceStatus(ctx context.Context, request StatusControllerSendVoiceStatusRequest) (*StatusControllerSendVoiceStatusResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `path` | `string` | yes | no | Session name |
| `Body` | JSON document | `body` | [`VoiceStatus`](#type-voicestatus) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

### 🧩 Apps

<!-- OpenAPI operation: AppsController_create -->
#### AppsControllerCreate

Create a new app

- HTTP: `POST /api/apps`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) AppsControllerCreate(ctx context.Context, request AppsControllerCreateRequest) (*AppsControllerCreateResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Body` | JSON document | `body` | [`App`](#type-app) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: AppsController_delete -->
#### AppsControllerDelete

Delete an app

- HTTP: `DELETE /api/apps/{id}`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) AppsControllerDelete(ctx context.Context, request AppsControllerDeleteRequest) (*AppsControllerDeleteResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `ID` | `id` | `path` | `string` | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: AppsController_get -->
#### AppsControllerGet

Get app by ID

- HTTP: `GET /api/apps/{id}`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) AppsControllerGet(ctx context.Context, request AppsControllerGetRequest) (*AppsControllerGetResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `ID` | `id` | `path` | `string` | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: AppsController_list -->
#### AppsControllerList

List all apps for a session

- HTTP: `GET /api/apps`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) AppsControllerList(ctx context.Context, request AppsControllerListRequest) (*AppsControllerListResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `query` | `string` | yes | no | Session name to list apps for |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: AppsController_update -->
#### AppsControllerUpdate

Update an existing app

- HTTP: `PUT /api/apps/{id}`
- Authentication: `X-Api-Key` when configured
- Go: `func (c *Client) AppsControllerUpdate(ctx context.Context, request AppsControllerUpdateRequest) (*AppsControllerUpdateResponse, error)`

**Inputs**

| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |
|---|---|---|---|---|---|---|
| `ID` | `id` | `path` | `string` | yes | no | — |
| `Body` | JSON document | `body` | [`App`](#type-app) | yes | no | — |

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `200` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

<!-- OpenAPI operation: McpController_post -->
#### McpControllerPost

Calls POST /mcp.

- HTTP: `POST /mcp`
- Authentication: not required by the contract
- Go: `func (c *Client) McpControllerPost(ctx context.Context) (*McpControllerPostResponse, error)`

**Inputs**

No request value. The method only receives `context.Context`.

**Outputs**

| Status | Content type | Typed field | Type | Description |
|---|---|---|---|---|
| `201` | — | — | — | — |

**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).

## Model catalog

Optional or nullable fields use pointers and `omitempty`; required fields preserve their Go zero values during JSON serialization.

<a id="type-jsonunion"></a>
### JSONUnion

`JSONUnion` is an alias for `any`. The field description lists the alternatives accepted by the OpenAPI contract.

<a id="type-appapp"></a>
### AppApp

Base type: `string`. Allowed values: `chatwoot`, `calls`, `mcp`.

<a id="type-authcontrollergetqrrequestformat"></a>
### AuthControllerGetQRRequestFormat

Base type: `string`. Allowed values: `image`, `raw`.

<a id="type-buttontype"></a>
### ButtonType

Base type: `string`. Allowed values: `reply`, `url`, `call`, `copy`.

<a id="type-channelrole"></a>
### ChannelRole

Base type: `string`. Allowed values: `OWNER`, `ADMIN`, `SUBSCRIBER`, `GUEST`.

<a id="type-channelscontrollerlistrequestrole"></a>
### ChannelsControllerListRequestRole

Base type: `string`. Allowed values: `OWNER`, `ADMIN`, `SUBSCRIBER`.

<a id="type-chatwootappconfiglinkpreview"></a>
### ChatWootAppConfigLinkPreview

Base type: `string`. Allowed values: `OFF`, `LG`, `HG`.

<a id="type-chatwootconversationsconfigsort"></a>
### ChatWootConversationsConfigSort

Base type: `string`. Allowed values: `activity_newest`, `created_newest`, `created_oldest`, `activity_oldest`.

<a id="type-chatwootconversationsconfigstatusitem"></a>
### ChatWootConversationsConfigStatusItem

Base type: `string`. Allowed values: `open`, `pending`, `snoozed`, `resolved`.

<a id="type-chatscontrollergetchatmessagesrequestfilterack"></a>
### ChatsControllerGetChatMessagesRequestFilterAck

Base type: `string`. Allowed values: `ERROR`, `PENDING`, `SERVER`, `DEVICE`, `READ`, `PLAYED`.

<a id="type-chatscontrollergetchatmessagesrequestsortby"></a>
### ChatsControllerGetChatMessagesRequestSortBy

Base type: `string`. Allowed values: `timestamp`, `messageTimestamp`.

<a id="type-chatscontrollergetchatmessagesrequestsortorder"></a>
### ChatsControllerGetChatMessagesRequestSortOrder

Base type: `string`. Allowed values: `desc`, `asc`.

<a id="type-chatscontrollergetchatsrequestsortby"></a>
### ChatsControllerGetChatsRequestSortBy

Base type: `string`. Allowed values: `conversationTimestamp`, `id`, `name`.

<a id="type-chatscontrollergetchatsrequestsortorder"></a>
### ChatsControllerGetChatsRequestSortOrder

Base type: `string`. Allowed values: `desc`, `asc`.

<a id="type-chattingcontrollergetmessagesrequestfilterack"></a>
### ChattingControllerGetMessagesRequestFilterAck

Base type: `string`. Allowed values: `ERROR`, `PENDING`, `SERVER`, `DEVICE`, `READ`, `PLAYED`.

<a id="type-chattingcontrollergetmessagesrequestsortby"></a>
### ChattingControllerGetMessagesRequestSortBy

Base type: `string`. Allowed values: `timestamp`, `messageTimestamp`.

<a id="type-chattingcontrollergetmessagesrequestsortorder"></a>
### ChattingControllerGetMessagesRequestSortOrder

Base type: `string`. Allowed values: `desc`, `asc`.

<a id="type-contactscontrollergetallrequestsortby"></a>
### ContactsControllerGetAllRequestSortBy

Base type: `string`. Allowed values: `id`, `name`.

<a id="type-contactscontrollergetallrequestsortorder"></a>
### ContactsControllerGetAllRequestSortOrder

Base type: `string`. Allowed values: `desc`, `asc`.

<a id="type-eventresponsepayloadsource"></a>
### EventResponsePayloadSource

Base type: `string`. Allowed values: `api`, `app`.

<a id="type-eventresponseresponse"></a>
### EventResponseResponse

Base type: `string`. Allowed values: `UNKNOWN`, `GOING`, `NOT_GOING`, `MAYBE`.

<a id="type-groupparticipantrole"></a>
### GroupParticipantRole

Base type: `string`. Allowed values: `left`, `participant`, `admin`, `superadmin`.

<a id="type-groupv2participantseventtype"></a>
### GroupV2ParticipantsEventType

Base type: `string`. Allowed values: `join`, `leave`, `promote`, `demote`.

<a id="type-groupscontrollergetgroupsrequestexcludeitem"></a>
### GroupsControllerGetGroupsRequestExcludeItem

Base type: `string`. Allowed values: ``, `participants`.

<a id="type-groupscontrollergetgroupsrequestsortby"></a>
### GroupsControllerGetGroupsRequestSortBy

Base type: `string`. Allowed values: `id`, `subject`.

<a id="type-groupscontrollergetgroupsrequestsortorder"></a>
### GroupsControllerGetGroupsRequestSortOrder

Base type: `string`. Allowed values: `desc`, `asc`.

<a id="type-retriesconfigurationpolicy"></a>
### RetriesConfigurationPolicy

Base type: `string`. Allowed values: `linear`, `exponential`, `constant`.

<a id="type-sessiondtostatus"></a>
### SessionDTOStatus

Base type: `string`. Allowed values: `STOPPED`, `STARTING`, `SCAN_QR_CODE`, `PASSKEY_REQUIRED`, `PASSKEY_CONFIRMATION_REQUIRED`, `WORKING`, `FAILED`.

<a id="type-sessioninfostatus"></a>
### SessionInfoStatus

Base type: `string`. Allowed values: `STOPPED`, `STARTING`, `SCAN_QR_CODE`, `PASSKEY_REQUIRED`, `PASSKEY_CONFIRMATION_REQUIRED`, `WORKING`, `FAILED`.

<a id="type-sessionstatuspointstatus"></a>
### SessionStatusPointStatus

Base type: `string`. Allowed values: `STOPPED`, `STARTING`, `SCAN_QR_CODE`, `PASSKEY_REQUIRED`, `PASSKEY_CONFIRMATION_REQUIRED`, `WORKING`, `FAILED`.

<a id="type-sessionscontrollergetrequestexpanditem"></a>
### SessionsControllerGetRequestExpandItem

Base type: `string`. Allowed values: `apps`.

<a id="type-sessionscontrollerlistrequestexpanditem"></a>
### SessionsControllerListRequestExpandItem

Base type: `string`. Allowed values: `apps`.

<a id="type-wahapresencedatalastknownpresence"></a>
### WAHAPresenceDataLastKnownPresence

Base type: `string`. Allowed values: `offline`, `online`, `typing`, `recording`, `paused`.

<a id="type-wahasessionpresencepresence"></a>
### WAHASessionPresencePresence

Base type: `string`. Allowed values: `offline`, `online`, `typing`, `recording`, `paused`.

<a id="type-wahawebhookcallacceptedengine"></a>
### WAHAWebhookCallAcceptedEngine

Base type: `string`. Allowed values: `WEBJS`, `WPP`, `NOWEB`, `GOWS`.

<a id="type-wahawebhookcallacceptedevent"></a>
### WAHAWebhookCallAcceptedEvent

Base type: `string`. Allowed values: `session.status`, `message`, `message.reaction`, `message.any`, `message.ack`, `message.ack.group`, `message.waiting`, `message.revoked`, `message.edited`, `state.change`, `group.join`, `group.leave`, `group.v2.join`, `group.v2.leave`, `group.v2.update`, `group.v2.participants`, `presence.update`, `poll.vote`, `poll.vote.failed`, `chat.archive`, `call.received`, `call.accepted`, `call.rejected`, `label.upsert`, `label.deleted`, `label.chat.added`, `label.chat.deleted`, `event.response`, `event.response.failed`, `engine.event`.

<a id="type-wahawebhookcallreceivedengine"></a>
### WAHAWebhookCallReceivedEngine

Base type: `string`. Allowed values: `WEBJS`, `WPP`, `NOWEB`, `GOWS`.

<a id="type-wahawebhookcallreceivedevent"></a>
### WAHAWebhookCallReceivedEvent

Base type: `string`. Allowed values: `session.status`, `message`, `message.reaction`, `message.any`, `message.ack`, `message.ack.group`, `message.waiting`, `message.revoked`, `message.edited`, `state.change`, `group.join`, `group.leave`, `group.v2.join`, `group.v2.leave`, `group.v2.update`, `group.v2.participants`, `presence.update`, `poll.vote`, `poll.vote.failed`, `chat.archive`, `call.received`, `call.accepted`, `call.rejected`, `label.upsert`, `label.deleted`, `label.chat.added`, `label.chat.deleted`, `event.response`, `event.response.failed`, `engine.event`.

<a id="type-wahawebhookcallrejectedengine"></a>
### WAHAWebhookCallRejectedEngine

Base type: `string`. Allowed values: `WEBJS`, `WPP`, `NOWEB`, `GOWS`.

<a id="type-wahawebhookcallrejectedevent"></a>
### WAHAWebhookCallRejectedEvent

Base type: `string`. Allowed values: `session.status`, `message`, `message.reaction`, `message.any`, `message.ack`, `message.ack.group`, `message.waiting`, `message.revoked`, `message.edited`, `state.change`, `group.join`, `group.leave`, `group.v2.join`, `group.v2.leave`, `group.v2.update`, `group.v2.participants`, `presence.update`, `poll.vote`, `poll.vote.failed`, `chat.archive`, `call.received`, `call.accepted`, `call.rejected`, `label.upsert`, `label.deleted`, `label.chat.added`, `label.chat.deleted`, `event.response`, `event.response.failed`, `engine.event`.

<a id="type-wahawebhookchatarchiveengine"></a>
### WAHAWebhookChatArchiveEngine

Base type: `string`. Allowed values: `WEBJS`, `WPP`, `NOWEB`, `GOWS`.

<a id="type-wahawebhookchatarchiveevent"></a>
### WAHAWebhookChatArchiveEvent

Base type: `string`. Allowed values: `session.status`, `message`, `message.reaction`, `message.any`, `message.ack`, `message.ack.group`, `message.waiting`, `message.revoked`, `message.edited`, `state.change`, `group.join`, `group.leave`, `group.v2.join`, `group.v2.leave`, `group.v2.update`, `group.v2.participants`, `presence.update`, `poll.vote`, `poll.vote.failed`, `chat.archive`, `call.received`, `call.accepted`, `call.rejected`, `label.upsert`, `label.deleted`, `label.chat.added`, `label.chat.deleted`, `event.response`, `event.response.failed`, `engine.event`.

<a id="type-wahawebhookengineeventengine"></a>
### WAHAWebhookEngineEventEngine

Base type: `string`. Allowed values: `WEBJS`, `WPP`, `NOWEB`, `GOWS`.

<a id="type-wahawebhookengineeventevent"></a>
### WAHAWebhookEngineEventEvent

Base type: `string`. Allowed values: `session.status`, `message`, `message.reaction`, `message.any`, `message.ack`, `message.ack.group`, `message.waiting`, `message.revoked`, `message.edited`, `state.change`, `group.join`, `group.leave`, `group.v2.join`, `group.v2.leave`, `group.v2.update`, `group.v2.participants`, `presence.update`, `poll.vote`, `poll.vote.failed`, `chat.archive`, `call.received`, `call.accepted`, `call.rejected`, `label.upsert`, `label.deleted`, `label.chat.added`, `label.chat.deleted`, `event.response`, `event.response.failed`, `engine.event`.

<a id="type-wahawebhookeventresponseengine"></a>
### WAHAWebhookEventResponseEngine

Base type: `string`. Allowed values: `WEBJS`, `WPP`, `NOWEB`, `GOWS`.

<a id="type-wahawebhookeventresponseevent"></a>
### WAHAWebhookEventResponseEvent

Base type: `string`. Allowed values: `session.status`, `message`, `message.reaction`, `message.any`, `message.ack`, `message.ack.group`, `message.waiting`, `message.revoked`, `message.edited`, `state.change`, `group.join`, `group.leave`, `group.v2.join`, `group.v2.leave`, `group.v2.update`, `group.v2.participants`, `presence.update`, `poll.vote`, `poll.vote.failed`, `chat.archive`, `call.received`, `call.accepted`, `call.rejected`, `label.upsert`, `label.deleted`, `label.chat.added`, `label.chat.deleted`, `event.response`, `event.response.failed`, `engine.event`.

<a id="type-wahawebhookeventresponsefailedengine"></a>
### WAHAWebhookEventResponseFailedEngine

Base type: `string`. Allowed values: `WEBJS`, `WPP`, `NOWEB`, `GOWS`.

<a id="type-wahawebhookeventresponsefailedevent"></a>
### WAHAWebhookEventResponseFailedEvent

Base type: `string`. Allowed values: `session.status`, `message`, `message.reaction`, `message.any`, `message.ack`, `message.ack.group`, `message.waiting`, `message.revoked`, `message.edited`, `state.change`, `group.join`, `group.leave`, `group.v2.join`, `group.v2.leave`, `group.v2.update`, `group.v2.participants`, `presence.update`, `poll.vote`, `poll.vote.failed`, `chat.archive`, `call.received`, `call.accepted`, `call.rejected`, `label.upsert`, `label.deleted`, `label.chat.added`, `label.chat.deleted`, `event.response`, `event.response.failed`, `engine.event`.

<a id="type-wahawebhookgroupjoinengine"></a>
### WAHAWebhookGroupJoinEngine

Base type: `string`. Allowed values: `WEBJS`, `WPP`, `NOWEB`, `GOWS`.

<a id="type-wahawebhookgroupjoinevent"></a>
### WAHAWebhookGroupJoinEvent

Base type: `string`. Allowed values: `session.status`, `message`, `message.reaction`, `message.any`, `message.ack`, `message.ack.group`, `message.waiting`, `message.revoked`, `message.edited`, `state.change`, `group.join`, `group.leave`, `group.v2.join`, `group.v2.leave`, `group.v2.update`, `group.v2.participants`, `presence.update`, `poll.vote`, `poll.vote.failed`, `chat.archive`, `call.received`, `call.accepted`, `call.rejected`, `label.upsert`, `label.deleted`, `label.chat.added`, `label.chat.deleted`, `event.response`, `event.response.failed`, `engine.event`.

<a id="type-wahawebhookgroupleaveengine"></a>
### WAHAWebhookGroupLeaveEngine

Base type: `string`. Allowed values: `WEBJS`, `WPP`, `NOWEB`, `GOWS`.

<a id="type-wahawebhookgroupleaveevent"></a>
### WAHAWebhookGroupLeaveEvent

Base type: `string`. Allowed values: `session.status`, `message`, `message.reaction`, `message.any`, `message.ack`, `message.ack.group`, `message.waiting`, `message.revoked`, `message.edited`, `state.change`, `group.join`, `group.leave`, `group.v2.join`, `group.v2.leave`, `group.v2.update`, `group.v2.participants`, `presence.update`, `poll.vote`, `poll.vote.failed`, `chat.archive`, `call.received`, `call.accepted`, `call.rejected`, `label.upsert`, `label.deleted`, `label.chat.added`, `label.chat.deleted`, `event.response`, `event.response.failed`, `engine.event`.

<a id="type-wahawebhooklabelchataddedengine"></a>
### WAHAWebhookLabelChatAddedEngine

Base type: `string`. Allowed values: `WEBJS`, `WPP`, `NOWEB`, `GOWS`.

<a id="type-wahawebhooklabelchataddedevent"></a>
### WAHAWebhookLabelChatAddedEvent

Base type: `string`. Allowed values: `session.status`, `message`, `message.reaction`, `message.any`, `message.ack`, `message.ack.group`, `message.waiting`, `message.revoked`, `message.edited`, `state.change`, `group.join`, `group.leave`, `group.v2.join`, `group.v2.leave`, `group.v2.update`, `group.v2.participants`, `presence.update`, `poll.vote`, `poll.vote.failed`, `chat.archive`, `call.received`, `call.accepted`, `call.rejected`, `label.upsert`, `label.deleted`, `label.chat.added`, `label.chat.deleted`, `event.response`, `event.response.failed`, `engine.event`.

<a id="type-wahawebhooklabelchatdeletedengine"></a>
### WAHAWebhookLabelChatDeletedEngine

Base type: `string`. Allowed values: `WEBJS`, `WPP`, `NOWEB`, `GOWS`.

<a id="type-wahawebhooklabelchatdeletedevent"></a>
### WAHAWebhookLabelChatDeletedEvent

Base type: `string`. Allowed values: `session.status`, `message`, `message.reaction`, `message.any`, `message.ack`, `message.ack.group`, `message.waiting`, `message.revoked`, `message.edited`, `state.change`, `group.join`, `group.leave`, `group.v2.join`, `group.v2.leave`, `group.v2.update`, `group.v2.participants`, `presence.update`, `poll.vote`, `poll.vote.failed`, `chat.archive`, `call.received`, `call.accepted`, `call.rejected`, `label.upsert`, `label.deleted`, `label.chat.added`, `label.chat.deleted`, `event.response`, `event.response.failed`, `engine.event`.

<a id="type-wahawebhooklabeldeletedengine"></a>
### WAHAWebhookLabelDeletedEngine

Base type: `string`. Allowed values: `WEBJS`, `WPP`, `NOWEB`, `GOWS`.

<a id="type-wahawebhooklabeldeletedevent"></a>
### WAHAWebhookLabelDeletedEvent

Base type: `string`. Allowed values: `session.status`, `message`, `message.reaction`, `message.any`, `message.ack`, `message.ack.group`, `message.waiting`, `message.revoked`, `message.edited`, `state.change`, `group.join`, `group.leave`, `group.v2.join`, `group.v2.leave`, `group.v2.update`, `group.v2.participants`, `presence.update`, `poll.vote`, `poll.vote.failed`, `chat.archive`, `call.received`, `call.accepted`, `call.rejected`, `label.upsert`, `label.deleted`, `label.chat.added`, `label.chat.deleted`, `event.response`, `event.response.failed`, `engine.event`.

<a id="type-wahawebhooklabelupsertengine"></a>
### WAHAWebhookLabelUpsertEngine

Base type: `string`. Allowed values: `WEBJS`, `WPP`, `NOWEB`, `GOWS`.

<a id="type-wahawebhooklabelupsertevent"></a>
### WAHAWebhookLabelUpsertEvent

Base type: `string`. Allowed values: `session.status`, `message`, `message.reaction`, `message.any`, `message.ack`, `message.ack.group`, `message.waiting`, `message.revoked`, `message.edited`, `state.change`, `group.join`, `group.leave`, `group.v2.join`, `group.v2.leave`, `group.v2.update`, `group.v2.participants`, `presence.update`, `poll.vote`, `poll.vote.failed`, `chat.archive`, `call.received`, `call.accepted`, `call.rejected`, `label.upsert`, `label.deleted`, `label.chat.added`, `label.chat.deleted`, `event.response`, `event.response.failed`, `engine.event`.

<a id="type-wahawebhookmessageackengine"></a>
### WAHAWebhookMessageAckEngine

Base type: `string`. Allowed values: `WEBJS`, `WPP`, `NOWEB`, `GOWS`.

<a id="type-wahawebhookmessageackevent"></a>
### WAHAWebhookMessageAckEvent

Base type: `string`. Allowed values: `session.status`, `message`, `message.reaction`, `message.any`, `message.ack`, `message.ack.group`, `message.waiting`, `message.revoked`, `message.edited`, `state.change`, `group.join`, `group.leave`, `group.v2.join`, `group.v2.leave`, `group.v2.update`, `group.v2.participants`, `presence.update`, `poll.vote`, `poll.vote.failed`, `chat.archive`, `call.received`, `call.accepted`, `call.rejected`, `label.upsert`, `label.deleted`, `label.chat.added`, `label.chat.deleted`, `event.response`, `event.response.failed`, `engine.event`.

<a id="type-wahawebhookmessageackgroupengine"></a>
### WAHAWebhookMessageAckGroupEngine

Base type: `string`. Allowed values: `WEBJS`, `WPP`, `NOWEB`, `GOWS`.

<a id="type-wahawebhookmessageackgroupevent"></a>
### WAHAWebhookMessageAckGroupEvent

Base type: `string`. Allowed values: `session.status`, `message`, `message.reaction`, `message.any`, `message.ack`, `message.ack.group`, `message.waiting`, `message.revoked`, `message.edited`, `state.change`, `group.join`, `group.leave`, `group.v2.join`, `group.v2.leave`, `group.v2.update`, `group.v2.participants`, `presence.update`, `poll.vote`, `poll.vote.failed`, `chat.archive`, `call.received`, `call.accepted`, `call.rejected`, `label.upsert`, `label.deleted`, `label.chat.added`, `label.chat.deleted`, `event.response`, `event.response.failed`, `engine.event`.

<a id="type-wahawebhookmessageanyengine"></a>
### WAHAWebhookMessageAnyEngine

Base type: `string`. Allowed values: `WEBJS`, `WPP`, `NOWEB`, `GOWS`.

<a id="type-wahawebhookmessageanyevent"></a>
### WAHAWebhookMessageAnyEvent

Base type: `string`. Allowed values: `session.status`, `message`, `message.reaction`, `message.any`, `message.ack`, `message.ack.group`, `message.waiting`, `message.revoked`, `message.edited`, `state.change`, `group.join`, `group.leave`, `group.v2.join`, `group.v2.leave`, `group.v2.update`, `group.v2.participants`, `presence.update`, `poll.vote`, `poll.vote.failed`, `chat.archive`, `call.received`, `call.accepted`, `call.rejected`, `label.upsert`, `label.deleted`, `label.chat.added`, `label.chat.deleted`, `event.response`, `event.response.failed`, `engine.event`.

<a id="type-wahawebhookmessageeditedengine"></a>
### WAHAWebhookMessageEditedEngine

Base type: `string`. Allowed values: `WEBJS`, `WPP`, `NOWEB`, `GOWS`.

<a id="type-wahawebhookmessageeditedevent"></a>
### WAHAWebhookMessageEditedEvent

Base type: `string`. Allowed values: `session.status`, `message`, `message.reaction`, `message.any`, `message.ack`, `message.ack.group`, `message.waiting`, `message.revoked`, `message.edited`, `state.change`, `group.join`, `group.leave`, `group.v2.join`, `group.v2.leave`, `group.v2.update`, `group.v2.participants`, `presence.update`, `poll.vote`, `poll.vote.failed`, `chat.archive`, `call.received`, `call.accepted`, `call.rejected`, `label.upsert`, `label.deleted`, `label.chat.added`, `label.chat.deleted`, `event.response`, `event.response.failed`, `engine.event`.

<a id="type-wahawebhookmessageengine"></a>
### WAHAWebhookMessageEngine

Base type: `string`. Allowed values: `WEBJS`, `WPP`, `NOWEB`, `GOWS`.

<a id="type-wahawebhookmessageevent"></a>
### WAHAWebhookMessageEvent

Base type: `string`. Allowed values: `session.status`, `message`, `message.reaction`, `message.any`, `message.ack`, `message.ack.group`, `message.waiting`, `message.revoked`, `message.edited`, `state.change`, `group.join`, `group.leave`, `group.v2.join`, `group.v2.leave`, `group.v2.update`, `group.v2.participants`, `presence.update`, `poll.vote`, `poll.vote.failed`, `chat.archive`, `call.received`, `call.accepted`, `call.rejected`, `label.upsert`, `label.deleted`, `label.chat.added`, `label.chat.deleted`, `event.response`, `event.response.failed`, `engine.event`.

<a id="type-wahawebhookmessagereactionengine"></a>
### WAHAWebhookMessageReactionEngine

Base type: `string`. Allowed values: `WEBJS`, `WPP`, `NOWEB`, `GOWS`.

<a id="type-wahawebhookmessagereactionevent"></a>
### WAHAWebhookMessageReactionEvent

Base type: `string`. Allowed values: `session.status`, `message`, `message.reaction`, `message.any`, `message.ack`, `message.ack.group`, `message.waiting`, `message.revoked`, `message.edited`, `state.change`, `group.join`, `group.leave`, `group.v2.join`, `group.v2.leave`, `group.v2.update`, `group.v2.participants`, `presence.update`, `poll.vote`, `poll.vote.failed`, `chat.archive`, `call.received`, `call.accepted`, `call.rejected`, `label.upsert`, `label.deleted`, `label.chat.added`, `label.chat.deleted`, `event.response`, `event.response.failed`, `engine.event`.

<a id="type-wahawebhookmessagerevokedengine"></a>
### WAHAWebhookMessageRevokedEngine

Base type: `string`. Allowed values: `WEBJS`, `WPP`, `NOWEB`, `GOWS`.

<a id="type-wahawebhookmessagerevokedevent"></a>
### WAHAWebhookMessageRevokedEvent

Base type: `string`. Allowed values: `session.status`, `message`, `message.reaction`, `message.any`, `message.ack`, `message.ack.group`, `message.waiting`, `message.revoked`, `message.edited`, `state.change`, `group.join`, `group.leave`, `group.v2.join`, `group.v2.leave`, `group.v2.update`, `group.v2.participants`, `presence.update`, `poll.vote`, `poll.vote.failed`, `chat.archive`, `call.received`, `call.accepted`, `call.rejected`, `label.upsert`, `label.deleted`, `label.chat.added`, `label.chat.deleted`, `event.response`, `event.response.failed`, `engine.event`.

<a id="type-wahawebhookpollvoteengine"></a>
### WAHAWebhookPollVoteEngine

Base type: `string`. Allowed values: `WEBJS`, `WPP`, `NOWEB`, `GOWS`.

<a id="type-wahawebhookpollvoteevent"></a>
### WAHAWebhookPollVoteEvent

Base type: `string`. Allowed values: `session.status`, `message`, `message.reaction`, `message.any`, `message.ack`, `message.ack.group`, `message.waiting`, `message.revoked`, `message.edited`, `state.change`, `group.join`, `group.leave`, `group.v2.join`, `group.v2.leave`, `group.v2.update`, `group.v2.participants`, `presence.update`, `poll.vote`, `poll.vote.failed`, `chat.archive`, `call.received`, `call.accepted`, `call.rejected`, `label.upsert`, `label.deleted`, `label.chat.added`, `label.chat.deleted`, `event.response`, `event.response.failed`, `engine.event`.

<a id="type-wahawebhookpollvotefailedengine"></a>
### WAHAWebhookPollVoteFailedEngine

Base type: `string`. Allowed values: `WEBJS`, `WPP`, `NOWEB`, `GOWS`.

<a id="type-wahawebhookpollvotefailedevent"></a>
### WAHAWebhookPollVoteFailedEvent

Base type: `string`. Allowed values: `session.status`, `message`, `message.reaction`, `message.any`, `message.ack`, `message.ack.group`, `message.waiting`, `message.revoked`, `message.edited`, `state.change`, `group.join`, `group.leave`, `group.v2.join`, `group.v2.leave`, `group.v2.update`, `group.v2.participants`, `presence.update`, `poll.vote`, `poll.vote.failed`, `chat.archive`, `call.received`, `call.accepted`, `call.rejected`, `label.upsert`, `label.deleted`, `label.chat.added`, `label.chat.deleted`, `event.response`, `event.response.failed`, `engine.event`.

<a id="type-wahawebhookpresenceupdateengine"></a>
### WAHAWebhookPresenceUpdateEngine

Base type: `string`. Allowed values: `WEBJS`, `WPP`, `NOWEB`, `GOWS`.

<a id="type-wahawebhookpresenceupdateevent"></a>
### WAHAWebhookPresenceUpdateEvent

Base type: `string`. Allowed values: `session.status`, `message`, `message.reaction`, `message.any`, `message.ack`, `message.ack.group`, `message.waiting`, `message.revoked`, `message.edited`, `state.change`, `group.join`, `group.leave`, `group.v2.join`, `group.v2.leave`, `group.v2.update`, `group.v2.participants`, `presence.update`, `poll.vote`, `poll.vote.failed`, `chat.archive`, `call.received`, `call.accepted`, `call.rejected`, `label.upsert`, `label.deleted`, `label.chat.added`, `label.chat.deleted`, `event.response`, `event.response.failed`, `engine.event`.

<a id="type-wahawebhooksessionstatusengine"></a>
### WAHAWebhookSessionStatusEngine

Base type: `string`. Allowed values: `WEBJS`, `WPP`, `NOWEB`, `GOWS`.

<a id="type-wahawebhooksessionstatusevent"></a>
### WAHAWebhookSessionStatusEvent

Base type: `string`. Allowed values: `session.status`, `message`, `message.reaction`, `message.any`, `message.ack`, `message.ack.group`, `message.waiting`, `message.revoked`, `message.edited`, `state.change`, `group.join`, `group.leave`, `group.v2.join`, `group.v2.leave`, `group.v2.update`, `group.v2.participants`, `presence.update`, `poll.vote`, `poll.vote.failed`, `chat.archive`, `call.received`, `call.accepted`, `call.rejected`, `label.upsert`, `label.deleted`, `label.chat.added`, `label.chat.deleted`, `event.response`, `event.response.failed`, `engine.event`.

<a id="type-wahawebhookstatechangeengine"></a>
### WAHAWebhookStateChangeEngine

Base type: `string`. Allowed values: `WEBJS`, `WPP`, `NOWEB`, `GOWS`.

<a id="type-wahawebhookstatechangeevent"></a>
### WAHAWebhookStateChangeEvent

Base type: `string`. Allowed values: `session.status`, `message`, `message.reaction`, `message.any`, `message.ack`, `message.ack.group`, `message.waiting`, `message.revoked`, `message.edited`, `state.change`, `group.join`, `group.leave`, `group.v2.join`, `group.v2.leave`, `group.v2.update`, `group.v2.participants`, `presence.update`, `poll.vote`, `poll.vote.failed`, `chat.archive`, `call.received`, `call.accepted`, `call.rejected`, `label.upsert`, `label.deleted`, `label.chat.added`, `label.chat.deleted`, `event.response`, `event.response.failed`, `engine.event`.

<a id="type-wamessageack"></a>
### WAMessageAck

Base type: `float64`. Allowed values: `-1`, `0`, `1`, `2`, `3`, `4`.

<a id="type-wamessageackbodyack"></a>
### WAMessageAckBodyAck

Base type: `float64`. Allowed values: `-1`, `0`, `1`, `2`, `3`, `4`.

<a id="type-wamessageeditedbodyack"></a>
### WAMessageEditedBodyAck

Base type: `float64`. Allowed values: `-1`, `0`, `1`, `2`, `3`, `4`.

<a id="type-wamessageeditedbodysource"></a>
### WAMessageEditedBodySource

Base type: `string`. Allowed values: `api`, `app`.

<a id="type-wamessagereactionsource"></a>
### WAMessageReactionSource

Base type: `string`. Allowed values: `api`, `app`.

<a id="type-wamessagesource"></a>
### WAMessageSource

Base type: `string`. Allowed values: `api`, `app`.

<a id="type-wasessionstatusbodystatus"></a>
### WASessionStatusBodyStatus

Base type: `string`. Allowed values: `STOPPED`, `STARTING`, `SCAN_QR_CODE`, `PASSKEY_REQUIRED`, `PASSKEY_CONFIRMATION_REQUIRED`, `WORKING`, `FAILED`.

<a id="type-webhookgroupv2joinengine"></a>
### WebhookGroupV2JoinEngine

Base type: `string`. Allowed values: `WEBJS`, `WPP`, `NOWEB`, `GOWS`.

<a id="type-webhookgroupv2joinevent"></a>
### WebhookGroupV2JoinEvent

Base type: `string`. Allowed values: `session.status`, `message`, `message.reaction`, `message.any`, `message.ack`, `message.ack.group`, `message.waiting`, `message.revoked`, `message.edited`, `state.change`, `group.join`, `group.leave`, `group.v2.join`, `group.v2.leave`, `group.v2.update`, `group.v2.participants`, `presence.update`, `poll.vote`, `poll.vote.failed`, `chat.archive`, `call.received`, `call.accepted`, `call.rejected`, `label.upsert`, `label.deleted`, `label.chat.added`, `label.chat.deleted`, `event.response`, `event.response.failed`, `engine.event`.

<a id="type-webhookgroupv2leaveengine"></a>
### WebhookGroupV2LeaveEngine

Base type: `string`. Allowed values: `WEBJS`, `WPP`, `NOWEB`, `GOWS`.

<a id="type-webhookgroupv2leaveevent"></a>
### WebhookGroupV2LeaveEvent

Base type: `string`. Allowed values: `session.status`, `message`, `message.reaction`, `message.any`, `message.ack`, `message.ack.group`, `message.waiting`, `message.revoked`, `message.edited`, `state.change`, `group.join`, `group.leave`, `group.v2.join`, `group.v2.leave`, `group.v2.update`, `group.v2.participants`, `presence.update`, `poll.vote`, `poll.vote.failed`, `chat.archive`, `call.received`, `call.accepted`, `call.rejected`, `label.upsert`, `label.deleted`, `label.chat.added`, `label.chat.deleted`, `event.response`, `event.response.failed`, `engine.event`.

<a id="type-webhookgroupv2participantsengine"></a>
### WebhookGroupV2ParticipantsEngine

Base type: `string`. Allowed values: `WEBJS`, `WPP`, `NOWEB`, `GOWS`.

<a id="type-webhookgroupv2participantsevent"></a>
### WebhookGroupV2ParticipantsEvent

Base type: `string`. Allowed values: `session.status`, `message`, `message.reaction`, `message.any`, `message.ack`, `message.ack.group`, `message.waiting`, `message.revoked`, `message.edited`, `state.change`, `group.join`, `group.leave`, `group.v2.join`, `group.v2.leave`, `group.v2.update`, `group.v2.participants`, `presence.update`, `poll.vote`, `poll.vote.failed`, `chat.archive`, `call.received`, `call.accepted`, `call.rejected`, `label.upsert`, `label.deleted`, `label.chat.added`, `label.chat.deleted`, `event.response`, `event.response.failed`, `engine.event`.

<a id="type-webhookgroupv2updateengine"></a>
### WebhookGroupV2UpdateEngine

Base type: `string`. Allowed values: `WEBJS`, `WPP`, `NOWEB`, `GOWS`.

<a id="type-webhookgroupv2updateevent"></a>
### WebhookGroupV2UpdateEvent

Base type: `string`. Allowed values: `session.status`, `message`, `message.reaction`, `message.any`, `message.ack`, `message.ack.group`, `message.waiting`, `message.revoked`, `message.edited`, `state.change`, `group.join`, `group.leave`, `group.v2.join`, `group.v2.leave`, `group.v2.update`, `group.v2.participants`, `presence.update`, `poll.vote`, `poll.vote.failed`, `chat.archive`, `call.received`, `call.accepted`, `call.rejected`, `label.upsert`, `label.deleted`, `label.chat.added`, `label.chat.deleted`, `event.response`, `event.response.failed`, `engine.event`.

<!-- OpenAPI schema: ApiKeyDTO -->
<a id="type-apikeydto"></a>
### APIKeyDTO

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Actions` | `actions` | [`*SessionActionsDTO`](#type-sessionactionsdto) | no | yes | — | — |
| `ID` | `id` | `string` | yes | no | — | — |
| `IsActive` | `isActive` | `bool` | yes | no | — | — |
| `IsAdmin` | `isAdmin` | `bool` | yes | no | — | — |
| `Key` | `key` | `string` | yes | no | — | — |
| `Session` | `session` | `*string` | no | yes | — | — |

<!-- OpenAPI schema: ApiKeyRequest -->
<a id="type-apikeyrequest"></a>
### APIKeyRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Actions` | `actions` | [`*SessionActionsDTO`](#type-sessionactionsdto) | no | yes | — | — |
| `IsActive` | `isActive` | `bool` | yes | no | `true` | — |
| `IsAdmin` | `isAdmin` | `bool` | yes | no | `false` | — |
| `Session` | `session` | `*string` | yes | yes | — | — |

<!-- OpenAPI schema: App -->
<a id="type-app"></a>
### App

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `App` | `app` | [`AppApp`](#type-appapp) | yes | no | — | — |
| `Config` | `config` | `map[string]any` | yes | no | — | — |
| `Enabled` | `enabled` | `*bool` | no | no | `true` | Enable or disable this app without deleting it. If omitted, treated as enabled (true). |
| `ID` | `id` | `string` | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |

<!-- OpenAPI schema: Base64File -->
<a id="type-base64file"></a>
### Base64File

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Data` | `data` | `string` | yes | no | — | — |
| `Mimetype` | `mimetype` | `string` | yes | no | — | — |

<!-- OpenAPI schema: BinaryFile -->
<a id="type-binaryfile"></a>
### BinaryFile

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Data` | `data` | `string` | yes | no | — | Base64-encoded data of the file |
| `Filename` | `filename` | `*string` | no | no | — | Document file name. Optional |
| `Mimetype` | `mimetype` | `string` | yes | no | — | MIME type of the attachment. |

<!-- OpenAPI schema: Button -->
<a id="type-button"></a>
### Button

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `CopyCode` | `copyCode` | `*string` | no | no | — | — |
| `ID` | `id` | `*string` | no | no | — | — |
| `PhoneNumber` | `phoneNumber` | `*string` | no | no | — | — |
| `Text` | `text` | `string` | yes | no | — | — |
| `Type` | `type` | [`ButtonType`](#type-buttontype) | yes | no | `"reply"` | — |
| `URL` | `url` | `*string` | no | no | — | — |

<!-- OpenAPI schema: CallData -->
<a id="type-calldata"></a>
### CallData

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Data` | `_data` | `map[string]any` | yes | no | — | — |
| `From` | `from` | `*string` | no | no | — | — |
| `ID` | `id` | `string` | yes | no | — | Call ID |
| `IsGroup` | `isGroup` | `bool` | yes | no | — | — |
| `IsVideo` | `isVideo` | `bool` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | — |

<!-- OpenAPI schema: CallsAppChannelConfig -->
<a id="type-callsappchannelconfig"></a>
### CallsAppChannelConfig

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Message` | `message` | `*string` | no | no | — | Optional auto-reply message sent after the call is rejected. If empty, no message is sent. |
| `Reject` | `reject` | `bool` | yes | no | `true` | Reject incoming calls for this chat type |
| `WaitBeforeDecline` | `waitBeforeDecline` | `*float64` | no | no | — | Seconds to wait before declining the call. If not set or undefined, the call is declined immediately (0 seconds). |
| `WaitBeforeResponse` | `waitBeforeResponse` | `*float64` | no | no | — | Seconds to wait before sending the auto-reply message. If not set or undefined, the message is sent immediately (0 seconds). |

<!-- OpenAPI schema: CallsAppConfig -->
<a id="type-callsappconfig"></a>
### CallsAppConfig

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Dm` | `dm` | [`CallsAppChannelConfig`](#type-callsappchannelconfig) | yes | no | `{"reject":true}` | Rules applied to direct messages (non-group calls) |
| `Group` | `group` | [`CallsAppChannelConfig`](#type-callsappchannelconfig) | yes | no | `{"reject":true}` | Rules applied to group calls |

<!-- OpenAPI schema: Channel -->
<a id="type-channel"></a>
### Channel

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Description` | `description` | `*string` | no | no | — | — |
| `ID` | `id` | `string` | yes | no | — | Newsletter id |
| `Invite` | `invite` | `string` | yes | no | — | Invite link |
| `Name` | `name` | `string` | yes | no | — | Channel name |
| `Picture` | `picture` | `*string` | no | no | — | Channel's picture |
| `Preview` | `preview` | `*string` | no | no | — | Preview for channel's picture |
| `Role` | `role` | [`ChannelRole`](#type-channelrole) | yes | no | — | — |
| `SubscribersCount` | `subscribersCount` | `float64` | yes | no | — | — |
| `Verified` | `verified` | `bool` | yes | no | — | — |

<!-- OpenAPI schema: ChannelCategory -->
<a id="type-channelcategory"></a>
### ChannelCategory

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Name` | `name` | `string` | yes | no | — | — |
| `Value` | `value` | `string` | yes | no | — | — |

<!-- OpenAPI schema: ChannelCountry -->
<a id="type-channelcountry"></a>
### ChannelCountry

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Code` | `code` | `string` | yes | no | — | — |
| `Name` | `name` | `string` | yes | no | — | — |

<!-- OpenAPI schema: ChannelListResult -->
<a id="type-channellistresult"></a>
### ChannelListResult

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Channels` | `channels` | [`[]ChannelPublicInfo`](#type-channelpublicinfo) | yes | no | — | — |
| `Page` | `page` | [`ChannelPagination`](#type-channelpagination) | yes | no | — | — |

<!-- OpenAPI schema: ChannelMessage -->
<a id="type-channelmessage"></a>
### ChannelMessage

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Message` | `message` | [`WAMessage`](#type-wamessage) | yes | no | — | — |
| `Reactions` | `reactions` | `map[string]float64` | yes | no | — | — |
| `ViewCount` | `viewCount` | `float64` | yes | no | — | — |

<!-- OpenAPI schema: ChannelPagination -->
<a id="type-channelpagination"></a>
### ChannelPagination

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `EndCursor` | `endCursor` | `*string` | yes | yes | — | — |
| `HasNextPage` | `hasNextPage` | `bool` | yes | no | — | — |
| `HasPreviousPage` | `hasPreviousPage` | `bool` | yes | no | — | — |
| `StartCursor` | `startCursor` | `*string` | yes | yes | — | — |

<!-- OpenAPI schema: ChannelPublicInfo -->
<a id="type-channelpublicinfo"></a>
### ChannelPublicInfo

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Description` | `description` | `*string` | no | no | — | — |
| `ID` | `id` | `string` | yes | no | — | Newsletter id |
| `Invite` | `invite` | `string` | yes | no | — | Invite link |
| `Name` | `name` | `string` | yes | no | — | Channel name |
| `Picture` | `picture` | `*string` | no | no | — | Channel's picture |
| `Preview` | `preview` | `*string` | no | no | — | Preview for channel's picture |
| `SubscribersCount` | `subscribersCount` | `float64` | yes | no | — | — |
| `Verified` | `verified` | `bool` | yes | no | — | — |

<!-- OpenAPI schema: ChannelSearchByText -->
<a id="type-channelsearchbytext"></a>
### ChannelSearchByText

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Categories` | `categories` | `[]string` | yes | no | `[]` | — |
| `Limit` | `limit` | `float64` | yes | no | `50` | — |
| `StartCursor` | `startCursor` | `string` | yes | no | `""` | — |
| `Text` | `text` | `string` | yes | no | `"Donald Trump"` | — |

<!-- OpenAPI schema: ChannelSearchByView -->
<a id="type-channelsearchbyview"></a>
### ChannelSearchByView

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Categories` | `categories` | `[]string` | yes | no | `[]` | — |
| `Countries` | `countries` | `[]string` | yes | no | `["US"]` | — |
| `Limit` | `limit` | `float64` | yes | no | `50` | — |
| `StartCursor` | `startCursor` | `string` | yes | no | `""` | — |
| `View` | `view` | `string` | yes | no | `"RECOMMENDED"` | — |

<!-- OpenAPI schema: ChannelView -->
<a id="type-channelview"></a>
### ChannelView

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Name` | `name` | `string` | yes | no | — | — |
| `Value` | `value` | `string` | yes | no | — | — |

<!-- OpenAPI schema: ChatArchiveEvent -->
<a id="type-chatarchiveevent"></a>
### ChatArchiveEvent

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Archived` | `archived` | `bool` | yes | no | — | — |
| `ID` | `id` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | — |

<!-- OpenAPI schema: ChatPictureResponse -->
<a id="type-chatpictureresponse"></a>
### ChatPictureResponse

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `URL` | `url` | `string` | yes | no | — | — |

<!-- OpenAPI schema: ChatRequest -->
<a id="type-chatrequest"></a>
### ChatRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ChatID` | `chatId` | `string` | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | `"default"` | — |

<!-- OpenAPI schema: ChatSummary -->
<a id="type-chatsummary"></a>
### ChatSummary

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Chat` | `_chat` | `map[string]any` | yes | no | — | — |
| `ID` | `id` | `string` | yes | no | — | — |
| `LastMessage` | `lastMessage` | `map[string]any` | yes | no | — | — |
| `Name` | `name` | `*string` | yes | yes | — | — |
| `Picture` | `picture` | `*string` | yes | yes | — | — |

<!-- OpenAPI schema: ChatWootAppConfig -->
<a id="type-chatwootappconfig"></a>
### ChatWootAppConfig

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `AccountID` | `accountId` | `float64` | yes | no | — | — |
| `AccountToken` | `accountToken` | `string` | yes | no | — | — |
| `Commands` | `commands` | [`*ChatWootCommandsConfig`](#type-chatwootcommandsconfig) | no | no | — | — |
| `Conversations` | `conversations` | [`*ChatWootConversationsConfig`](#type-chatwootconversationsconfig) | no | no | — | — |
| `InboxID` | `inboxId` | `float64` | yes | no | — | — |
| `InboxIDentifier` | `inboxIdentifier` | `string` | yes | no | — | — |
| `LinkPreview` | `linkPreview` | [`*ChatWootAppConfigLinkPreview`](#type-chatwootappconfiglinkpreview) | no | no | `"OFF"` | — |
| `Locale` | `locale` | `string` | yes | no | `"en-US"` | — |
| `Templates` | `templates` | `*map[string]any` | no | no | — | — |
| `URL` | `url` | `string` | yes | no | — | — |

<!-- OpenAPI schema: ChatWootCommandsConfig -->
<a id="type-chatwootcommandsconfig"></a>
### ChatWootCommandsConfig

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Queue` | `queue` | `*bool` | no | no | `false` | — |
| `Server` | `server` | `bool` | yes | no | `true` | — |

<!-- OpenAPI schema: ChatWootConversationsConfig -->
<a id="type-chatwootconversationsconfig"></a>
### ChatWootConversationsConfig

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `MarkAsRead` | `markAsRead` | `*bool` | no | no | `true` | Process message.ack events to mark ChatWoot conversations as read. Enabled by default. |
| `Sort` | `sort` | [`ChatWootConversationsConfigSort`](#type-chatwootconversationsconfigsort) | yes | no | — | — |
| `Status` | `status` | [`*[]ChatWootConversationsConfigStatusItem`](#type-chatwootconversationsconfigstatusitem) | yes | yes | — | — |

<!-- OpenAPI schema: ClientSessionConfig -->
<a id="type-clientsessionconfig"></a>
### ClientSessionConfig

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `BrowserName` | `browserName` | `*string` | no | no | — | — |
| `DeviceName` | `deviceName` | `*string` | no | no | — | — |

<!-- OpenAPI schema: Contact -->
<a id="type-contact"></a>
### Contact

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `FullName` | `fullName` | `string` | yes | no | — | The full name of the contact |
| `Organization` | `organization` | `*string` | no | no | — | The organization of the contact |
| `PhoneNumber` | `phoneNumber` | `string` | yes | no | — | The phone number of the contact |
| `Vcard` | `vcard` | `string` | yes | no | — | — |
| `WhatsappID` | `whatsappId` | `*string` | no | no | — | The whatsapp id of the contact. DO NOT add + or @c.us |

<!-- OpenAPI schema: ContactRequest -->
<a id="type-contactrequest"></a>
### ContactRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ContactID` | `contactId` | `string` | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | `"default"` | — |

<!-- OpenAPI schema: ContactUpdateBody -->
<a id="type-contactupdatebody"></a>
### ContactUpdateBody

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `FirstName` | `firstName` | `string` | yes | no | `"John"` | Contact First Name |
| `LastName` | `lastName` | `string` | yes | no | `"Doe"` | Contact Last Name |

<!-- OpenAPI schema: CountResponse -->
<a id="type-countresponse"></a>
### CountResponse

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Count` | `count` | `float64` | yes | no | `0` | — |

<!-- OpenAPI schema: CreateChannelRequest -->
<a id="type-createchannelrequest"></a>
### CreateChannelRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Description` | `description` | `*string` | no | no | — | — |
| `Name` | `name` | `string` | yes | no | — | — |
| `Picture` | `picture` | [`*JSONUnion`](#type-jsonunion) | no | no | — | One of: RemoteFile, BinaryFile. |

<!-- OpenAPI schema: CreateGroupRequest -->
<a id="type-creategrouprequest"></a>
### CreateGroupRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Name` | `name` | `string` | yes | no | — | — |
| `Participants` | `participants` | [`[]Participant`](#type-participant) | yes | no | — | — |

<!-- OpenAPI schema: CustomHeader -->
<a id="type-customheader"></a>
### CustomHeader

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Name` | `name` | `string` | yes | no | — | — |
| `Value` | `value` | `string` | yes | no | — | — |

<!-- OpenAPI schema: DeleteStatusRequest -->
<a id="type-deletestatusrequest"></a>
### DeleteStatusRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Contacts` | `contacts` | `*[]string` | no | no | — | Contact list to send the status to. |
| `ID` | `id` | `*string` | no | no | — | Status message id to delete |

<!-- OpenAPI schema: DescriptionRequest -->
<a id="type-descriptionrequest"></a>
### DescriptionRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Description` | `description` | `string` | yes | no | — | — |

<!-- OpenAPI schema: EditMessageRequest -->
<a id="type-editmessagerequest"></a>
### EditMessageRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `LinkPreview` | `linkPreview` | `*bool` | no | no | `true` | — |
| `LinkPreviewHighQuality` | `linkPreviewHighQuality` | `*bool` | no | no | `false` | — |
| `Text` | `text` | `string` | yes | no | `"Hello, world!"` | — |

<!-- OpenAPI schema: EnginePayload -->
<a id="type-enginepayload"></a>
### EnginePayload

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Data` | `data` | `map[string]any` | yes | no | — | — |
| `Event` | `event` | `string` | yes | no | — | — |

<!-- OpenAPI schema: EventLocation -->
<a id="type-eventlocation"></a>
### EventLocation

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Name` | `name` | `string` | yes | no | — | Name of the location |

<!-- OpenAPI schema: EventMessage -->
<a id="type-eventmessage"></a>
### EventMessage

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Description` | `description` | `*string` | no | no | — | Description of the event |
| `EndTime` | `endTime` | `*float64` | no | no | — | End time of the event (Unix timestamp in seconds) |
| `ExtraGuestsAllowed` | `extraGuestsAllowed` | `*bool` | no | no | — | Whether extra guests are allowed |
| `Location` | `location` | [`*EventLocation`](#type-eventlocation) | no | no | — | Location of the event |
| `Name` | `name` | `string` | yes | no | — | Name of the event |
| `StartTime` | `startTime` | `float64` | yes | no | — | Start time of the event (Unix timestamp in seconds) |

<!-- OpenAPI schema: EventMessageRequest -->
<a id="type-eventmessagerequest"></a>
### EventMessageRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ChatID` | `chatId` | `string` | yes | no | — | — |
| `Event` | `event` | [`EventMessage`](#type-eventmessage) | yes | no | — | — |
| `ReplyTo` | `reply_to` | `*string` | no | no | — | The ID of the message to reply to - false_11111111111@c.us_AAAAAAAAAAAAAAAAAAAA |

<!-- OpenAPI schema: EventResponse -->
<a id="type-eventresponse"></a>
### EventResponse

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ExtraGuestCount` | `extraGuestCount` | `float64` | yes | no | — | — |
| `Response` | `response` | [`EventResponseResponse`](#type-eventresponseresponse) | yes | no | — | — |
| `TimestampMs` | `timestampMs` | `float64` | yes | no | — | — |

<!-- OpenAPI schema: EventResponsePayload -->
<a id="type-eventresponsepayload"></a>
### EventResponsePayload

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Data` | `_data` | `*map[string]any` | no | no | — | Message in a raw format that we get from WhatsApp. May be changed anytime, use it with caution! It depends a lot on the underlying backend. |
| `EventCreationKey` | `eventCreationKey` | [`MessageDestination`](#type-messagedestination) | yes | no | — | — |
| `EventResponse` | `eventResponse` | [`*EventResponse`](#type-eventresponse) | no | no | — | — |
| `From` | `from` | `string` | yes | no | — | ID for the Chat that this message was sent to, except if the message was sent by the current user |
| `FromMe` | `fromMe` | `bool` | yes | no | — | Indicates if the message was sent by the current user |
| `ID` | `id` | `string` | yes | no | — | Message ID |
| `Participant` | `participant` | `string` | yes | no | — | For groups - participant who sent the message |
| `Source` | `source` | [`EventResponsePayloadSource`](#type-eventresponsepayloadsource) | yes | no | — | The device that sent the message - either API or APP. Available in events (webhooks/websockets) only and only "fromMe: true" messages. |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp for when the message was created |
| `To` | `to` | `string` | yes | no | — | * ID for who this message is for. * If the message is sent by the current user, it will be the Chat to which the message is being sent. * If the message is sent by another user, it will be the ID for the current user. |

<!-- OpenAPI schema: FileContent -->
<a id="type-filecontent"></a>
### FileContent

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Data` | `data` | `*string` | no | no | — | Base64-encoded data of the file |

<!-- OpenAPI schema: FileURL -->
<a id="type-fileurl"></a>
### FileURL

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `URL` | `url` | `*string` | no | no | — | — |

<!-- OpenAPI schema: GetChatsOverviewParams -->
<a id="type-getchatsoverviewparams"></a>
### GetChatsOverviewParams

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Limit` | `limit` | `*float64` | no | no | `20` | — |
| `Merge` | `merge` | `*bool` | no | no | `true` | Merge LID (@lid) and phone-number (@c.us) chats referencing the same contact |
| `Offset` | `offset` | `*float64` | no | no | — | — |

<!-- OpenAPI schema: GowsConfig -->
<a id="type-gowsconfig"></a>
### GowsConfig

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Storage` | `storage` | [`*GowsStorageConfig`](#type-gowsstorageconfig) | no | no | — | — |

<!-- OpenAPI schema: GowsStorageConfig -->
<a id="type-gowsstorageconfig"></a>
### GowsStorageConfig

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Chats` | `chats` | `*bool` | no | yes | — | Store chats locally. Set to false to disable; omit or null to keep enabled. |
| `Groups` | `groups` | `*bool` | no | yes | — | Store groups locally. Set to false to disable; omit or null to keep enabled. |
| `Labels` | `labels` | `*bool` | no | yes | — | Store labels locally. Set to false to disable; omit or null to keep enabled. |
| `Messages` | `messages` | `*bool` | no | yes | — | Store messages locally. Set to false to disable; omit or null to keep enabled. |

<!-- OpenAPI schema: GroupId -->
<a id="type-groupid"></a>
### GroupID

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ID` | `id` | `string` | yes | no | — | — |

<!-- OpenAPI schema: GroupInfo -->
<a id="type-groupinfo"></a>
### GroupInfo

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Description` | `description` | `string` | yes | no | — | — |
| `ID` | `id` | `string` | yes | no | — | — |
| `Invite` | `invite` | `*string` | no | no | — | Invite URL |
| `MembersCanAddNewMember` | `membersCanAddNewMember` | `bool` | yes | no | — | Members can add new members |
| `MembersCanSendMessages` | `membersCanSendMessages` | `bool` | yes | no | — | Members can send messages to the group |
| `NewMembersApprovalRequired` | `newMembersApprovalRequired` | `bool` | yes | no | — | Admin approval required for new members |
| `Participants` | `participants` | [`[]GroupParticipant`](#type-groupparticipant) | yes | no | — | — |
| `Subject` | `subject` | `string` | yes | no | — | — |

<!-- OpenAPI schema: GroupParticipant -->
<a id="type-groupparticipant"></a>
### GroupParticipant

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ID` | `id` | `string` | yes | no | — | Member ID in @c.us or @lid format |
| `PN` | `pn` | `*string` | no | no | — | Member ID in @c.us format |
| `Role` | `role` | [`GroupParticipantRole`](#type-groupparticipantrole) | yes | no | — | — |

<!-- OpenAPI schema: GroupV2JoinEvent -->
<a id="type-groupv2joinevent"></a>
### GroupV2JoinEvent

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Data` | `_data` | `map[string]any` | yes | no | — | — |
| `Group` | `group` | [`GroupInfo`](#type-groupinfo) | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp |

<!-- OpenAPI schema: GroupV2LeaveEvent -->
<a id="type-groupv2leaveevent"></a>
### GroupV2LeaveEvent

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Data` | `_data` | `map[string]any` | yes | no | — | — |
| `Group` | `group` | [`GroupID`](#type-groupid) | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp |

<!-- OpenAPI schema: GroupV2ParticipantsEvent -->
<a id="type-groupv2participantsevent"></a>
### GroupV2ParticipantsEvent

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Data` | `_data` | `map[string]any` | yes | no | — | — |
| `Group` | `group` | [`GroupID`](#type-groupid) | yes | no | — | — |
| `Participants` | `participants` | [`[]GroupParticipant`](#type-groupparticipant) | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp |
| `Type` | `type` | [`GroupV2ParticipantsEventType`](#type-groupv2participantseventtype) | yes | no | — | Type of the event |

<!-- OpenAPI schema: GroupV2UpdateEvent -->
<a id="type-groupv2updateevent"></a>
### GroupV2UpdateEvent

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Data` | `_data` | `map[string]any` | yes | no | — | — |
| `Group` | `group` | `map[string]any` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp |

<!-- OpenAPI schema: HmacConfiguration -->
<a id="type-hmacconfiguration"></a>
### HMACConfiguration

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Key` | `key` | `*string` | no | no | — | — |

<a id="type-healthcontrollercheckjson200"></a>
### HealthControllerCheckJSON200

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Details` | `details` | [`*map[string]HealthControllerCheckJSON200DetailsValue`](#type-healthcontrollercheckjson200detailsvalue) | no | no | — | — |
| `Error` | `error` | [`*map[string]HealthControllerCheckJSON200ErrorValue`](#type-healthcontrollercheckjson200errorvalue) | no | yes | — | — |
| `Info` | `info` | [`*map[string]HealthControllerCheckJSON200InfoValue`](#type-healthcontrollercheckjson200infovalue) | no | yes | — | — |
| `Status` | `status` | `*string` | no | no | — | — |

<a id="type-healthcontrollercheckjson200detailsvalue"></a>
### HealthControllerCheckJSON200DetailsValue

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Status` | `status` | `string` | yes | no | — | — |

<a id="type-healthcontrollercheckjson200errorvalue"></a>
### HealthControllerCheckJSON200ErrorValue

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Status` | `status` | `string` | yes | no | — | — |

<a id="type-healthcontrollercheckjson200infovalue"></a>
### HealthControllerCheckJSON200InfoValue

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Status` | `status` | `string` | yes | no | — | — |

<a id="type-healthcontrollercheckjson503"></a>
### HealthControllerCheckJSON503

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Details` | `details` | [`*map[string]HealthControllerCheckJSON503DetailsValue`](#type-healthcontrollercheckjson503detailsvalue) | no | no | — | — |
| `Error` | `error` | [`*map[string]HealthControllerCheckJSON503ErrorValue`](#type-healthcontrollercheckjson503errorvalue) | no | yes | — | — |
| `Info` | `info` | [`*map[string]HealthControllerCheckJSON503InfoValue`](#type-healthcontrollercheckjson503infovalue) | no | yes | — | — |
| `Status` | `status` | `*string` | no | no | — | — |

<a id="type-healthcontrollercheckjson503detailsvalue"></a>
### HealthControllerCheckJSON503DetailsValue

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Status` | `status` | `string` | yes | no | — | — |

<a id="type-healthcontrollercheckjson503errorvalue"></a>
### HealthControllerCheckJSON503ErrorValue

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Status` | `status` | `string` | yes | no | — | — |

<a id="type-healthcontrollercheckjson503infovalue"></a>
### HealthControllerCheckJSON503InfoValue

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Status` | `status` | `string` | yes | no | — | — |

<!-- OpenAPI schema: IgnoreConfig -->
<a id="type-ignoreconfig"></a>
### IgnoreConfig

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Broadcast` | `broadcast` | `*bool` | no | no | — | Ignore broadcast events (broadcast list and status) |
| `Channels` | `channels` | `*bool` | no | no | — | Ignore channels events |
| `Groups` | `groups` | `*bool` | no | no | — | Ignore groups events |
| `Status` | `status` | `*bool` | no | no | — | Ignore a status@broadcast (stories) events |

<!-- OpenAPI schema: ImageStatus -->
<a id="type-imagestatus"></a>
### ImageStatus

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Caption` | `caption` | `*string` | no | no | — | — |
| `Contacts` | `contacts` | `*[]string` | no | no | — | Contact list to send the status to. |
| `File` | `file` | [`JSONUnion`](#type-jsonunion) | yes | no | — | One of: RemoteFile, BinaryFile. |
| `ID` | `id` | `*string` | no | no | — | Pre-generated status message id |

<!-- OpenAPI schema: JoinGroupRequest -->
<a id="type-joingrouprequest"></a>
### JoinGroupRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Code` | `code` | `string` | yes | no | — | Group code (123) or url (https://chat.whatsapp.com/123) |

<!-- OpenAPI schema: JoinGroupResponse -->
<a id="type-joingroupresponse"></a>
### JoinGroupResponse

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ID` | `id` | `string` | yes | no | — | Group ID |

<!-- OpenAPI schema: LidToPhoneNumber -->
<a id="type-lidtophonenumber"></a>
### LIDToPhoneNumber

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `LID` | `lid` | `*string` | no | no | — | Linked ID for the user |
| `PN` | `pn` | `*string` | no | no | — | Phone number (chat id) for the user |

<!-- OpenAPI schema: Label -->
<a id="type-label"></a>
### Label

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Color` | `color` | `float64` | yes | no | — | Color number, not hex |
| `ColorHex` | `colorHex` | `string` | yes | no | — | Color in hex |
| `ID` | `id` | `string` | yes | no | — | Label ID |
| `Name` | `name` | `string` | yes | no | — | Label name |

<!-- OpenAPI schema: LabelBody -->
<a id="type-labelbody"></a>
### LabelBody

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Color` | `color` | `*float64` | no | no | — | Color number, not hex |
| `ColorHex` | `colorHex` | `*string` | no | no | — | Color in hex |
| `Name` | `name` | `string` | yes | no | — | Label name |

<!-- OpenAPI schema: LabelChatAssociation -->
<a id="type-labelchatassociation"></a>
### LabelChatAssociation

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ChatID` | `chatId` | `string` | yes | no | — | Chat ID |
| `Label` | `label` | [`*Label`](#type-label) | yes | yes | — | — |
| `LabelID` | `labelId` | `string` | yes | no | — | Label ID |

<!-- OpenAPI schema: LabelID -->
<a id="type-labelid"></a>
### LabelID

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ID` | `id` | `string` | yes | no | — | Label ID |

<!-- OpenAPI schema: LinkPreviewData -->
<a id="type-linkpreviewdata"></a>
### LinkPreviewData

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Description` | `description` | `string` | yes | no | `"Check this out, amazing!"` | — |
| `Image` | `image` | [`*JSONUnion`](#type-jsonunion) | no | no | — | One of: FileURL, FileContent. |
| `Title` | `title` | `string` | yes | no | `"Your Title"` | — |
| `URL` | `url` | `string` | yes | no | `"https://github.com/"` | — |

<!-- OpenAPI schema: McpAppConfig -->
<a id="type-mcpappconfig"></a>
### McpAppConfig

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Actions` | `actions` | [`SessionActionsDTO`](#type-sessionactionsdto) | yes | no | — | Permission scopes for the generated API key. |
| `Key` | `key` | `*string` | no | yes | — | The API key value. Populated on read; not persisted in this record. |
| `KeyID` | `key_id` | `*string` | no | yes | — | ID of the API key created for this app. Read-only. |

<!-- OpenAPI schema: MeInfo -->
<a id="type-meinfo"></a>
### MeInfo

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ID` | `id` | `string` | yes | no | — | — |
| `Jid` | `jid` | `*string` | no | no | — | Your id with device number |
| `LID` | `lid` | `*string` | no | no | — | — |
| `PushName` | `pushName` | `string` | yes | no | — | — |

<!-- OpenAPI schema: MessageButtonReply -->
<a id="type-messagebuttonreply"></a>
### MessageButtonReply

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ChatID` | `chatId` | `string` | yes | no | — | — |
| `ReplyTo` | `replyTo` | `*string` | no | no | — | The ID of the message to reply to - false_11111111111@c.us_AAAAAAAAAAAAAAAAAAAA |
| `SelectedButtonID` | `selectedButtonID` | `string` | yes | no | — | — |
| `SelectedDisplayText` | `selectedDisplayText` | `string` | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | `"default"` | — |

<!-- OpenAPI schema: MessageContactVcardRequest -->
<a id="type-messagecontactvcardrequest"></a>
### MessageContactVcardRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ChatID` | `chatId` | `string` | yes | no | — | — |
| `Contacts` | `contacts` | [`[]JSONUnion`](#type-jsonunion) | yes | no | — | One of: VCardContact, Contact. |
| `ID` | `id` | `*string` | no | no | — | Pre-generated message id |
| `ReplyTo` | `reply_to` | `*string` | no | no | — | The ID of the message to reply to - false_11111111111@c.us_AAAAAAAAAAAAAAAAAAAA |
| `Session` | `session` | `string` | yes | no | `"default"` | — |

<!-- OpenAPI schema: MessageDestination -->
<a id="type-messagedestination"></a>
### MessageDestination

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `From` | `from` | `string` | yes | no | — | — |
| `FromMe` | `fromMe` | `bool` | yes | no | — | — |
| `ID` | `id` | `string` | yes | no | — | Message ID |
| `Participant` | `participant` | `*string` | no | no | — | — |
| `To` | `to` | `string` | yes | no | — | — |

<!-- OpenAPI schema: MessageFileRequest -->
<a id="type-messagefilerequest"></a>
### MessageFileRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Caption` | `caption` | `*string` | no | no | — | — |
| `ChatID` | `chatId` | `string` | yes | no | — | — |
| `File` | `file` | [`JSONUnion`](#type-jsonunion) | yes | no | — | One of: RemoteFile, BinaryFile. |
| `ReplyTo` | `reply_to` | `*string` | no | no | — | The ID of the message to reply to - false_11111111111@c.us_AAAAAAAAAAAAAAAAAAAA |
| `Session` | `session` | `string` | yes | no | `"default"` | — |

<!-- OpenAPI schema: MessageForwardRequest -->
<a id="type-messageforwardrequest"></a>
### MessageForwardRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ChatID` | `chatId` | `string` | yes | no | — | — |
| `ID` | `id` | `*string` | no | no | — | Pre-generated message id |
| `MessageID` | `messageId` | `string` | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | `"default"` | — |

<!-- OpenAPI schema: MessageImageRequest -->
<a id="type-messageimagerequest"></a>
### MessageImageRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Caption` | `caption` | `*string` | no | no | — | — |
| `ChatID` | `chatId` | `string` | yes | no | — | — |
| `File` | `file` | [`JSONUnion`](#type-jsonunion) | yes | no | — | One of: RemoteFile, BinaryFile. |
| `ReplyTo` | `reply_to` | `*string` | no | no | — | The ID of the message to reply to - false_11111111111@c.us_AAAAAAAAAAAAAAAAAAAA |
| `Session` | `session` | `string` | yes | no | `"default"` | — |

<!-- OpenAPI schema: MessageLinkCustomPreviewRequest -->
<a id="type-messagelinkcustompreviewrequest"></a>
### MessageLinkCustomPreviewRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ChatID` | `chatId` | `string` | yes | no | — | — |
| `LinkPreviewHighQuality` | `linkPreviewHighQuality` | `*bool` | no | no | `true` | — |
| `Preview` | `preview` | [`LinkPreviewData`](#type-linkpreviewdata) | yes | no | — | — |
| `ReplyTo` | `reply_to` | `*string` | no | no | — | The ID of the message to reply to - false_11111111111@c.us_AAAAAAAAAAAAAAAAAAAA |
| `Session` | `session` | `string` | yes | no | `"default"` | — |
| `Text` | `text` | `string` | yes | no | `"Check this out! https://github.com/"` | The text to send. MUST include the URL provided in preview.url |

<!-- OpenAPI schema: MessageLinkPreviewRequest -->
<a id="type-messagelinkpreviewrequest"></a>
### MessageLinkPreviewRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ChatID` | `chatId` | `string` | yes | no | — | — |
| `ID` | `id` | `*string` | no | no | — | Pre-generated message id |
| `Session` | `session` | `string` | yes | no | `"default"` | — |
| `Title` | `title` | `string` | yes | no | — | — |
| `URL` | `url` | `string` | yes | no | — | — |

<!-- OpenAPI schema: MessageLocationRequest -->
<a id="type-messagelocationrequest"></a>
### MessageLocationRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ChatID` | `chatId` | `string` | yes | no | — | — |
| `ID` | `id` | `*string` | no | no | — | Pre-generated message id |
| `Latitude` | `latitude` | `float64` | yes | no | — | — |
| `Longitude` | `longitude` | `float64` | yes | no | — | — |
| `ReplyTo` | `reply_to` | `*string` | no | no | — | The ID of the message to reply to - false_11111111111@c.us_AAAAAAAAAAAAAAAAAAAA |
| `Session` | `session` | `string` | yes | no | `"default"` | — |
| `Title` | `title` | `string` | yes | no | — | — |

<!-- OpenAPI schema: MessagePoll -->
<a id="type-messagepoll"></a>
### MessagePoll

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `MultipleAnswers` | `multipleAnswers` | `map[string]any` | yes | no | `false` | — |
| `Name` | `name` | `string` | yes | no | — | — |
| `Options` | `options` | `[]string` | yes | no | — | — |

<!-- OpenAPI schema: MessagePollRequest -->
<a id="type-messagepollrequest"></a>
### MessagePollRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ChatID` | `chatId` | `string` | yes | no | — | — |
| `ID` | `id` | `*string` | no | no | — | Pre-generated message id |
| `Poll` | `poll` | [`MessagePoll`](#type-messagepoll) | yes | no | — | — |
| `ReplyTo` | `reply_to` | `*string` | no | no | — | The ID of the message to reply to - false_11111111111@c.us_AAAAAAAAAAAAAAAAAAAA |
| `Session` | `session` | `string` | yes | no | `"default"` | — |

<!-- OpenAPI schema: MessagePollVoteRequest -->
<a id="type-messagepollvoterequest"></a>
### MessagePollVoteRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ChatID` | `chatId` | `string` | yes | no | — | — |
| `PollMessageID` | `pollMessageId` | `string` | yes | no | — | The ID of the poll message. Format: {fromMe}_{chatID}_{messageId}[_{participant}] or just ID for GOWS |
| `PollServerID` | `pollServerId` | `*float64` | no | no | — | Only for Channels - server message id (if known); if omitted, API may look it up in the storage |
| `Session` | `session` | `string` | yes | no | `"default"` | — |
| `Votes` | `votes` | `[][]string` | yes | no | — | — |

<!-- OpenAPI schema: MessageReactionRequest -->
<a id="type-messagereactionrequest"></a>
### MessageReactionRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `MessageID` | `messageId` | `string` | yes | no | — | — |
| `Reaction` | `reaction` | `string` | yes | no | — | Emoji to react with. Send an empty string to remove the reaction |
| `Session` | `session` | `string` | yes | no | `"default"` | — |

<!-- OpenAPI schema: MessageReplyRequest -->
<a id="type-messagereplyrequest"></a>
### MessageReplyRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ChatID` | `chatId` | `string` | yes | no | — | — |
| `ID` | `id` | `*string` | no | no | — | Pre-generated message id |
| `LinkPreview` | `linkPreview` | `*bool` | no | no | `true` | — |
| `LinkPreviewHighQuality` | `linkPreviewHighQuality` | `*bool` | no | no | `false` | — |
| `ReplyTo` | `reply_to` | `*string` | no | no | — | The ID of the message to reply to - false_11111111111@c.us_AAAAAAAAAAAAAAAAAAAA |
| `Session` | `session` | `string` | yes | no | `"default"` | — |
| `Text` | `text` | `string` | yes | no | `"Hi there!"` | — |

<!-- OpenAPI schema: MessageStarRequest -->
<a id="type-messagestarrequest"></a>
### MessageStarRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ChatID` | `chatId` | `string` | yes | no | — | — |
| `MessageID` | `messageId` | `string` | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | `"default"` | — |
| `Star` | `star` | `bool` | yes | no | — | — |

<!-- OpenAPI schema: MessageTextRequest -->
<a id="type-messagetextrequest"></a>
### MessageTextRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ChatID` | `chatId` | `string` | yes | no | — | — |
| `ID` | `id` | `*string` | no | no | — | Pre-generated message id |
| `LinkPreview` | `linkPreview` | `*bool` | no | no | `true` | — |
| `LinkPreviewHighQuality` | `linkPreviewHighQuality` | `*bool` | no | no | `false` | — |
| `ReplyTo` | `reply_to` | `*string` | no | no | — | The ID of the message to reply to - false_11111111111@c.us_AAAAAAAAAAAAAAAAAAAA |
| `Session` | `session` | `string` | yes | no | `"default"` | — |
| `Text` | `text` | `string` | yes | no | `"Hi there!"` | — |

<!-- OpenAPI schema: MessageVideoRequest -->
<a id="type-messagevideorequest"></a>
### MessageVideoRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `AsNote` | `asNote` | `*bool` | no | no | — | Send as video note (aka instant or round video). |
| `Caption` | `caption` | `*string` | no | no | `"Just watch at this!"` | — |
| `ChatID` | `chatId` | `string` | yes | no | — | — |
| `Convert` | `convert` | `bool` | yes | no | — | Convert the input file to the required format using ffmpeg before sending |
| `File` | `file` | [`JSONUnion`](#type-jsonunion) | yes | no | — | One of: VideoRemoteFile, VideoBinaryFile. |
| `ReplyTo` | `reply_to` | `*string` | no | no | — | The ID of the message to reply to - false_11111111111@c.us_AAAAAAAAAAAAAAAAAAAA |
| `Session` | `session` | `string` | yes | no | `"default"` | — |

<!-- OpenAPI schema: MessageVoiceRequest -->
<a id="type-messagevoicerequest"></a>
### MessageVoiceRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ChatID` | `chatId` | `string` | yes | no | — | — |
| `Convert` | `convert` | `bool` | yes | no | — | Convert the input file to the required format using ffmpeg before sending |
| `File` | `file` | [`JSONUnion`](#type-jsonunion) | yes | no | — | One of: VoiceRemoteFile, VoiceBinaryFile. |
| `ReplyTo` | `reply_to` | `*string` | no | no | — | The ID of the message to reply to - false_11111111111@c.us_AAAAAAAAAAAAAAAAAAAA |
| `Session` | `session` | `string` | yes | no | `"default"` | — |

<!-- OpenAPI schema: MyProfile -->
<a id="type-myprofile"></a>
### MyProfile

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ID` | `id` | `string` | yes | no | — | — |
| `Name` | `name` | `string` | yes | no | — | — |
| `Picture` | `picture` | `*string` | yes | yes | — | — |

<!-- OpenAPI schema: NewMessageIDResponse -->
<a id="type-newmessageidresponse"></a>
### NewMessageIDResponse

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ID` | `id` | `string` | yes | no | — | Pre-generated message id |

<!-- OpenAPI schema: NowebConfig -->
<a id="type-nowebconfig"></a>
### NowebConfig

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `MarkOnline` | `markOnline` | `bool` | yes | no | `true` | Mark the session as online when it connects to the server. |
| `Store` | `store` | [`*NowebStoreConfig`](#type-nowebstoreconfig) | no | no | — | — |

<!-- OpenAPI schema: NowebStoreConfig -->
<a id="type-nowebstoreconfig"></a>
### NowebStoreConfig

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Enabled` | `enabled` | `bool` | yes | no | `false` | Enable or disable the store for contacts, chats, and messages. |
| `FullSync` | `fullSync` | `bool` | yes | no | `false` | Enable full sync on session initialization (when scanning QR code). Full sync will download all contacts, chats, and messages from the phone. If disabled, only messages early than 90 days will be downloaded and some contacts may be missing. |

<!-- OpenAPI schema: OverviewBodyRequest -->
<a id="type-overviewbodyrequest"></a>
### OverviewBodyRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Filter` | `filter` | [`*OverviewFilter`](#type-overviewfilter) | no | no | — | — |
| `Pagination` | `pagination` | [`GetChatsOverviewParams`](#type-getchatsoverviewparams) | yes | no | — | — |

<!-- OpenAPI schema: OverviewFilter -->
<a id="type-overviewfilter"></a>
### OverviewFilter

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `IDs` | `ids` | `*[]string` | no | no | — | Filter by chat ids |

<!-- OpenAPI schema: Participant -->
<a id="type-participant"></a>
### Participant

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ID` | `id` | `string` | yes | no | — | — |

<!-- OpenAPI schema: ParticipantsRequest -->
<a id="type-participantsrequest"></a>
### ParticipantsRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Participants` | `participants` | [`[]Participant`](#type-participant) | yes | no | — | — |

<!-- OpenAPI schema: PasskeyAllowedCredential -->
<a id="type-passkeyallowedcredential"></a>
### PasskeyAllowedCredential

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ID` | `id` | `string` | yes | no | — | Base64url-encoded credential ID. |
| `Transports` | `transports` | `*[]string` | no | no | — | Authenticator transports the credential supports. |
| `Type` | `type` | `string` | yes | no | — | Always "public-key". |

<!-- OpenAPI schema: PasskeyAssertionRequest -->
<a id="type-passkeyassertionrequest"></a>
### PasskeyAssertionRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ID` | `id` | `string` | yes | no | — | Credential ID, as returned by navigator.credentials.get().toJSON(). |
| `RawID` | `rawId` | `string` | yes | no | — | Base64url-encoded raw credential ID. |
| `Response` | `response` | [`PasskeyAssertionResponseData`](#type-passkeyassertionresponsedata) | yes | no | — | — |
| `Type` | `type` | `string` | yes | no | — | Always "public-key". |

<!-- OpenAPI schema: PasskeyAssertionResponseData -->
<a id="type-passkeyassertionresponsedata"></a>
### PasskeyAssertionResponseData

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `AuthenticatorData` | `authenticatorData` | `string` | yes | no | — | Base64url-encoded authenticatorData from the authenticator. |
| `ClientDataJSON` | `clientDataJSON` | `string` | yes | no | — | Base64url-encoded clientDataJSON from the authenticator. |
| `Signature` | `signature` | `string` | yes | no | — | Base64url-encoded signature from the authenticator. |
| `UserHandle` | `userHandle` | `*string` | no | no | — | Base64url-encoded user handle, if returned by the authenticator. |

<!-- OpenAPI schema: PasskeyChallenge -->
<a id="type-passkeychallenge"></a>
### PasskeyChallenge

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `AllowCredentials` | `allowCredentials` | [`[]PasskeyAllowedCredential`](#type-passkeyallowedcredential) | yes | no | — | — |
| `Challenge` | `challenge` | `string` | yes | no | — | Base64url-encoded challenge to sign. |
| `Extensions` | `extensions` | `*map[string]any` | no | no | — | WebAuthn extensions requested by WhatsApp. |
| `RpID` | `rpId` | `string` | yes | no | — | Relying party ID. |
| `Timeout` | `timeout` | `float64` | yes | no | — | How long the challenge is valid for, in milliseconds. |
| `UserVerification` | `userVerification` | `string` | yes | no | — | — |

<!-- OpenAPI schema: PasskeyConfirmationResponse -->
<a id="type-passkeyconfirmationresponse"></a>
### PasskeyConfirmationResponse

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Code` | `code` | `string` | yes | no | — | The code the user must verify against the one shown on their phone. |

<!-- OpenAPI schema: PinMessageRequest -->
<a id="type-pinmessagerequest"></a>
### PinMessageRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Duration` | `duration` | `float64` | yes | no | — | Duration in seconds. 24 hours (86400), 7 days (604800), 30 days (2592000) |

<!-- OpenAPI schema: PingResponse -->
<a id="type-pingresponse"></a>
### PingResponse

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Message` | `message` | `string` | yes | no | `"pong"` | — |

<!-- OpenAPI schema: PollVote -->
<a id="type-pollvote"></a>
### PollVote

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `From` | `from` | `string` | yes | no | — | — |
| `FromMe` | `fromMe` | `bool` | yes | no | — | — |
| `ID` | `id` | `string` | yes | no | — | Message ID |
| `Participant` | `participant` | `*string` | no | no | — | — |
| `SelectedOptions` | `selectedOptions` | `[]string` | yes | no | — | Option that user has selected |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Timestamp, ms |
| `To` | `to` | `string` | yes | no | — | — |

<!-- OpenAPI schema: PollVotePayload -->
<a id="type-pollvotepayload"></a>
### PollVotePayload

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Data` | `_data` | `*map[string]any` | no | no | — | — |
| `Poll` | `poll` | [`MessageDestination`](#type-messagedestination) | yes | no | — | — |
| `Vote` | `vote` | [`PollVote`](#type-pollvote) | yes | no | — | — |

<!-- OpenAPI schema: ProfileNameRequest -->
<a id="type-profilenamerequest"></a>
### ProfileNameRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Name` | `name` | `string` | yes | no | — | — |

<!-- OpenAPI schema: ProfilePictureRequest -->
<a id="type-profilepicturerequest"></a>
### ProfilePictureRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `File` | `file` | [`JSONUnion`](#type-jsonunion) | yes | no | — | One of: RemoteFile, BinaryFile. |

<!-- OpenAPI schema: ProfileStatusRequest -->
<a id="type-profilestatusrequest"></a>
### ProfileStatusRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Status` | `status` | `string` | yes | no | — | — |

<!-- OpenAPI schema: ProxyConfig -->
<a id="type-proxyconfig"></a>
### ProxyConfig

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Password` | `password` | `*string` | no | no | — | — |
| `Server` | `server` | `string` | yes | no | — | — |
| `Username` | `username` | `*string` | no | no | — | — |

<!-- OpenAPI schema: QRCodeValue -->
<a id="type-qrcodevalue"></a>
### QRCodeValue

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Value` | `value` | `string` | yes | no | — | — |

<!-- OpenAPI schema: ReadChatMessagesResponse -->
<a id="type-readchatmessagesresponse"></a>
### ReadChatMessagesResponse

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `IDs` | `ids` | `*[]string` | no | no | — | Messages IDs that have been read |

<!-- OpenAPI schema: RejectCallRequest -->
<a id="type-rejectcallrequest"></a>
### RejectCallRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `From` | `from` | `string` | yes | no | — | — |
| `ID` | `id` | `string` | yes | no | — | Call ID |

<!-- OpenAPI schema: RemoteFile -->
<a id="type-remotefile"></a>
### RemoteFile

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Filename` | `filename` | `*string` | no | no | — | Document file name. Value can be null |
| `Mimetype` | `mimetype` | `string` | yes | no | — | MIME type of the attachment. |
| `URL` | `url` | `string` | yes | no | — | — |

<!-- OpenAPI schema: ReplyToMessage -->
<a id="type-replytomessage"></a>
### ReplyToMessage

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Data` | `_data` | `*map[string]any` | no | no | — | Raw data from reply's message |
| `Body` | `body` | `*string` | no | no | — | — |
| `HasMedia` | `hasMedia` | `bool` | yes | no | — | Indicates if the message has media available for download |
| `ID` | `id` | `string` | yes | no | — | Message ID |
| `Media` | `media` | [`*WAMedia`](#type-wamedia) | no | no | — | Media object for the message if any and downloaded |
| `Participant` | `participant` | `*string` | no | no | — | — |

<!-- OpenAPI schema: RequestCodeRequest -->
<a id="type-requestcoderequest"></a>
### RequestCodeRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Method` | `method` | `*string` | no | no | — | How would you like to receive the one time code for registration? \|sms\|voice. Leave empty for Web pairing. |
| `PhoneNumber` | `phoneNumber` | `string` | yes | no | — | Mobile phone number in international format |

<!-- OpenAPI schema: Result -->
<a id="type-result"></a>
### Result

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Success` | `success` | `bool` | yes | no | `true` | — |

<!-- OpenAPI schema: RetriesConfiguration -->
<a id="type-retriesconfiguration"></a>
### RetriesConfiguration

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Attempts` | `attempts` | `*float64` | no | no | — | — |
| `DelaySeconds` | `delaySeconds` | `*float64` | no | no | — | — |
| `Policy` | `policy` | [`*RetriesConfigurationPolicy`](#type-retriesconfigurationpolicy) | no | no | — | — |

<!-- OpenAPI schema: Row -->
<a id="type-row"></a>
### Row

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Description` | `description` | `*string` | no | no | — | — |
| `RowID` | `rowId` | `string` | yes | no | — | — |
| `Title` | `title` | `string` | yes | no | — | — |

<!-- OpenAPI schema: S3MediaData -->
<a id="type-s3mediadata"></a>
### S3MediaData

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Bucket` | `Bucket` | `string` | yes | no | — | The name of the S3 bucket |
| `Key` | `Key` | `string` | yes | no | — | The key of the object in the S3 bucket |

<!-- OpenAPI schema: ScopedApiKeyRequest -->
<a id="type-scopedapikeyrequest"></a>
### ScopedAPIKeyRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Session` | `session` | `string` | yes | no | — | — |

<!-- OpenAPI schema: Section -->
<a id="type-section"></a>
### Section

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Rows` | `rows` | [`[]Row`](#type-row) | yes | no | — | — |
| `Title` | `title` | `string` | yes | no | — | — |

<!-- OpenAPI schema: SendButtonsRequest -->
<a id="type-sendbuttonsrequest"></a>
### SendButtonsRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Body` | `body` | `string` | yes | no | — | — |
| `Buttons` | `buttons` | [`[]Button`](#type-button) | yes | no | — | — |
| `ChatID` | `chatId` | `string` | yes | no | — | — |
| `Footer` | `footer` | `string` | yes | no | — | — |
| `Header` | `header` | `string` | yes | no | — | — |
| `HeaderImage` | `headerImage` | [`*JSONUnion`](#type-jsonunion) | no | no | — | One of: RemoteFile, BinaryFile. |
| `Session` | `session` | `string` | yes | no | `"default"` | — |

<!-- OpenAPI schema: SendListMessage -->
<a id="type-sendlistmessage"></a>
### SendListMessage

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Button` | `button` | `string` | yes | no | — | — |
| `Description` | `description` | `*string` | no | no | — | — |
| `Footer` | `footer` | `*string` | no | no | — | — |
| `Sections` | `sections` | [`[]Section`](#type-section) | yes | no | — | — |
| `Title` | `title` | `string` | yes | no | — | — |

<!-- OpenAPI schema: SendListRequest -->
<a id="type-sendlistrequest"></a>
### SendListRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ChatID` | `chatId` | `string` | yes | no | — | — |
| `Message` | `message` | [`SendListMessage`](#type-sendlistmessage) | yes | no | — | — |
| `ReplyTo` | `reply_to` | `*string` | no | no | — | The ID of the message to reply to - false_11111111111@c.us_AAAAAAAAAAAAAAAAAAAA |
| `Session` | `session` | `string` | yes | no | `"default"` | — |

<!-- OpenAPI schema: SendSeenRequest -->
<a id="type-sendseenrequest"></a>
### SendSeenRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ChatID` | `chatId` | `string` | yes | no | — | — |
| `MessageID` | `messageId` | `*string` | no | no | — | — |
| `MessageIDs` | `messageIds` | `*[]string` | no | no | — | — |
| `Participant` | `participant` | `*string` | no | no | — | NOWEB engine only - the ID of the user that sent the message (undefined for individual chats) |
| `Session` | `session` | `string` | yes | no | `"default"` | — |

<!-- OpenAPI schema: ServerStatusResponse -->
<a id="type-serverstatusresponse"></a>
### ServerStatusResponse

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `StartTimestamp` | `startTimestamp` | `float64` | yes | no | — | The timestamp when the server started (milliseconds). |
| `Uptime` | `uptime` | `float64` | yes | no | — | The uptime of the server in milliseconds. |
| `Worker` | `worker` | [`WorkerInfo`](#type-workerinfo) | yes | no | — | — |

<!-- OpenAPI schema: SessionActionsDTO -->
<a id="type-sessionactionsdto"></a>
### SessionActionsDTO

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `App` | `app` | `*bool` | no | no | — | Manage apps |
| `Control` | `control` | `*bool` | no | no | — | Session lifecycle: start, stop, restart, logout, authenticate |
| `Delete` | `delete` | `*bool` | no | no | — | Delete the session |
| `Read` | `read` | `*bool` | no | no | — | Read session data (messages, contacts, chats, groups, etc.) |
| `Send` | `send` | `*bool` | no | no | — | Send messages and manage session entities (groups, labels, channels, contacts, profile) |
| `Setting` | `setting` | `*bool` | no | no | — | Session config: update session settings |

<!-- OpenAPI schema: SessionConfig -->
<a id="type-sessionconfig"></a>
### SessionConfig

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Client` | `client` | [`*ClientSessionConfig`](#type-clientsessionconfig) | no | no | — | How connected session renders in device - in format 'Browser (Device)' - Firefox (MacOS) |
| `Debug` | `debug` | `*bool` | no | no | `false` | — |
| `Gows` | `gows` | [`*GowsConfig`](#type-gowsconfig) | no | no | — | — |
| `Ignore` | `ignore` | [`*IgnoreConfig`](#type-ignoreconfig) | no | no | — | Ignore some events related to specific chats |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. You'll get 'metadata' in all webhooks. |
| `Noweb` | `noweb` | [`*NowebConfig`](#type-nowebconfig) | no | no | — | — |
| `Proxy` | `proxy` | [`*ProxyConfig`](#type-proxyconfig) | no | no | — | — |
| `Webhooks` | `webhooks` | [`*[]WebhookConfig`](#type-webhookconfig) | no | no | — | — |
| `Webjs` | `webjs` | [`*WebjsConfig`](#type-webjsconfig) | no | no | — | WebJS-specific settings. |

<!-- OpenAPI schema: SessionCreateRequest -->
<a id="type-sessioncreaterequest"></a>
### SessionCreateRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Apps` | `apps` | [`*[]App`](#type-app) | no | yes | — | Apps to be synchronized for this session. |
| `Config` | `config` | [`*SessionConfig`](#type-sessionconfig) | no | no | — | — |
| `Name` | `name` | `*string` | no | no | — | Session name (id) |
| `Start` | `start` | `*bool` | no | no | `true` | Start session after creation |

<!-- OpenAPI schema: SessionDTO -->
<a id="type-sessiondto"></a>
### SessionDTO

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Config` | `config` | [`*SessionConfig`](#type-sessionconfig) | no | no | — | — |
| `Name` | `name` | `string` | yes | no | — | Session name (id) |
| `Status` | `status` | [`SessionDTOStatus`](#type-sessiondtostatus) | yes | no | — | — |

<!-- OpenAPI schema: SessionInfo -->
<a id="type-sessioninfo"></a>
### SessionInfo

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Apps` | `apps` | [`*[]App`](#type-app) | no | yes | — | Apps configured for the session. |
| `AssignedWorker` | `assignedWorker` | `*string` | no | no | — | — |
| `Config` | `config` | [`*SessionConfig`](#type-sessionconfig) | no | no | — | — |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Name` | `name` | `string` | yes | no | — | Session name (id) |
| `Presence` | `presence` | `map[string]any` | yes | no | — | — |
| `Status` | `status` | [`SessionInfoStatus`](#type-sessioninfostatus) | yes | no | — | — |
| `Timestamps` | `timestamps` | [`SessionInfoTimestamps`](#type-sessioninfotimestamps) | yes | no | — | — |

<a id="type-sessioninfotimestamps"></a>
### SessionInfoTimestamps

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Activity` | `activity` | `*float64` | no | yes | — | — |

<!-- OpenAPI schema: SessionLogoutDeprecatedRequest -->
<a id="type-sessionlogoutdeprecatedrequest"></a>
### SessionLogoutDeprecatedRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Name` | `name` | `string` | yes | no | — | Session name (id) |

<!-- OpenAPI schema: SessionStartDeprecatedRequest -->
<a id="type-sessionstartdeprecatedrequest"></a>
### SessionStartDeprecatedRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Config` | `config` | [`*SessionConfig`](#type-sessionconfig) | no | no | — | — |
| `Name` | `name` | `string` | yes | no | — | Session name (id) |

<!-- OpenAPI schema: SessionStatusPoint -->
<a id="type-sessionstatuspoint"></a>
### SessionStatusPoint

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Status` | `status` | [`SessionStatusPointStatus`](#type-sessionstatuspointstatus) | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | — |

<!-- OpenAPI schema: SessionStopDeprecatedRequest -->
<a id="type-sessionstopdeprecatedrequest"></a>
### SessionStopDeprecatedRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Logout` | `logout` | `*bool` | no | no | `false` | Stop and logout from the session. |
| `Name` | `name` | `string` | yes | no | — | Session name (id) |

<!-- OpenAPI schema: SessionUpdateRequest -->
<a id="type-sessionupdaterequest"></a>
### SessionUpdateRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Apps` | `apps` | [`*[]App`](#type-app) | no | yes | — | Apps to be synchronized for this session. |
| `Config` | `config` | [`*SessionConfig`](#type-sessionconfig) | no | no | — | — |

<!-- OpenAPI schema: SetLabelsRequest -->
<a id="type-setlabelsrequest"></a>
### SetLabelsRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Labels` | `labels` | [`[]LabelID`](#type-labelid) | yes | no | — | — |

<!-- OpenAPI schema: SettingsSecurityChangeInfo -->
<a id="type-settingssecuritychangeinfo"></a>
### SettingsSecurityChangeInfo

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `AdminsOnly` | `adminsOnly` | `bool` | yes | no | `true` | — |

<!-- OpenAPI schema: StopRequest -->
<a id="type-stoprequest"></a>
### StopRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Force` | `force` | `*bool` | no | no | `false` | By default, it gracefully stops the server, but you can force it to terminate immediately. |

<!-- OpenAPI schema: StopResponse -->
<a id="type-stopresponse"></a>
### StopResponse

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Stopping` | `stopping` | `bool` | yes | no | `true` | Always 'true' if the server is stopping. |

<!-- OpenAPI schema: SubjectRequest -->
<a id="type-subjectrequest"></a>
### SubjectRequest

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Subject` | `subject` | `string` | yes | no | — | — |

<!-- OpenAPI schema: TextStatus -->
<a id="type-textstatus"></a>
### TextStatus

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `BackgroundColor` | `backgroundColor` | `string` | yes | no | `"#38b42f"` | — |
| `Contacts` | `contacts` | `*[]string` | no | no | — | Contact list to send the status to. |
| `Font` | `font` | `float64` | yes | no | `0` | — |
| `ID` | `id` | `*string` | no | no | — | Pre-generated status message id |
| `LinkPreview` | `linkPreview` | `*bool` | no | no | `true` | — |
| `LinkPreviewHighQuality` | `linkPreviewHighQuality` | `*bool` | no | no | `false` | — |
| `Text` | `text` | `string` | yes | no | `"Have a look! https://github.com/"` | — |

<!-- OpenAPI schema: VCardContact -->
<a id="type-vcardcontact"></a>
### VCardContact

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Vcard` | `vcard` | `string` | yes | no | — | The vcard string |

<!-- OpenAPI schema: VideoBinaryFile -->
<a id="type-videobinaryfile"></a>
### VideoBinaryFile

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Data` | `data` | `string` | yes | no | — | Base64-encoded data of the file |
| `Filename` | `filename` | `map[string]any` | yes | no | `"video.mp4"` | Document file name. Optional |
| `Mimetype` | `mimetype` | `map[string]any` | yes | no | `"video/mp4"` | MIME type of the attachment. |

<!-- OpenAPI schema: VideoFileDTO -->
<a id="type-videofiledto"></a>
### VideoFileDTO

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Data` | `data` | `*string` | no | no | — | Base64 content of the file |
| `URL` | `url` | `*string` | no | no | — | The URL for the video file |

<!-- OpenAPI schema: VideoRemoteFile -->
<a id="type-videoremotefile"></a>
### VideoRemoteFile

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Filename` | `filename` | `map[string]any` | yes | no | `"video.mp4"` | Document file name. Optional |
| `Mimetype` | `mimetype` | `map[string]any` | yes | no | `"video/mp4"` | MIME type of the attachment. |
| `URL` | `url` | `string` | yes | no | — | — |

<!-- OpenAPI schema: VideoStatus -->
<a id="type-videostatus"></a>
### VideoStatus

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Caption` | `caption` | `*string` | no | no | — | — |
| `Contacts` | `contacts` | `*[]string` | no | no | — | Contact list to send the status to. |
| `Convert` | `convert` | `bool` | yes | no | — | Convert the input file to the required format using ffmpeg before sending |
| `File` | `file` | [`JSONUnion`](#type-jsonunion) | yes | no | — | One of: VideoRemoteFile, VideoBinaryFile. |
| `ID` | `id` | `*string` | no | no | — | Pre-generated status message id |

<!-- OpenAPI schema: VoiceBinaryFile -->
<a id="type-voicebinaryfile"></a>
### VoiceBinaryFile

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Data` | `data` | `string` | yes | no | — | Base64-encoded data of the file |
| `Filename` | `filename` | `map[string]any` | yes | no | `"voice-message.mp3"` | Document file name. Optional |
| `Mimetype` | `mimetype` | `map[string]any` | yes | no | `"audio/ogg; codecs=opus"` | MIME type of the attachment. |

<!-- OpenAPI schema: VoiceFileDTO -->
<a id="type-voicefiledto"></a>
### VoiceFileDTO

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Data` | `data` | `*string` | no | no | — | Base64 content of the file |
| `URL` | `url` | `*string` | no | no | — | The URL for the voice file |

<!-- OpenAPI schema: VoiceRemoteFile -->
<a id="type-voiceremotefile"></a>
### VoiceRemoteFile

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Mimetype` | `mimetype` | `map[string]any` | yes | no | `"audio/ogg; codecs=opus"` | MIME type of the attachment. |
| `URL` | `url` | `string` | yes | no | — | — |

<!-- OpenAPI schema: VoiceStatus -->
<a id="type-voicestatus"></a>
### VoiceStatus

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `BackgroundColor` | `backgroundColor` | `string` | yes | no | `"#38b42f"` | — |
| `Contacts` | `contacts` | `*[]string` | no | no | — | Contact list to send the status to. |
| `Convert` | `convert` | `bool` | yes | no | — | Convert the input file to the required format using ffmpeg before sending |
| `File` | `file` | [`JSONUnion`](#type-jsonunion) | yes | no | — | One of: VoiceRemoteFile, VoiceBinaryFile. |
| `ID` | `id` | `*string` | no | no | — | Pre-generated status message id |

<!-- OpenAPI schema: WAHAChatPresences -->
<a id="type-wahachatpresences"></a>
### WAHAChatPresences

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ID` | `id` | `string` | yes | no | — | Chat ID - either group id or contact id |
| `Presences` | `presences` | [`[]WAHAPresenceData`](#type-wahapresencedata) | yes | no | — | — |

<!-- OpenAPI schema: WAHAEnvironment -->
<a id="type-wahaenvironment"></a>
### WAHAEnvironment

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Browser` | `browser` | `string` | yes | no | — | — |
| `Engine` | `engine` | `string` | yes | no | — | — |
| `Platform` | `platform` | `string` | yes | no | — | — |
| `Tier` | `tier` | `string` | yes | no | — | — |
| `Version` | `version` | `string` | yes | no | — | — |
| `Worker` | `worker` | [`WAHAEnvironmentWorker`](#type-wahaenvironmentworker) | yes | no | — | — |

<a id="type-wahaenvironmentworker"></a>
### WAHAEnvironmentWorker

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ID` | `id` | `*string` | no | yes | — | — |

<!-- OpenAPI schema: WAHAPresenceData -->
<a id="type-wahapresencedata"></a>
### WAHAPresenceData

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `LastKnownPresence` | `lastKnownPresence` | [`WAHAPresenceDataLastKnownPresence`](#type-wahapresencedatalastknownpresence) | yes | no | — | — |
| `LastSeen` | `lastSeen` | `*float64` | no | no | — | — |
| `Participant` | `participant` | `string` | yes | no | — | Chat ID - participant or contact id |

<!-- OpenAPI schema: WAHASessionPresence -->
<a id="type-wahasessionpresence"></a>
### WAHASessionPresence

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ChatID` | `chatId` | `*string` | no | no | — | Chat ID - either group id or contact id. Required for chat-related presence statuses; omit for ONLINE/OFFLINE. |
| `Presence` | `presence` | [`WAHASessionPresencePresence`](#type-wahasessionpresencepresence) | yes | no | — | — |

<!-- OpenAPI schema: WAHAWebhookCallAccepted -->
<a id="type-wahawebhookcallaccepted"></a>
### WAHAWebhookCallAccepted

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Engine` | `engine` | [`WAHAWebhookCallAcceptedEngine`](#type-wahawebhookcallacceptedengine) | yes | no | — | — |
| `Environment` | `environment` | [`WAHAEnvironment`](#type-wahaenvironment) | yes | no | — | — |
| `Event` | `event` | [`WAHAWebhookCallAcceptedEvent`](#type-wahawebhookcallacceptedevent) | yes | no | `"call.accepted"` | The event is triggered when the call is accepted by the user. |
| `ID` | `id` | `string` | yes | no | — | Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. |
| `Payload` | `payload` | [`CallData`](#type-calldata) | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp (ms) for when the event was created. |

<!-- OpenAPI schema: WAHAWebhookCallReceived -->
<a id="type-wahawebhookcallreceived"></a>
### WAHAWebhookCallReceived

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Engine` | `engine` | [`WAHAWebhookCallReceivedEngine`](#type-wahawebhookcallreceivedengine) | yes | no | — | — |
| `Environment` | `environment` | [`WAHAEnvironment`](#type-wahaenvironment) | yes | no | — | — |
| `Event` | `event` | [`WAHAWebhookCallReceivedEvent`](#type-wahawebhookcallreceivedevent) | yes | no | `"call.received"` | The event is triggered when the call is received by the user. |
| `ID` | `id` | `string` | yes | no | — | Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. |
| `Payload` | `payload` | [`CallData`](#type-calldata) | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp (ms) for when the event was created. |

<!-- OpenAPI schema: WAHAWebhookCallRejected -->
<a id="type-wahawebhookcallrejected"></a>
### WAHAWebhookCallRejected

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Engine` | `engine` | [`WAHAWebhookCallRejectedEngine`](#type-wahawebhookcallrejectedengine) | yes | no | — | — |
| `Environment` | `environment` | [`WAHAEnvironment`](#type-wahaenvironment) | yes | no | — | — |
| `Event` | `event` | [`WAHAWebhookCallRejectedEvent`](#type-wahawebhookcallrejectedevent) | yes | no | `"call.rejected"` | The event is triggered when the call is rejected by the user. |
| `ID` | `id` | `string` | yes | no | — | Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. |
| `Payload` | `payload` | [`CallData`](#type-calldata) | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp (ms) for when the event was created. |

<!-- OpenAPI schema: WAHAWebhookChatArchive -->
<a id="type-wahawebhookchatarchive"></a>
### WAHAWebhookChatArchive

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Engine` | `engine` | [`WAHAWebhookChatArchiveEngine`](#type-wahawebhookchatarchiveengine) | yes | no | — | — |
| `Environment` | `environment` | [`WAHAEnvironment`](#type-wahaenvironment) | yes | no | — | — |
| `Event` | `event` | [`WAHAWebhookChatArchiveEvent`](#type-wahawebhookchatarchiveevent) | yes | no | `"chat.archive"` | The event is triggered when the chat is archived or unarchived |
| `ID` | `id` | `string` | yes | no | — | Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. |
| `Payload` | `payload` | [`ChatArchiveEvent`](#type-chatarchiveevent) | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp (ms) for when the event was created. |

<!-- OpenAPI schema: WAHAWebhookEngineEvent -->
<a id="type-wahawebhookengineevent"></a>
### WAHAWebhookEngineEvent

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Engine` | `engine` | [`WAHAWebhookEngineEventEngine`](#type-wahawebhookengineeventengine) | yes | no | — | — |
| `Environment` | `environment` | [`WAHAEnvironment`](#type-wahaenvironment) | yes | no | — | — |
| `Event` | `event` | [`WAHAWebhookEngineEventEvent`](#type-wahawebhookengineeventevent) | yes | no | `"engine.event"` | Internal engine event. |
| `ID` | `id` | `string` | yes | no | — | Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. |
| `Payload` | `payload` | [`EnginePayload`](#type-enginepayload) | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp (ms) for when the event was created. |

<!-- OpenAPI schema: WAHAWebhookEventResponse -->
<a id="type-wahawebhookeventresponse"></a>
### WAHAWebhookEventResponse

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Engine` | `engine` | [`WAHAWebhookEventResponseEngine`](#type-wahawebhookeventresponseengine) | yes | no | — | — |
| `Environment` | `environment` | [`WAHAEnvironment`](#type-wahaenvironment) | yes | no | — | — |
| `Event` | `event` | [`WAHAWebhookEventResponseEvent`](#type-wahawebhookeventresponseevent) | yes | no | `"event.response"` | The event is triggered when the event response is received. |
| `ID` | `id` | `string` | yes | no | — | Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. |
| `Payload` | `payload` | [`EventResponsePayload`](#type-eventresponsepayload) | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp (ms) for when the event was created. |

<!-- OpenAPI schema: WAHAWebhookEventResponseFailed -->
<a id="type-wahawebhookeventresponsefailed"></a>
### WAHAWebhookEventResponseFailed

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Engine` | `engine` | [`WAHAWebhookEventResponseFailedEngine`](#type-wahawebhookeventresponsefailedengine) | yes | no | — | — |
| `Environment` | `environment` | [`WAHAEnvironment`](#type-wahaenvironment) | yes | no | — | — |
| `Event` | `event` | [`WAHAWebhookEventResponseFailedEvent`](#type-wahawebhookeventresponsefailedevent) | yes | no | `"event.response.failed"` | The event is triggered when the event response is failed to decrypt. |
| `ID` | `id` | `string` | yes | no | — | Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. |
| `Payload` | `payload` | [`EventResponsePayload`](#type-eventresponsepayload) | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp (ms) for when the event was created. |

<!-- OpenAPI schema: WAHAWebhookGroupJoin -->
<a id="type-wahawebhookgroupjoin"></a>
### WAHAWebhookGroupJoin

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Engine` | `engine` | [`WAHAWebhookGroupJoinEngine`](#type-wahawebhookgroupjoinengine) | yes | no | — | — |
| `Environment` | `environment` | [`WAHAEnvironment`](#type-wahaenvironment) | yes | no | — | — |
| `Event` | `event` | [`WAHAWebhookGroupJoinEvent`](#type-wahawebhookgroupjoinevent) | yes | no | `"group.join"` | Some one join a group. |
| `ID` | `id` | `string` | yes | no | — | Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. |
| `Payload` | `payload` | `map[string]any` | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp (ms) for when the event was created. |

<!-- OpenAPI schema: WAHAWebhookGroupLeave -->
<a id="type-wahawebhookgroupleave"></a>
### WAHAWebhookGroupLeave

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Engine` | `engine` | [`WAHAWebhookGroupLeaveEngine`](#type-wahawebhookgroupleaveengine) | yes | no | — | — |
| `Environment` | `environment` | [`WAHAEnvironment`](#type-wahaenvironment) | yes | no | — | — |
| `Event` | `event` | [`WAHAWebhookGroupLeaveEvent`](#type-wahawebhookgroupleaveevent) | yes | no | `"group.leave"` | Some one left a group. |
| `ID` | `id` | `string` | yes | no | — | Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. |
| `Payload` | `payload` | `map[string]any` | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp (ms) for when the event was created. |

<!-- OpenAPI schema: WAHAWebhookLabelChatAdded -->
<a id="type-wahawebhooklabelchatadded"></a>
### WAHAWebhookLabelChatAdded

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Engine` | `engine` | [`WAHAWebhookLabelChatAddedEngine`](#type-wahawebhooklabelchataddedengine) | yes | no | — | — |
| `Environment` | `environment` | [`WAHAEnvironment`](#type-wahaenvironment) | yes | no | — | — |
| `Event` | `event` | [`WAHAWebhookLabelChatAddedEvent`](#type-wahawebhooklabelchataddedevent) | yes | no | `"label.chat.added"` | The event is triggered when a label is added to a chat |
| `ID` | `id` | `string` | yes | no | — | Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. |
| `Payload` | `payload` | [`LabelChatAssociation`](#type-labelchatassociation) | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp (ms) for when the event was created. |

<!-- OpenAPI schema: WAHAWebhookLabelChatDeleted -->
<a id="type-wahawebhooklabelchatdeleted"></a>
### WAHAWebhookLabelChatDeleted

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Engine` | `engine` | [`WAHAWebhookLabelChatDeletedEngine`](#type-wahawebhooklabelchatdeletedengine) | yes | no | — | — |
| `Environment` | `environment` | [`WAHAEnvironment`](#type-wahaenvironment) | yes | no | — | — |
| `Event` | `event` | [`WAHAWebhookLabelChatDeletedEvent`](#type-wahawebhooklabelchatdeletedevent) | yes | no | `"label.chat.deleted"` | The event is triggered when a label is deleted from a chat |
| `ID` | `id` | `string` | yes | no | — | Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. |
| `Payload` | `payload` | [`LabelChatAssociation`](#type-labelchatassociation) | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp (ms) for when the event was created. |

<!-- OpenAPI schema: WAHAWebhookLabelDeleted -->
<a id="type-wahawebhooklabeldeleted"></a>
### WAHAWebhookLabelDeleted

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Engine` | `engine` | [`WAHAWebhookLabelDeletedEngine`](#type-wahawebhooklabeldeletedengine) | yes | no | — | — |
| `Environment` | `environment` | [`WAHAEnvironment`](#type-wahaenvironment) | yes | no | — | — |
| `Event` | `event` | [`WAHAWebhookLabelDeletedEvent`](#type-wahawebhooklabeldeletedevent) | yes | no | `"label.deleted"` | The event is triggered when a label is deleted |
| `ID` | `id` | `string` | yes | no | — | Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. |
| `Payload` | `payload` | [`Label`](#type-label) | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp (ms) for when the event was created. |

<!-- OpenAPI schema: WAHAWebhookLabelUpsert -->
<a id="type-wahawebhooklabelupsert"></a>
### WAHAWebhookLabelUpsert

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Engine` | `engine` | [`WAHAWebhookLabelUpsertEngine`](#type-wahawebhooklabelupsertengine) | yes | no | — | — |
| `Environment` | `environment` | [`WAHAEnvironment`](#type-wahaenvironment) | yes | no | — | — |
| `Event` | `event` | [`WAHAWebhookLabelUpsertEvent`](#type-wahawebhooklabelupsertevent) | yes | no | `"label.upsert"` | The event is triggered when a label is created or updated |
| `ID` | `id` | `string` | yes | no | — | Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. |
| `Payload` | `payload` | [`Label`](#type-label) | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp (ms) for when the event was created. |

<!-- OpenAPI schema: WAHAWebhookMessage -->
<a id="type-wahawebhookmessage"></a>
### WAHAWebhookMessage

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Engine` | `engine` | [`WAHAWebhookMessageEngine`](#type-wahawebhookmessageengine) | yes | no | — | — |
| `Environment` | `environment` | [`WAHAEnvironment`](#type-wahaenvironment) | yes | no | — | — |
| `Event` | `event` | [`WAHAWebhookMessageEvent`](#type-wahawebhookmessageevent) | yes | no | `"message"` | Incoming message. |
| `ID` | `id` | `string` | yes | no | — | Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. |
| `Payload` | `payload` | [`WAMessage`](#type-wamessage) | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp (ms) for when the event was created. |

<!-- OpenAPI schema: WAHAWebhookMessageAck -->
<a id="type-wahawebhookmessageack"></a>
### WAHAWebhookMessageAck

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Engine` | `engine` | [`WAHAWebhookMessageAckEngine`](#type-wahawebhookmessageackengine) | yes | no | — | — |
| `Environment` | `environment` | [`WAHAEnvironment`](#type-wahaenvironment) | yes | no | — | — |
| `Event` | `event` | [`WAHAWebhookMessageAckEvent`](#type-wahawebhookmessageackevent) | yes | no | `"message.ack"` | Receive events when server or recipient gets the message, read or played it (contacts only). |
| `ID` | `id` | `string` | yes | no | — | Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. |
| `Payload` | `payload` | [`WAMessageAckBody`](#type-wamessageackbody) | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp (ms) for when the event was created. |

<!-- OpenAPI schema: WAHAWebhookMessageAckGroup -->
<a id="type-wahawebhookmessageackgroup"></a>
### WAHAWebhookMessageAckGroup

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Engine` | `engine` | [`WAHAWebhookMessageAckGroupEngine`](#type-wahawebhookmessageackgroupengine) | yes | no | — | — |
| `Environment` | `environment` | [`WAHAEnvironment`](#type-wahaenvironment) | yes | no | — | — |
| `Event` | `event` | [`WAHAWebhookMessageAckGroupEvent`](#type-wahawebhookmessageackgroupevent) | yes | no | `"message.ack.group"` | Receive events when participants in a group read or play messages. |
| `ID` | `id` | `string` | yes | no | — | Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. |
| `Payload` | `payload` | [`WAMessageAckBody`](#type-wamessageackbody) | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp (ms) for when the event was created. |

<!-- OpenAPI schema: WAHAWebhookMessageAny -->
<a id="type-wahawebhookmessageany"></a>
### WAHAWebhookMessageAny

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Engine` | `engine` | [`WAHAWebhookMessageAnyEngine`](#type-wahawebhookmessageanyengine) | yes | no | — | — |
| `Environment` | `environment` | [`WAHAEnvironment`](#type-wahaenvironment) | yes | no | — | — |
| `Event` | `event` | [`WAHAWebhookMessageAnyEvent`](#type-wahawebhookmessageanyevent) | yes | no | `"message.any"` | Fired on all message creations, including your own. |
| `ID` | `id` | `string` | yes | no | — | Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. |
| `Payload` | `payload` | [`WAMessage`](#type-wamessage) | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp (ms) for when the event was created. |

<!-- OpenAPI schema: WAHAWebhookMessageEdited -->
<a id="type-wahawebhookmessageedited"></a>
### WAHAWebhookMessageEdited

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Engine` | `engine` | [`WAHAWebhookMessageEditedEngine`](#type-wahawebhookmessageeditedengine) | yes | no | — | — |
| `Environment` | `environment` | [`WAHAEnvironment`](#type-wahaenvironment) | yes | no | — | — |
| `Event` | `event` | [`WAHAWebhookMessageEditedEvent`](#type-wahawebhookmessageeditedevent) | yes | no | `"message.edited"` | The event is triggered when a user edits a previously sent message. |
| `ID` | `id` | `string` | yes | no | — | Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. |
| `Payload` | `payload` | [`WAMessageEditedBody`](#type-wamessageeditedbody) | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp (ms) for when the event was created. |

<!-- OpenAPI schema: WAHAWebhookMessageReaction -->
<a id="type-wahawebhookmessagereaction"></a>
### WAHAWebhookMessageReaction

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Engine` | `engine` | [`WAHAWebhookMessageReactionEngine`](#type-wahawebhookmessagereactionengine) | yes | no | — | — |
| `Environment` | `environment` | [`WAHAEnvironment`](#type-wahaenvironment) | yes | no | — | — |
| `Event` | `event` | [`WAHAWebhookMessageReactionEvent`](#type-wahawebhookmessagereactionevent) | yes | no | `"message.reaction"` | The event is triggered when a user reacts or removes a reaction. |
| `ID` | `id` | `string` | yes | no | — | Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. |
| `Payload` | `payload` | [`WAMessageReaction`](#type-wamessagereaction) | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp (ms) for when the event was created. |

<!-- OpenAPI schema: WAHAWebhookMessageRevoked -->
<a id="type-wahawebhookmessagerevoked"></a>
### WAHAWebhookMessageRevoked

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Engine` | `engine` | [`WAHAWebhookMessageRevokedEngine`](#type-wahawebhookmessagerevokedengine) | yes | no | — | — |
| `Environment` | `environment` | [`WAHAEnvironment`](#type-wahaenvironment) | yes | no | — | — |
| `Event` | `event` | [`WAHAWebhookMessageRevokedEvent`](#type-wahawebhookmessagerevokedevent) | yes | no | `"message.revoked"` | The event is triggered when a user, whether it be you or any other participant, revokes a previously sent message. |
| `ID` | `id` | `string` | yes | no | — | Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. |
| `Payload` | `payload` | [`WAMessageRevokedBody`](#type-wamessagerevokedbody) | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp (ms) for when the event was created. |

<!-- OpenAPI schema: WAHAWebhookPollVote -->
<a id="type-wahawebhookpollvote"></a>
### WAHAWebhookPollVote

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Engine` | `engine` | [`WAHAWebhookPollVoteEngine`](#type-wahawebhookpollvoteengine) | yes | no | — | — |
| `Environment` | `environment` | [`WAHAEnvironment`](#type-wahaenvironment) | yes | no | — | — |
| `Event` | `event` | [`WAHAWebhookPollVoteEvent`](#type-wahawebhookpollvoteevent) | yes | no | `"poll.vote"` | With this event, you receive new votes for the poll sent. |
| `ID` | `id` | `string` | yes | no | — | Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. |
| `Payload` | `payload` | [`PollVotePayload`](#type-pollvotepayload) | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp (ms) for when the event was created. |

<!-- OpenAPI schema: WAHAWebhookPollVoteFailed -->
<a id="type-wahawebhookpollvotefailed"></a>
### WAHAWebhookPollVoteFailed

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Engine` | `engine` | [`WAHAWebhookPollVoteFailedEngine`](#type-wahawebhookpollvotefailedengine) | yes | no | — | — |
| `Environment` | `environment` | [`WAHAEnvironment`](#type-wahaenvironment) | yes | no | — | — |
| `Event` | `event` | [`WAHAWebhookPollVoteFailedEvent`](#type-wahawebhookpollvotefailedevent) | yes | no | `"poll.vote.failed"` | There may be cases when it fails to decrypt a vote from the user. Read more about how to handle such events in the documentations. |
| `ID` | `id` | `string` | yes | no | — | Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. |
| `Payload` | `payload` | [`PollVotePayload`](#type-pollvotepayload) | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp (ms) for when the event was created. |

<!-- OpenAPI schema: WAHAWebhookPresenceUpdate -->
<a id="type-wahawebhookpresenceupdate"></a>
### WAHAWebhookPresenceUpdate

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Engine` | `engine` | [`WAHAWebhookPresenceUpdateEngine`](#type-wahawebhookpresenceupdateengine) | yes | no | — | — |
| `Environment` | `environment` | [`WAHAEnvironment`](#type-wahaenvironment) | yes | no | — | — |
| `Event` | `event` | [`WAHAWebhookPresenceUpdateEvent`](#type-wahawebhookpresenceupdateevent) | yes | no | `"presence.update"` | The most recent presence information for a chat. |
| `ID` | `id` | `string` | yes | no | — | Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. |
| `Payload` | `payload` | [`WAHAChatPresences`](#type-wahachatpresences) | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp (ms) for when the event was created. |

<!-- OpenAPI schema: WAHAWebhookSessionStatus -->
<a id="type-wahawebhooksessionstatus"></a>
### WAHAWebhookSessionStatus

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Engine` | `engine` | [`WAHAWebhookSessionStatusEngine`](#type-wahawebhooksessionstatusengine) | yes | no | — | — |
| `Environment` | `environment` | [`WAHAEnvironment`](#type-wahaenvironment) | yes | no | — | — |
| `Event` | `event` | [`WAHAWebhookSessionStatusEvent`](#type-wahawebhooksessionstatusevent) | yes | no | `"session.status"` | The event is triggered when the session status changes. |
| `ID` | `id` | `string` | yes | no | — | Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. |
| `Payload` | `payload` | [`WASessionStatusBody`](#type-wasessionstatusbody) | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp (ms) for when the event was created. |

<!-- OpenAPI schema: WAHAWebhookStateChange -->
<a id="type-wahawebhookstatechange"></a>
### WAHAWebhookStateChange

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Engine` | `engine` | [`WAHAWebhookStateChangeEngine`](#type-wahawebhookstatechangeengine) | yes | no | — | — |
| `Environment` | `environment` | [`WAHAEnvironment`](#type-wahaenvironment) | yes | no | — | — |
| `Event` | `event` | [`WAHAWebhookStateChangeEvent`](#type-wahawebhookstatechangeevent) | yes | no | `"state.change"` | It’s an internal engine’s state, not session status. |
| `ID` | `id` | `string` | yes | no | — | Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. |
| `Payload` | `payload` | `map[string]any` | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp (ms) for when the event was created. |

<!-- OpenAPI schema: WALocation -->
<a id="type-walocation"></a>
### WALocation

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Address` | `address` | `*string` | no | no | — | — |
| `Description` | `description` | `*string` | no | no | — | — |
| `Latitude` | `latitude` | `string` | yes | no | — | — |
| `Live` | `live` | `bool` | yes | no | — | — |
| `Longitude` | `longitude` | `string` | yes | no | — | — |
| `Name` | `name` | `*string` | no | no | — | — |
| `Thumbnail` | `thumbnail` | `*string` | no | no | — | — |
| `URL` | `url` | `*string` | no | no | — | — |

<!-- OpenAPI schema: WAMedia -->
<a id="type-wamedia"></a>
### WAMedia

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Error` | `error` | `*map[string]any` | no | no | — | Error message if there's an error downloading the media |
| `Filename` | `filename` | `*string` | no | no | — | The original filename in mediaUrl in the message if any |
| `Mimetype` | `mimetype` | `*string` | no | no | — | mimetype for the media in the message if any |
| `S3` | `s3` | [`*S3MediaData`](#type-s3mediadata) | no | no | — | S3 attributes for the media in the message if you are using S3 media storage |
| `URL` | `url` | `*string` | no | no | — | The URL for the media in the message if any |

<!-- OpenAPI schema: WAMessage -->
<a id="type-wamessage"></a>
### WAMessage

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Data` | `_data` | `*map[string]any` | no | no | — | Message in a raw format that we get from WhatsApp. May be changed anytime, use it with caution! It depends a lot on the underlying backend. |
| `Ack` | `ack` | [`WAMessageAck`](#type-wamessageack) | yes | no | — | ACK status for the message |
| `AckName` | `ackName` | `string` | yes | no | — | ACK status name for the message |
| `Author` | `author` | `*string` | no | no | — | If the message was sent to a group, this field will contain the user that sent the message. |
| `Body` | `body` | `string` | yes | no | — | Message content |
| `From` | `from` | `string` | yes | no | — | ID for the Chat that this message was sent to, except if the message was sent by the current user |
| `FromMe` | `fromMe` | `bool` | yes | no | — | Indicates if the message was sent by the current user |
| `HasMedia` | `hasMedia` | `bool` | yes | no | — | Indicates if the message has media available for download |
| `ID` | `id` | `string` | yes | no | — | Message ID |
| `Location` | `location` | [`*WALocation`](#type-walocation) | no | no | — | Location information contained in the message, if the message is type "location" |
| `Media` | `media` | [`*WAMedia`](#type-wamedia) | no | no | — | Media object for the message if any and downloaded |
| `MediaURL` | `mediaUrl` | `string` | yes | no | — | Use `media.url` instead! The URL for the media in the message if any |
| `Participant` | `participant` | `string` | yes | no | — | For groups - participant who sent the message |
| `ReplyTo` | `replyTo` | [`*ReplyToMessage`](#type-replytomessage) | no | no | — | — |
| `Source` | `source` | [`WAMessageSource`](#type-wamessagesource) | yes | no | — | The device that sent the message - either API or APP. Available in events (webhooks/websockets) only and only "fromMe: true" messages. |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp for when the message was created |
| `To` | `to` | `string` | yes | no | — | * ID for who this message is for. * If the message is sent by the current user, it will be the Chat to which the message is being sent. * If the message is sent by another user, it will be the ID for the current user. |
| `VCards` | `vCards` | `*[]string` | no | no | — | List of vCards contained in the message. |

<!-- OpenAPI schema: WAMessageAckBody -->
<a id="type-wamessageackbody"></a>
### WAMessageAckBody

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Data` | `_data` | `*map[string]any` | no | no | — | — |
| `Ack` | `ack` | [`WAMessageAckBodyAck`](#type-wamessageackbodyack) | yes | no | — | — |
| `AckName` | `ackName` | `string` | yes | no | — | — |
| `From` | `from` | `string` | yes | no | — | — |
| `FromMe` | `fromMe` | `bool` | yes | no | — | — |
| `ID` | `id` | `string` | yes | no | — | Message ID |
| `Participant` | `participant` | `string` | yes | no | — | — |
| `To` | `to` | `string` | yes | no | — | — |

<!-- OpenAPI schema: WAMessageEditedBody -->
<a id="type-wamessageeditedbody"></a>
### WAMessageEditedBody

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Data` | `_data` | `*map[string]any` | no | no | — | Message in a raw format that we get from WhatsApp. May be changed anytime, use it with caution! It depends a lot on the underlying backend. |
| `Ack` | `ack` | [`WAMessageEditedBodyAck`](#type-wamessageeditedbodyack) | yes | no | — | ACK status for the message |
| `AckName` | `ackName` | `string` | yes | no | — | ACK status name for the message |
| `Author` | `author` | `*string` | no | no | — | If the message was sent to a group, this field will contain the user that sent the message. |
| `Body` | `body` | `string` | yes | no | — | Message content |
| `EditedMessageID` | `editedMessageId` | `*string` | no | no | — | ID of the original message that was edited |
| `From` | `from` | `string` | yes | no | — | ID for the Chat that this message was sent to, except if the message was sent by the current user |
| `FromMe` | `fromMe` | `bool` | yes | no | — | Indicates if the message was sent by the current user |
| `HasMedia` | `hasMedia` | `bool` | yes | no | — | Indicates if the message has media available for download |
| `ID` | `id` | `string` | yes | no | — | Message ID |
| `Location` | `location` | [`*WALocation`](#type-walocation) | no | no | — | Location information contained in the message, if the message is type "location" |
| `Media` | `media` | [`*WAMedia`](#type-wamedia) | no | no | — | Media object for the message if any and downloaded |
| `MediaURL` | `mediaUrl` | `string` | yes | no | — | Use `media.url` instead! The URL for the media in the message if any |
| `Participant` | `participant` | `string` | yes | no | — | For groups - participant who sent the message |
| `ReplyTo` | `replyTo` | [`*ReplyToMessage`](#type-replytomessage) | no | no | — | — |
| `Source` | `source` | [`WAMessageEditedBodySource`](#type-wamessageeditedbodysource) | yes | no | — | The device that sent the message - either API or APP. Available in events (webhooks/websockets) only and only "fromMe: true" messages. |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp for when the message was created |
| `To` | `to` | `string` | yes | no | — | * ID for who this message is for. * If the message is sent by the current user, it will be the Chat to which the message is being sent. * If the message is sent by another user, it will be the ID for the current user. |
| `VCards` | `vCards` | `*[]string` | no | no | — | List of vCards contained in the message. |

<!-- OpenAPI schema: WAMessageReaction -->
<a id="type-wamessagereaction"></a>
### WAMessageReaction

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `From` | `from` | `string` | yes | no | — | ID for the Chat that this message was sent to, except if the message was sent by the current user |
| `FromMe` | `fromMe` | `bool` | yes | no | — | Indicates if the message was sent by the current user |
| `ID` | `id` | `string` | yes | no | — | Message ID |
| `Participant` | `participant` | `string` | yes | no | — | For groups - participant who sent the message |
| `Reaction` | `reaction` | [`WAReaction`](#type-wareaction) | yes | no | — | Reaction to the message. Either the reaction (emoji) or empty string to remove the reaction |
| `Source` | `source` | [`WAMessageReactionSource`](#type-wamessagereactionsource) | yes | no | — | The device that sent the message - either API or APP. Available in events (webhooks/websockets) only and only "fromMe: true" messages. |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp for when the message was created |
| `To` | `to` | `string` | yes | no | — | * ID for who this message is for. * If the message is sent by the current user, it will be the Chat to which the message is being sent. * If the message is sent by another user, it will be the ID for the current user. |

<!-- OpenAPI schema: WAMessageRevokedBody -->
<a id="type-wamessagerevokedbody"></a>
### WAMessageRevokedBody

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Data` | `_data` | `*map[string]any` | no | no | — | — |
| `After` | `after` | [`*WAMessage`](#type-wamessage) | no | no | — | — |
| `Before` | `before` | [`*WAMessage`](#type-wamessage) | no | no | — | — |
| `RevokedMessageID` | `revokedMessageId` | `*string` | no | no | — | ID of the message that was revoked |

<!-- OpenAPI schema: WANumberExistResult -->
<a id="type-wanumberexistresult"></a>
### WANumberExistResult

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ChatID` | `chatId` | `*string` | no | no | — | — |
| `NumberExists` | `numberExists` | `bool` | yes | no | — | — |

<!-- OpenAPI schema: WAReaction -->
<a id="type-wareaction"></a>
### WAReaction

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `MessageID` | `messageId` | `string` | yes | no | — | Message ID for the message to react to |
| `Text` | `text` | `string` | yes | no | — | Reaction to the message. Either the reaction (emoji) or empty string to remove the reaction |

<!-- OpenAPI schema: WASessionStatusBody -->
<a id="type-wasessionstatusbody"></a>
### WASessionStatusBody

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Data` | `data` | `*map[string]any` | no | yes | — | Extra info that belongs to the current status, null for most of them. PASSKEY_REQUIRED - the WebAuthn challenge, pass it to navigator.credentials.get({ publicKey: data }). PASSKEY_CONFIRMATION_REQUIRED - { code } - the code to verify against the phone. |
| `Name` | `name` | `string` | yes | no | — | — |
| `Status` | `status` | [`WASessionStatusBodyStatus`](#type-wasessionstatusbodystatus) | yes | no | — | — |
| `Statuses` | `statuses` | [`[]SessionStatusPoint`](#type-sessionstatuspoint) | yes | no | — | — |

<!-- OpenAPI schema: WebhookConfig -->
<a id="type-webhookconfig"></a>
### WebhookConfig

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `CustomHeaders` | `customHeaders` | [`*[]CustomHeader`](#type-customheader) | no | no | — | — |
| `Events` | `events` | `[]map[string]any` | yes | no | — | — |
| `HMAC` | `hmac` | [`*HMACConfiguration`](#type-hmacconfiguration) | no | no | — | — |
| `Retries` | `retries` | [`*RetriesConfiguration`](#type-retriesconfiguration) | no | no | — | — |
| `URL` | `url` | `string` | yes | no | — | You can use https://docs.webhook.site/ to test webhooks and see the payload |

<!-- OpenAPI schema: WebhookGroupV2Join -->
<a id="type-webhookgroupv2join"></a>
### WebhookGroupV2Join

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Engine` | `engine` | [`WebhookGroupV2JoinEngine`](#type-webhookgroupv2joinengine) | yes | no | — | — |
| `Environment` | `environment` | [`WAHAEnvironment`](#type-wahaenvironment) | yes | no | — | — |
| `Event` | `event` | [`WebhookGroupV2JoinEvent`](#type-webhookgroupv2joinevent) | yes | no | `"group.v2.join"` | When you joined or were added to a group |
| `ID` | `id` | `string` | yes | no | — | Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. |
| `Payload` | `payload` | [`GroupV2JoinEvent`](#type-groupv2joinevent) | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp (ms) for when the event was created. |

<!-- OpenAPI schema: WebhookGroupV2Leave -->
<a id="type-webhookgroupv2leave"></a>
### WebhookGroupV2Leave

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Engine` | `engine` | [`WebhookGroupV2LeaveEngine`](#type-webhookgroupv2leaveengine) | yes | no | — | — |
| `Environment` | `environment` | [`WAHAEnvironment`](#type-wahaenvironment) | yes | no | — | — |
| `Event` | `event` | [`WebhookGroupV2LeaveEvent`](#type-webhookgroupv2leaveevent) | yes | no | `"group.v2.leave"` | When you left or were removed from a group |
| `ID` | `id` | `string` | yes | no | — | Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. |
| `Payload` | `payload` | [`GroupV2LeaveEvent`](#type-groupv2leaveevent) | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp (ms) for when the event was created. |

<!-- OpenAPI schema: WebhookGroupV2Participants -->
<a id="type-webhookgroupv2participants"></a>
### WebhookGroupV2Participants

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Engine` | `engine` | [`WebhookGroupV2ParticipantsEngine`](#type-webhookgroupv2participantsengine) | yes | no | — | — |
| `Environment` | `environment` | [`WAHAEnvironment`](#type-wahaenvironment) | yes | no | — | — |
| `Event` | `event` | [`WebhookGroupV2ParticipantsEvent`](#type-webhookgroupv2participantsevent) | yes | no | `"group.v2.participants"` | When participants changed - join, leave, promote to admin |
| `ID` | `id` | `string` | yes | no | — | Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. |
| `Payload` | `payload` | [`GroupV2ParticipantsEvent`](#type-groupv2participantsevent) | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp (ms) for when the event was created. |

<!-- OpenAPI schema: WebhookGroupV2Update -->
<a id="type-webhookgroupv2update"></a>
### WebhookGroupV2Update

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `Engine` | `engine` | [`WebhookGroupV2UpdateEngine`](#type-webhookgroupv2updateengine) | yes | no | — | — |
| `Environment` | `environment` | [`WAHAEnvironment`](#type-wahaenvironment) | yes | no | — | — |
| `Event` | `event` | [`WebhookGroupV2UpdateEvent`](#type-webhookgroupv2updateevent) | yes | no | `"group.v2.update"` | When group info is updated |
| `ID` | `id` | `string` | yes | no | — | Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec |
| `Me` | `me` | [`*MeInfo`](#type-meinfo) | no | no | — | — |
| `Metadata` | `metadata` | `*map[string]any` | no | no | — | Metadata for the session. |
| `Payload` | `payload` | [`GroupV2UpdateEvent`](#type-groupv2updateevent) | yes | no | — | — |
| `Session` | `session` | `string` | yes | no | — | — |
| `Timestamp` | `timestamp` | `float64` | yes | no | — | Unix timestamp (ms) for when the event was created. |

<!-- OpenAPI schema: WebjsConfig -->
<a id="type-webjsconfig"></a>
### WebjsConfig

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `TagsEventsOn` | `tagsEventsOn` | `*bool` | no | no | `false` | Enable emission of special 'tag:*' engine events required for presence.update and message.ack. WARNING: Enabling this may have performance and stability impact. Disabled by default. |

<!-- OpenAPI schema: WorkerInfo -->
<a id="type-workerinfo"></a>
### WorkerInfo

| Go field | JSON field | Type | Required | Nullable | Default | Description |
|---|---|---|---|---|---|---|
| `ID` | `id` | `string` | yes | no | — | The worker ID. |

