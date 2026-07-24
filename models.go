// Code generated from internal/spec/openapi.json; DO NOT EDIT.
package wahago

// JSONUnion accepts one of the alternatives documented on its field.
// It is an alias so callers can pass the corresponding generated struct directly.
type JSONUnion = any

type AppApp string

const (
	AppAppChatwoot AppApp = "chatwoot"
	AppAppCalls    AppApp = "calls"
	AppAppMcp      AppApp = "mcp"
)

type AuthControllerGetQRRequestFormat string

const (
	AuthControllerGetQRRequestFormatImage AuthControllerGetQRRequestFormat = "image"
	AuthControllerGetQRRequestFormatRaw   AuthControllerGetQRRequestFormat = "raw"
)

type ButtonType string

const (
	ButtonTypeReply ButtonType = "reply"
	ButtonTypeURL   ButtonType = "url"
	ButtonTypeCall  ButtonType = "call"
	ButtonTypeCopy  ButtonType = "copy"
)

type ChannelRole string

const (
	ChannelRoleOWNER      ChannelRole = "OWNER"
	ChannelRoleADMIN      ChannelRole = "ADMIN"
	ChannelRoleSUBSCRIBER ChannelRole = "SUBSCRIBER"
	ChannelRoleGUEST      ChannelRole = "GUEST"
)

type ChannelsControllerListRequestRole string

const (
	ChannelsControllerListRequestRoleOWNER      ChannelsControllerListRequestRole = "OWNER"
	ChannelsControllerListRequestRoleADMIN      ChannelsControllerListRequestRole = "ADMIN"
	ChannelsControllerListRequestRoleSUBSCRIBER ChannelsControllerListRequestRole = "SUBSCRIBER"
)

type ChatWootAppConfigLinkPreview string

const (
	ChatWootAppConfigLinkPreviewOFF ChatWootAppConfigLinkPreview = "OFF"
	ChatWootAppConfigLinkPreviewLG  ChatWootAppConfigLinkPreview = "LG"
	ChatWootAppConfigLinkPreviewHG  ChatWootAppConfigLinkPreview = "HG"
)

type ChatWootConversationsConfigSort string

const (
	ChatWootConversationsConfigSortActivityNewest ChatWootConversationsConfigSort = "activity_newest"
	ChatWootConversationsConfigSortCreatedNewest  ChatWootConversationsConfigSort = "created_newest"
	ChatWootConversationsConfigSortCreatedOldest  ChatWootConversationsConfigSort = "created_oldest"
	ChatWootConversationsConfigSortActivityOldest ChatWootConversationsConfigSort = "activity_oldest"
)

type ChatWootConversationsConfigStatusItem string

const (
	ChatWootConversationsConfigStatusItemOpen     ChatWootConversationsConfigStatusItem = "open"
	ChatWootConversationsConfigStatusItemPending  ChatWootConversationsConfigStatusItem = "pending"
	ChatWootConversationsConfigStatusItemSnoozed  ChatWootConversationsConfigStatusItem = "snoozed"
	ChatWootConversationsConfigStatusItemResolved ChatWootConversationsConfigStatusItem = "resolved"
)

type ChatsControllerGetChatMessagesRequestFilterAck string

const (
	ChatsControllerGetChatMessagesRequestFilterAckERROR   ChatsControllerGetChatMessagesRequestFilterAck = "ERROR"
	ChatsControllerGetChatMessagesRequestFilterAckPENDING ChatsControllerGetChatMessagesRequestFilterAck = "PENDING"
	ChatsControllerGetChatMessagesRequestFilterAckSERVER  ChatsControllerGetChatMessagesRequestFilterAck = "SERVER"
	ChatsControllerGetChatMessagesRequestFilterAckDEVICE  ChatsControllerGetChatMessagesRequestFilterAck = "DEVICE"
	ChatsControllerGetChatMessagesRequestFilterAckREAD    ChatsControllerGetChatMessagesRequestFilterAck = "READ"
	ChatsControllerGetChatMessagesRequestFilterAckPLAYED  ChatsControllerGetChatMessagesRequestFilterAck = "PLAYED"
)

type ChatsControllerGetChatMessagesRequestSortBy string

const (
	ChatsControllerGetChatMessagesRequestSortByTimestamp        ChatsControllerGetChatMessagesRequestSortBy = "timestamp"
	ChatsControllerGetChatMessagesRequestSortByMessageTimestamp ChatsControllerGetChatMessagesRequestSortBy = "messageTimestamp"
)

type ChatsControllerGetChatMessagesRequestSortOrder string

const (
	ChatsControllerGetChatMessagesRequestSortOrderDesc ChatsControllerGetChatMessagesRequestSortOrder = "desc"
	ChatsControllerGetChatMessagesRequestSortOrderAsc  ChatsControllerGetChatMessagesRequestSortOrder = "asc"
)

type ChatsControllerGetChatsRequestSortBy string

const (
	ChatsControllerGetChatsRequestSortByConversationTimestamp ChatsControllerGetChatsRequestSortBy = "conversationTimestamp"
	ChatsControllerGetChatsRequestSortByID                    ChatsControllerGetChatsRequestSortBy = "id"
	ChatsControllerGetChatsRequestSortByName                  ChatsControllerGetChatsRequestSortBy = "name"
)

type ChatsControllerGetChatsRequestSortOrder string

const (
	ChatsControllerGetChatsRequestSortOrderDesc ChatsControllerGetChatsRequestSortOrder = "desc"
	ChatsControllerGetChatsRequestSortOrderAsc  ChatsControllerGetChatsRequestSortOrder = "asc"
)

type ChattingControllerGetMessagesRequestFilterAck string

const (
	ChattingControllerGetMessagesRequestFilterAckERROR   ChattingControllerGetMessagesRequestFilterAck = "ERROR"
	ChattingControllerGetMessagesRequestFilterAckPENDING ChattingControllerGetMessagesRequestFilterAck = "PENDING"
	ChattingControllerGetMessagesRequestFilterAckSERVER  ChattingControllerGetMessagesRequestFilterAck = "SERVER"
	ChattingControllerGetMessagesRequestFilterAckDEVICE  ChattingControllerGetMessagesRequestFilterAck = "DEVICE"
	ChattingControllerGetMessagesRequestFilterAckREAD    ChattingControllerGetMessagesRequestFilterAck = "READ"
	ChattingControllerGetMessagesRequestFilterAckPLAYED  ChattingControllerGetMessagesRequestFilterAck = "PLAYED"
)

type ChattingControllerGetMessagesRequestSortBy string

const (
	ChattingControllerGetMessagesRequestSortByTimestamp        ChattingControllerGetMessagesRequestSortBy = "timestamp"
	ChattingControllerGetMessagesRequestSortByMessageTimestamp ChattingControllerGetMessagesRequestSortBy = "messageTimestamp"
)

type ChattingControllerGetMessagesRequestSortOrder string

const (
	ChattingControllerGetMessagesRequestSortOrderDesc ChattingControllerGetMessagesRequestSortOrder = "desc"
	ChattingControllerGetMessagesRequestSortOrderAsc  ChattingControllerGetMessagesRequestSortOrder = "asc"
)

type ContactsControllerGetAllRequestSortBy string

const (
	ContactsControllerGetAllRequestSortByID   ContactsControllerGetAllRequestSortBy = "id"
	ContactsControllerGetAllRequestSortByName ContactsControllerGetAllRequestSortBy = "name"
)

type ContactsControllerGetAllRequestSortOrder string

const (
	ContactsControllerGetAllRequestSortOrderDesc ContactsControllerGetAllRequestSortOrder = "desc"
	ContactsControllerGetAllRequestSortOrderAsc  ContactsControllerGetAllRequestSortOrder = "asc"
)

type EventResponsePayloadSource string

const (
	EventResponsePayloadSourceAPI EventResponsePayloadSource = "api"
	EventResponsePayloadSourceApp EventResponsePayloadSource = "app"
)

type EventResponseResponse string

const (
	EventResponseResponseUNKNOWN  EventResponseResponse = "UNKNOWN"
	EventResponseResponseGOING    EventResponseResponse = "GOING"
	EventResponseResponseNOTGOING EventResponseResponse = "NOT_GOING"
	EventResponseResponseMAYBE    EventResponseResponse = "MAYBE"
)

type GroupParticipantRole string

const (
	GroupParticipantRoleLeft        GroupParticipantRole = "left"
	GroupParticipantRoleParticipant GroupParticipantRole = "participant"
	GroupParticipantRoleAdmin       GroupParticipantRole = "admin"
	GroupParticipantRoleSuperadmin  GroupParticipantRole = "superadmin"
)

type GroupV2ParticipantsEventType string

const (
	GroupV2ParticipantsEventTypeJoin    GroupV2ParticipantsEventType = "join"
	GroupV2ParticipantsEventTypeLeave   GroupV2ParticipantsEventType = "leave"
	GroupV2ParticipantsEventTypePromote GroupV2ParticipantsEventType = "promote"
	GroupV2ParticipantsEventTypeDemote  GroupV2ParticipantsEventType = "demote"
)

type GroupsControllerGetGroupsRequestExcludeItem string

const (
	GroupsControllerGetGroupsRequestExcludeItemEmpty        GroupsControllerGetGroupsRequestExcludeItem = ""
	GroupsControllerGetGroupsRequestExcludeItemParticipants GroupsControllerGetGroupsRequestExcludeItem = "participants"
)

type GroupsControllerGetGroupsRequestSortBy string

const (
	GroupsControllerGetGroupsRequestSortByID      GroupsControllerGetGroupsRequestSortBy = "id"
	GroupsControllerGetGroupsRequestSortBySubject GroupsControllerGetGroupsRequestSortBy = "subject"
)

type GroupsControllerGetGroupsRequestSortOrder string

const (
	GroupsControllerGetGroupsRequestSortOrderDesc GroupsControllerGetGroupsRequestSortOrder = "desc"
	GroupsControllerGetGroupsRequestSortOrderAsc  GroupsControllerGetGroupsRequestSortOrder = "asc"
)

type RetriesConfigurationPolicy string

const (
	RetriesConfigurationPolicyLinear      RetriesConfigurationPolicy = "linear"
	RetriesConfigurationPolicyExponential RetriesConfigurationPolicy = "exponential"
	RetriesConfigurationPolicyConstant    RetriesConfigurationPolicy = "constant"
)

type SessionDTOStatus string

const (
	SessionDTOStatusSTOPPED                     SessionDTOStatus = "STOPPED"
	SessionDTOStatusSTARTING                    SessionDTOStatus = "STARTING"
	SessionDTOStatusSCANQRCODE                  SessionDTOStatus = "SCAN_QR_CODE"
	SessionDTOStatusPASSKEYREQUIRED             SessionDTOStatus = "PASSKEY_REQUIRED"
	SessionDTOStatusPASSKEYCONFIRMATIONREQUIRED SessionDTOStatus = "PASSKEY_CONFIRMATION_REQUIRED"
	SessionDTOStatusWORKING                     SessionDTOStatus = "WORKING"
	SessionDTOStatusFAILED                      SessionDTOStatus = "FAILED"
)

type SessionInfoStatus string

const (
	SessionInfoStatusSTOPPED                     SessionInfoStatus = "STOPPED"
	SessionInfoStatusSTARTING                    SessionInfoStatus = "STARTING"
	SessionInfoStatusSCANQRCODE                  SessionInfoStatus = "SCAN_QR_CODE"
	SessionInfoStatusPASSKEYREQUIRED             SessionInfoStatus = "PASSKEY_REQUIRED"
	SessionInfoStatusPASSKEYCONFIRMATIONREQUIRED SessionInfoStatus = "PASSKEY_CONFIRMATION_REQUIRED"
	SessionInfoStatusWORKING                     SessionInfoStatus = "WORKING"
	SessionInfoStatusFAILED                      SessionInfoStatus = "FAILED"
)

type SessionStatusPointStatus string

const (
	SessionStatusPointStatusSTOPPED                     SessionStatusPointStatus = "STOPPED"
	SessionStatusPointStatusSTARTING                    SessionStatusPointStatus = "STARTING"
	SessionStatusPointStatusSCANQRCODE                  SessionStatusPointStatus = "SCAN_QR_CODE"
	SessionStatusPointStatusPASSKEYREQUIRED             SessionStatusPointStatus = "PASSKEY_REQUIRED"
	SessionStatusPointStatusPASSKEYCONFIRMATIONREQUIRED SessionStatusPointStatus = "PASSKEY_CONFIRMATION_REQUIRED"
	SessionStatusPointStatusWORKING                     SessionStatusPointStatus = "WORKING"
	SessionStatusPointStatusFAILED                      SessionStatusPointStatus = "FAILED"
)

type SessionsControllerGetRequestExpandItem string

const (
	SessionsControllerGetRequestExpandItemApps SessionsControllerGetRequestExpandItem = "apps"
)

type SessionsControllerListRequestExpandItem string

const (
	SessionsControllerListRequestExpandItemApps SessionsControllerListRequestExpandItem = "apps"
)

type WAHAPresenceDataLastKnownPresence string

const (
	WAHAPresenceDataLastKnownPresenceOffline   WAHAPresenceDataLastKnownPresence = "offline"
	WAHAPresenceDataLastKnownPresenceOnline    WAHAPresenceDataLastKnownPresence = "online"
	WAHAPresenceDataLastKnownPresenceTyping    WAHAPresenceDataLastKnownPresence = "typing"
	WAHAPresenceDataLastKnownPresenceRecording WAHAPresenceDataLastKnownPresence = "recording"
	WAHAPresenceDataLastKnownPresencePaused    WAHAPresenceDataLastKnownPresence = "paused"
)

type WAHASessionPresencePresence string

const (
	WAHASessionPresencePresenceOffline   WAHASessionPresencePresence = "offline"
	WAHASessionPresencePresenceOnline    WAHASessionPresencePresence = "online"
	WAHASessionPresencePresenceTyping    WAHASessionPresencePresence = "typing"
	WAHASessionPresencePresenceRecording WAHASessionPresencePresence = "recording"
	WAHASessionPresencePresencePaused    WAHASessionPresencePresence = "paused"
)

type WAHAWebhookCallAcceptedEngine string

const (
	WAHAWebhookCallAcceptedEngineWEBJS WAHAWebhookCallAcceptedEngine = "WEBJS"
	WAHAWebhookCallAcceptedEngineWPP   WAHAWebhookCallAcceptedEngine = "WPP"
	WAHAWebhookCallAcceptedEngineNOWEB WAHAWebhookCallAcceptedEngine = "NOWEB"
	WAHAWebhookCallAcceptedEngineGOWS  WAHAWebhookCallAcceptedEngine = "GOWS"
)

type WAHAWebhookCallAcceptedEvent string

const (
	WAHAWebhookCallAcceptedEventSessionStatus       WAHAWebhookCallAcceptedEvent = "session.status"
	WAHAWebhookCallAcceptedEventMessage             WAHAWebhookCallAcceptedEvent = "message"
	WAHAWebhookCallAcceptedEventMessageReaction     WAHAWebhookCallAcceptedEvent = "message.reaction"
	WAHAWebhookCallAcceptedEventMessageAny          WAHAWebhookCallAcceptedEvent = "message.any"
	WAHAWebhookCallAcceptedEventMessageAck          WAHAWebhookCallAcceptedEvent = "message.ack"
	WAHAWebhookCallAcceptedEventMessageAckGroup     WAHAWebhookCallAcceptedEvent = "message.ack.group"
	WAHAWebhookCallAcceptedEventMessageWaiting      WAHAWebhookCallAcceptedEvent = "message.waiting"
	WAHAWebhookCallAcceptedEventMessageRevoked      WAHAWebhookCallAcceptedEvent = "message.revoked"
	WAHAWebhookCallAcceptedEventMessageEdited       WAHAWebhookCallAcceptedEvent = "message.edited"
	WAHAWebhookCallAcceptedEventStateChange         WAHAWebhookCallAcceptedEvent = "state.change"
	WAHAWebhookCallAcceptedEventGroupJoin           WAHAWebhookCallAcceptedEvent = "group.join"
	WAHAWebhookCallAcceptedEventGroupLeave          WAHAWebhookCallAcceptedEvent = "group.leave"
	WAHAWebhookCallAcceptedEventGroupV2Join         WAHAWebhookCallAcceptedEvent = "group.v2.join"
	WAHAWebhookCallAcceptedEventGroupV2Leave        WAHAWebhookCallAcceptedEvent = "group.v2.leave"
	WAHAWebhookCallAcceptedEventGroupV2Update       WAHAWebhookCallAcceptedEvent = "group.v2.update"
	WAHAWebhookCallAcceptedEventGroupV2Participants WAHAWebhookCallAcceptedEvent = "group.v2.participants"
	WAHAWebhookCallAcceptedEventPresenceUpdate      WAHAWebhookCallAcceptedEvent = "presence.update"
	WAHAWebhookCallAcceptedEventPollVote            WAHAWebhookCallAcceptedEvent = "poll.vote"
	WAHAWebhookCallAcceptedEventPollVoteFailed      WAHAWebhookCallAcceptedEvent = "poll.vote.failed"
	WAHAWebhookCallAcceptedEventChatArchive         WAHAWebhookCallAcceptedEvent = "chat.archive"
	WAHAWebhookCallAcceptedEventCallReceived        WAHAWebhookCallAcceptedEvent = "call.received"
	WAHAWebhookCallAcceptedEventCallAccepted        WAHAWebhookCallAcceptedEvent = "call.accepted"
	WAHAWebhookCallAcceptedEventCallRejected        WAHAWebhookCallAcceptedEvent = "call.rejected"
	WAHAWebhookCallAcceptedEventLabelUpsert         WAHAWebhookCallAcceptedEvent = "label.upsert"
	WAHAWebhookCallAcceptedEventLabelDeleted        WAHAWebhookCallAcceptedEvent = "label.deleted"
	WAHAWebhookCallAcceptedEventLabelChatAdded      WAHAWebhookCallAcceptedEvent = "label.chat.added"
	WAHAWebhookCallAcceptedEventLabelChatDeleted    WAHAWebhookCallAcceptedEvent = "label.chat.deleted"
	WAHAWebhookCallAcceptedEventEventResponse       WAHAWebhookCallAcceptedEvent = "event.response"
	WAHAWebhookCallAcceptedEventEventResponseFailed WAHAWebhookCallAcceptedEvent = "event.response.failed"
	WAHAWebhookCallAcceptedEventEngineEvent         WAHAWebhookCallAcceptedEvent = "engine.event"
)

type WAHAWebhookCallReceivedEngine string

const (
	WAHAWebhookCallReceivedEngineWEBJS WAHAWebhookCallReceivedEngine = "WEBJS"
	WAHAWebhookCallReceivedEngineWPP   WAHAWebhookCallReceivedEngine = "WPP"
	WAHAWebhookCallReceivedEngineNOWEB WAHAWebhookCallReceivedEngine = "NOWEB"
	WAHAWebhookCallReceivedEngineGOWS  WAHAWebhookCallReceivedEngine = "GOWS"
)

type WAHAWebhookCallReceivedEvent string

const (
	WAHAWebhookCallReceivedEventSessionStatus       WAHAWebhookCallReceivedEvent = "session.status"
	WAHAWebhookCallReceivedEventMessage             WAHAWebhookCallReceivedEvent = "message"
	WAHAWebhookCallReceivedEventMessageReaction     WAHAWebhookCallReceivedEvent = "message.reaction"
	WAHAWebhookCallReceivedEventMessageAny          WAHAWebhookCallReceivedEvent = "message.any"
	WAHAWebhookCallReceivedEventMessageAck          WAHAWebhookCallReceivedEvent = "message.ack"
	WAHAWebhookCallReceivedEventMessageAckGroup     WAHAWebhookCallReceivedEvent = "message.ack.group"
	WAHAWebhookCallReceivedEventMessageWaiting      WAHAWebhookCallReceivedEvent = "message.waiting"
	WAHAWebhookCallReceivedEventMessageRevoked      WAHAWebhookCallReceivedEvent = "message.revoked"
	WAHAWebhookCallReceivedEventMessageEdited       WAHAWebhookCallReceivedEvent = "message.edited"
	WAHAWebhookCallReceivedEventStateChange         WAHAWebhookCallReceivedEvent = "state.change"
	WAHAWebhookCallReceivedEventGroupJoin           WAHAWebhookCallReceivedEvent = "group.join"
	WAHAWebhookCallReceivedEventGroupLeave          WAHAWebhookCallReceivedEvent = "group.leave"
	WAHAWebhookCallReceivedEventGroupV2Join         WAHAWebhookCallReceivedEvent = "group.v2.join"
	WAHAWebhookCallReceivedEventGroupV2Leave        WAHAWebhookCallReceivedEvent = "group.v2.leave"
	WAHAWebhookCallReceivedEventGroupV2Update       WAHAWebhookCallReceivedEvent = "group.v2.update"
	WAHAWebhookCallReceivedEventGroupV2Participants WAHAWebhookCallReceivedEvent = "group.v2.participants"
	WAHAWebhookCallReceivedEventPresenceUpdate      WAHAWebhookCallReceivedEvent = "presence.update"
	WAHAWebhookCallReceivedEventPollVote            WAHAWebhookCallReceivedEvent = "poll.vote"
	WAHAWebhookCallReceivedEventPollVoteFailed      WAHAWebhookCallReceivedEvent = "poll.vote.failed"
	WAHAWebhookCallReceivedEventChatArchive         WAHAWebhookCallReceivedEvent = "chat.archive"
	WAHAWebhookCallReceivedEventCallReceived        WAHAWebhookCallReceivedEvent = "call.received"
	WAHAWebhookCallReceivedEventCallAccepted        WAHAWebhookCallReceivedEvent = "call.accepted"
	WAHAWebhookCallReceivedEventCallRejected        WAHAWebhookCallReceivedEvent = "call.rejected"
	WAHAWebhookCallReceivedEventLabelUpsert         WAHAWebhookCallReceivedEvent = "label.upsert"
	WAHAWebhookCallReceivedEventLabelDeleted        WAHAWebhookCallReceivedEvent = "label.deleted"
	WAHAWebhookCallReceivedEventLabelChatAdded      WAHAWebhookCallReceivedEvent = "label.chat.added"
	WAHAWebhookCallReceivedEventLabelChatDeleted    WAHAWebhookCallReceivedEvent = "label.chat.deleted"
	WAHAWebhookCallReceivedEventEventResponse       WAHAWebhookCallReceivedEvent = "event.response"
	WAHAWebhookCallReceivedEventEventResponseFailed WAHAWebhookCallReceivedEvent = "event.response.failed"
	WAHAWebhookCallReceivedEventEngineEvent         WAHAWebhookCallReceivedEvent = "engine.event"
)

type WAHAWebhookCallRejectedEngine string

const (
	WAHAWebhookCallRejectedEngineWEBJS WAHAWebhookCallRejectedEngine = "WEBJS"
	WAHAWebhookCallRejectedEngineWPP   WAHAWebhookCallRejectedEngine = "WPP"
	WAHAWebhookCallRejectedEngineNOWEB WAHAWebhookCallRejectedEngine = "NOWEB"
	WAHAWebhookCallRejectedEngineGOWS  WAHAWebhookCallRejectedEngine = "GOWS"
)

type WAHAWebhookCallRejectedEvent string

const (
	WAHAWebhookCallRejectedEventSessionStatus       WAHAWebhookCallRejectedEvent = "session.status"
	WAHAWebhookCallRejectedEventMessage             WAHAWebhookCallRejectedEvent = "message"
	WAHAWebhookCallRejectedEventMessageReaction     WAHAWebhookCallRejectedEvent = "message.reaction"
	WAHAWebhookCallRejectedEventMessageAny          WAHAWebhookCallRejectedEvent = "message.any"
	WAHAWebhookCallRejectedEventMessageAck          WAHAWebhookCallRejectedEvent = "message.ack"
	WAHAWebhookCallRejectedEventMessageAckGroup     WAHAWebhookCallRejectedEvent = "message.ack.group"
	WAHAWebhookCallRejectedEventMessageWaiting      WAHAWebhookCallRejectedEvent = "message.waiting"
	WAHAWebhookCallRejectedEventMessageRevoked      WAHAWebhookCallRejectedEvent = "message.revoked"
	WAHAWebhookCallRejectedEventMessageEdited       WAHAWebhookCallRejectedEvent = "message.edited"
	WAHAWebhookCallRejectedEventStateChange         WAHAWebhookCallRejectedEvent = "state.change"
	WAHAWebhookCallRejectedEventGroupJoin           WAHAWebhookCallRejectedEvent = "group.join"
	WAHAWebhookCallRejectedEventGroupLeave          WAHAWebhookCallRejectedEvent = "group.leave"
	WAHAWebhookCallRejectedEventGroupV2Join         WAHAWebhookCallRejectedEvent = "group.v2.join"
	WAHAWebhookCallRejectedEventGroupV2Leave        WAHAWebhookCallRejectedEvent = "group.v2.leave"
	WAHAWebhookCallRejectedEventGroupV2Update       WAHAWebhookCallRejectedEvent = "group.v2.update"
	WAHAWebhookCallRejectedEventGroupV2Participants WAHAWebhookCallRejectedEvent = "group.v2.participants"
	WAHAWebhookCallRejectedEventPresenceUpdate      WAHAWebhookCallRejectedEvent = "presence.update"
	WAHAWebhookCallRejectedEventPollVote            WAHAWebhookCallRejectedEvent = "poll.vote"
	WAHAWebhookCallRejectedEventPollVoteFailed      WAHAWebhookCallRejectedEvent = "poll.vote.failed"
	WAHAWebhookCallRejectedEventChatArchive         WAHAWebhookCallRejectedEvent = "chat.archive"
	WAHAWebhookCallRejectedEventCallReceived        WAHAWebhookCallRejectedEvent = "call.received"
	WAHAWebhookCallRejectedEventCallAccepted        WAHAWebhookCallRejectedEvent = "call.accepted"
	WAHAWebhookCallRejectedEventCallRejected        WAHAWebhookCallRejectedEvent = "call.rejected"
	WAHAWebhookCallRejectedEventLabelUpsert         WAHAWebhookCallRejectedEvent = "label.upsert"
	WAHAWebhookCallRejectedEventLabelDeleted        WAHAWebhookCallRejectedEvent = "label.deleted"
	WAHAWebhookCallRejectedEventLabelChatAdded      WAHAWebhookCallRejectedEvent = "label.chat.added"
	WAHAWebhookCallRejectedEventLabelChatDeleted    WAHAWebhookCallRejectedEvent = "label.chat.deleted"
	WAHAWebhookCallRejectedEventEventResponse       WAHAWebhookCallRejectedEvent = "event.response"
	WAHAWebhookCallRejectedEventEventResponseFailed WAHAWebhookCallRejectedEvent = "event.response.failed"
	WAHAWebhookCallRejectedEventEngineEvent         WAHAWebhookCallRejectedEvent = "engine.event"
)

type WAHAWebhookChatArchiveEngine string

const (
	WAHAWebhookChatArchiveEngineWEBJS WAHAWebhookChatArchiveEngine = "WEBJS"
	WAHAWebhookChatArchiveEngineWPP   WAHAWebhookChatArchiveEngine = "WPP"
	WAHAWebhookChatArchiveEngineNOWEB WAHAWebhookChatArchiveEngine = "NOWEB"
	WAHAWebhookChatArchiveEngineGOWS  WAHAWebhookChatArchiveEngine = "GOWS"
)

type WAHAWebhookChatArchiveEvent string

const (
	WAHAWebhookChatArchiveEventSessionStatus       WAHAWebhookChatArchiveEvent = "session.status"
	WAHAWebhookChatArchiveEventMessage             WAHAWebhookChatArchiveEvent = "message"
	WAHAWebhookChatArchiveEventMessageReaction     WAHAWebhookChatArchiveEvent = "message.reaction"
	WAHAWebhookChatArchiveEventMessageAny          WAHAWebhookChatArchiveEvent = "message.any"
	WAHAWebhookChatArchiveEventMessageAck          WAHAWebhookChatArchiveEvent = "message.ack"
	WAHAWebhookChatArchiveEventMessageAckGroup     WAHAWebhookChatArchiveEvent = "message.ack.group"
	WAHAWebhookChatArchiveEventMessageWaiting      WAHAWebhookChatArchiveEvent = "message.waiting"
	WAHAWebhookChatArchiveEventMessageRevoked      WAHAWebhookChatArchiveEvent = "message.revoked"
	WAHAWebhookChatArchiveEventMessageEdited       WAHAWebhookChatArchiveEvent = "message.edited"
	WAHAWebhookChatArchiveEventStateChange         WAHAWebhookChatArchiveEvent = "state.change"
	WAHAWebhookChatArchiveEventGroupJoin           WAHAWebhookChatArchiveEvent = "group.join"
	WAHAWebhookChatArchiveEventGroupLeave          WAHAWebhookChatArchiveEvent = "group.leave"
	WAHAWebhookChatArchiveEventGroupV2Join         WAHAWebhookChatArchiveEvent = "group.v2.join"
	WAHAWebhookChatArchiveEventGroupV2Leave        WAHAWebhookChatArchiveEvent = "group.v2.leave"
	WAHAWebhookChatArchiveEventGroupV2Update       WAHAWebhookChatArchiveEvent = "group.v2.update"
	WAHAWebhookChatArchiveEventGroupV2Participants WAHAWebhookChatArchiveEvent = "group.v2.participants"
	WAHAWebhookChatArchiveEventPresenceUpdate      WAHAWebhookChatArchiveEvent = "presence.update"
	WAHAWebhookChatArchiveEventPollVote            WAHAWebhookChatArchiveEvent = "poll.vote"
	WAHAWebhookChatArchiveEventPollVoteFailed      WAHAWebhookChatArchiveEvent = "poll.vote.failed"
	WAHAWebhookChatArchiveEventChatArchive         WAHAWebhookChatArchiveEvent = "chat.archive"
	WAHAWebhookChatArchiveEventCallReceived        WAHAWebhookChatArchiveEvent = "call.received"
	WAHAWebhookChatArchiveEventCallAccepted        WAHAWebhookChatArchiveEvent = "call.accepted"
	WAHAWebhookChatArchiveEventCallRejected        WAHAWebhookChatArchiveEvent = "call.rejected"
	WAHAWebhookChatArchiveEventLabelUpsert         WAHAWebhookChatArchiveEvent = "label.upsert"
	WAHAWebhookChatArchiveEventLabelDeleted        WAHAWebhookChatArchiveEvent = "label.deleted"
	WAHAWebhookChatArchiveEventLabelChatAdded      WAHAWebhookChatArchiveEvent = "label.chat.added"
	WAHAWebhookChatArchiveEventLabelChatDeleted    WAHAWebhookChatArchiveEvent = "label.chat.deleted"
	WAHAWebhookChatArchiveEventEventResponse       WAHAWebhookChatArchiveEvent = "event.response"
	WAHAWebhookChatArchiveEventEventResponseFailed WAHAWebhookChatArchiveEvent = "event.response.failed"
	WAHAWebhookChatArchiveEventEngineEvent         WAHAWebhookChatArchiveEvent = "engine.event"
)

type WAHAWebhookEngineEventEngine string

const (
	WAHAWebhookEngineEventEngineWEBJS WAHAWebhookEngineEventEngine = "WEBJS"
	WAHAWebhookEngineEventEngineWPP   WAHAWebhookEngineEventEngine = "WPP"
	WAHAWebhookEngineEventEngineNOWEB WAHAWebhookEngineEventEngine = "NOWEB"
	WAHAWebhookEngineEventEngineGOWS  WAHAWebhookEngineEventEngine = "GOWS"
)

type WAHAWebhookEngineEventEvent string

const (
	WAHAWebhookEngineEventEventSessionStatus       WAHAWebhookEngineEventEvent = "session.status"
	WAHAWebhookEngineEventEventMessage             WAHAWebhookEngineEventEvent = "message"
	WAHAWebhookEngineEventEventMessageReaction     WAHAWebhookEngineEventEvent = "message.reaction"
	WAHAWebhookEngineEventEventMessageAny          WAHAWebhookEngineEventEvent = "message.any"
	WAHAWebhookEngineEventEventMessageAck          WAHAWebhookEngineEventEvent = "message.ack"
	WAHAWebhookEngineEventEventMessageAckGroup     WAHAWebhookEngineEventEvent = "message.ack.group"
	WAHAWebhookEngineEventEventMessageWaiting      WAHAWebhookEngineEventEvent = "message.waiting"
	WAHAWebhookEngineEventEventMessageRevoked      WAHAWebhookEngineEventEvent = "message.revoked"
	WAHAWebhookEngineEventEventMessageEdited       WAHAWebhookEngineEventEvent = "message.edited"
	WAHAWebhookEngineEventEventStateChange         WAHAWebhookEngineEventEvent = "state.change"
	WAHAWebhookEngineEventEventGroupJoin           WAHAWebhookEngineEventEvent = "group.join"
	WAHAWebhookEngineEventEventGroupLeave          WAHAWebhookEngineEventEvent = "group.leave"
	WAHAWebhookEngineEventEventGroupV2Join         WAHAWebhookEngineEventEvent = "group.v2.join"
	WAHAWebhookEngineEventEventGroupV2Leave        WAHAWebhookEngineEventEvent = "group.v2.leave"
	WAHAWebhookEngineEventEventGroupV2Update       WAHAWebhookEngineEventEvent = "group.v2.update"
	WAHAWebhookEngineEventEventGroupV2Participants WAHAWebhookEngineEventEvent = "group.v2.participants"
	WAHAWebhookEngineEventEventPresenceUpdate      WAHAWebhookEngineEventEvent = "presence.update"
	WAHAWebhookEngineEventEventPollVote            WAHAWebhookEngineEventEvent = "poll.vote"
	WAHAWebhookEngineEventEventPollVoteFailed      WAHAWebhookEngineEventEvent = "poll.vote.failed"
	WAHAWebhookEngineEventEventChatArchive         WAHAWebhookEngineEventEvent = "chat.archive"
	WAHAWebhookEngineEventEventCallReceived        WAHAWebhookEngineEventEvent = "call.received"
	WAHAWebhookEngineEventEventCallAccepted        WAHAWebhookEngineEventEvent = "call.accepted"
	WAHAWebhookEngineEventEventCallRejected        WAHAWebhookEngineEventEvent = "call.rejected"
	WAHAWebhookEngineEventEventLabelUpsert         WAHAWebhookEngineEventEvent = "label.upsert"
	WAHAWebhookEngineEventEventLabelDeleted        WAHAWebhookEngineEventEvent = "label.deleted"
	WAHAWebhookEngineEventEventLabelChatAdded      WAHAWebhookEngineEventEvent = "label.chat.added"
	WAHAWebhookEngineEventEventLabelChatDeleted    WAHAWebhookEngineEventEvent = "label.chat.deleted"
	WAHAWebhookEngineEventEventEventResponse       WAHAWebhookEngineEventEvent = "event.response"
	WAHAWebhookEngineEventEventEventResponseFailed WAHAWebhookEngineEventEvent = "event.response.failed"
	WAHAWebhookEngineEventEventEngineEvent         WAHAWebhookEngineEventEvent = "engine.event"
)

type WAHAWebhookEventResponseEngine string

const (
	WAHAWebhookEventResponseEngineWEBJS WAHAWebhookEventResponseEngine = "WEBJS"
	WAHAWebhookEventResponseEngineWPP   WAHAWebhookEventResponseEngine = "WPP"
	WAHAWebhookEventResponseEngineNOWEB WAHAWebhookEventResponseEngine = "NOWEB"
	WAHAWebhookEventResponseEngineGOWS  WAHAWebhookEventResponseEngine = "GOWS"
)

type WAHAWebhookEventResponseEvent string

const (
	WAHAWebhookEventResponseEventSessionStatus       WAHAWebhookEventResponseEvent = "session.status"
	WAHAWebhookEventResponseEventMessage             WAHAWebhookEventResponseEvent = "message"
	WAHAWebhookEventResponseEventMessageReaction     WAHAWebhookEventResponseEvent = "message.reaction"
	WAHAWebhookEventResponseEventMessageAny          WAHAWebhookEventResponseEvent = "message.any"
	WAHAWebhookEventResponseEventMessageAck          WAHAWebhookEventResponseEvent = "message.ack"
	WAHAWebhookEventResponseEventMessageAckGroup     WAHAWebhookEventResponseEvent = "message.ack.group"
	WAHAWebhookEventResponseEventMessageWaiting      WAHAWebhookEventResponseEvent = "message.waiting"
	WAHAWebhookEventResponseEventMessageRevoked      WAHAWebhookEventResponseEvent = "message.revoked"
	WAHAWebhookEventResponseEventMessageEdited       WAHAWebhookEventResponseEvent = "message.edited"
	WAHAWebhookEventResponseEventStateChange         WAHAWebhookEventResponseEvent = "state.change"
	WAHAWebhookEventResponseEventGroupJoin           WAHAWebhookEventResponseEvent = "group.join"
	WAHAWebhookEventResponseEventGroupLeave          WAHAWebhookEventResponseEvent = "group.leave"
	WAHAWebhookEventResponseEventGroupV2Join         WAHAWebhookEventResponseEvent = "group.v2.join"
	WAHAWebhookEventResponseEventGroupV2Leave        WAHAWebhookEventResponseEvent = "group.v2.leave"
	WAHAWebhookEventResponseEventGroupV2Update       WAHAWebhookEventResponseEvent = "group.v2.update"
	WAHAWebhookEventResponseEventGroupV2Participants WAHAWebhookEventResponseEvent = "group.v2.participants"
	WAHAWebhookEventResponseEventPresenceUpdate      WAHAWebhookEventResponseEvent = "presence.update"
	WAHAWebhookEventResponseEventPollVote            WAHAWebhookEventResponseEvent = "poll.vote"
	WAHAWebhookEventResponseEventPollVoteFailed      WAHAWebhookEventResponseEvent = "poll.vote.failed"
	WAHAWebhookEventResponseEventChatArchive         WAHAWebhookEventResponseEvent = "chat.archive"
	WAHAWebhookEventResponseEventCallReceived        WAHAWebhookEventResponseEvent = "call.received"
	WAHAWebhookEventResponseEventCallAccepted        WAHAWebhookEventResponseEvent = "call.accepted"
	WAHAWebhookEventResponseEventCallRejected        WAHAWebhookEventResponseEvent = "call.rejected"
	WAHAWebhookEventResponseEventLabelUpsert         WAHAWebhookEventResponseEvent = "label.upsert"
	WAHAWebhookEventResponseEventLabelDeleted        WAHAWebhookEventResponseEvent = "label.deleted"
	WAHAWebhookEventResponseEventLabelChatAdded      WAHAWebhookEventResponseEvent = "label.chat.added"
	WAHAWebhookEventResponseEventLabelChatDeleted    WAHAWebhookEventResponseEvent = "label.chat.deleted"
	WAHAWebhookEventResponseEventEventResponse       WAHAWebhookEventResponseEvent = "event.response"
	WAHAWebhookEventResponseEventEventResponseFailed WAHAWebhookEventResponseEvent = "event.response.failed"
	WAHAWebhookEventResponseEventEngineEvent         WAHAWebhookEventResponseEvent = "engine.event"
)

type WAHAWebhookEventResponseFailedEngine string

const (
	WAHAWebhookEventResponseFailedEngineWEBJS WAHAWebhookEventResponseFailedEngine = "WEBJS"
	WAHAWebhookEventResponseFailedEngineWPP   WAHAWebhookEventResponseFailedEngine = "WPP"
	WAHAWebhookEventResponseFailedEngineNOWEB WAHAWebhookEventResponseFailedEngine = "NOWEB"
	WAHAWebhookEventResponseFailedEngineGOWS  WAHAWebhookEventResponseFailedEngine = "GOWS"
)

type WAHAWebhookEventResponseFailedEvent string

const (
	WAHAWebhookEventResponseFailedEventSessionStatus       WAHAWebhookEventResponseFailedEvent = "session.status"
	WAHAWebhookEventResponseFailedEventMessage             WAHAWebhookEventResponseFailedEvent = "message"
	WAHAWebhookEventResponseFailedEventMessageReaction     WAHAWebhookEventResponseFailedEvent = "message.reaction"
	WAHAWebhookEventResponseFailedEventMessageAny          WAHAWebhookEventResponseFailedEvent = "message.any"
	WAHAWebhookEventResponseFailedEventMessageAck          WAHAWebhookEventResponseFailedEvent = "message.ack"
	WAHAWebhookEventResponseFailedEventMessageAckGroup     WAHAWebhookEventResponseFailedEvent = "message.ack.group"
	WAHAWebhookEventResponseFailedEventMessageWaiting      WAHAWebhookEventResponseFailedEvent = "message.waiting"
	WAHAWebhookEventResponseFailedEventMessageRevoked      WAHAWebhookEventResponseFailedEvent = "message.revoked"
	WAHAWebhookEventResponseFailedEventMessageEdited       WAHAWebhookEventResponseFailedEvent = "message.edited"
	WAHAWebhookEventResponseFailedEventStateChange         WAHAWebhookEventResponseFailedEvent = "state.change"
	WAHAWebhookEventResponseFailedEventGroupJoin           WAHAWebhookEventResponseFailedEvent = "group.join"
	WAHAWebhookEventResponseFailedEventGroupLeave          WAHAWebhookEventResponseFailedEvent = "group.leave"
	WAHAWebhookEventResponseFailedEventGroupV2Join         WAHAWebhookEventResponseFailedEvent = "group.v2.join"
	WAHAWebhookEventResponseFailedEventGroupV2Leave        WAHAWebhookEventResponseFailedEvent = "group.v2.leave"
	WAHAWebhookEventResponseFailedEventGroupV2Update       WAHAWebhookEventResponseFailedEvent = "group.v2.update"
	WAHAWebhookEventResponseFailedEventGroupV2Participants WAHAWebhookEventResponseFailedEvent = "group.v2.participants"
	WAHAWebhookEventResponseFailedEventPresenceUpdate      WAHAWebhookEventResponseFailedEvent = "presence.update"
	WAHAWebhookEventResponseFailedEventPollVote            WAHAWebhookEventResponseFailedEvent = "poll.vote"
	WAHAWebhookEventResponseFailedEventPollVoteFailed      WAHAWebhookEventResponseFailedEvent = "poll.vote.failed"
	WAHAWebhookEventResponseFailedEventChatArchive         WAHAWebhookEventResponseFailedEvent = "chat.archive"
	WAHAWebhookEventResponseFailedEventCallReceived        WAHAWebhookEventResponseFailedEvent = "call.received"
	WAHAWebhookEventResponseFailedEventCallAccepted        WAHAWebhookEventResponseFailedEvent = "call.accepted"
	WAHAWebhookEventResponseFailedEventCallRejected        WAHAWebhookEventResponseFailedEvent = "call.rejected"
	WAHAWebhookEventResponseFailedEventLabelUpsert         WAHAWebhookEventResponseFailedEvent = "label.upsert"
	WAHAWebhookEventResponseFailedEventLabelDeleted        WAHAWebhookEventResponseFailedEvent = "label.deleted"
	WAHAWebhookEventResponseFailedEventLabelChatAdded      WAHAWebhookEventResponseFailedEvent = "label.chat.added"
	WAHAWebhookEventResponseFailedEventLabelChatDeleted    WAHAWebhookEventResponseFailedEvent = "label.chat.deleted"
	WAHAWebhookEventResponseFailedEventEventResponse       WAHAWebhookEventResponseFailedEvent = "event.response"
	WAHAWebhookEventResponseFailedEventEventResponseFailed WAHAWebhookEventResponseFailedEvent = "event.response.failed"
	WAHAWebhookEventResponseFailedEventEngineEvent         WAHAWebhookEventResponseFailedEvent = "engine.event"
)

type WAHAWebhookGroupJoinEngine string

const (
	WAHAWebhookGroupJoinEngineWEBJS WAHAWebhookGroupJoinEngine = "WEBJS"
	WAHAWebhookGroupJoinEngineWPP   WAHAWebhookGroupJoinEngine = "WPP"
	WAHAWebhookGroupJoinEngineNOWEB WAHAWebhookGroupJoinEngine = "NOWEB"
	WAHAWebhookGroupJoinEngineGOWS  WAHAWebhookGroupJoinEngine = "GOWS"
)

type WAHAWebhookGroupJoinEvent string

const (
	WAHAWebhookGroupJoinEventSessionStatus       WAHAWebhookGroupJoinEvent = "session.status"
	WAHAWebhookGroupJoinEventMessage             WAHAWebhookGroupJoinEvent = "message"
	WAHAWebhookGroupJoinEventMessageReaction     WAHAWebhookGroupJoinEvent = "message.reaction"
	WAHAWebhookGroupJoinEventMessageAny          WAHAWebhookGroupJoinEvent = "message.any"
	WAHAWebhookGroupJoinEventMessageAck          WAHAWebhookGroupJoinEvent = "message.ack"
	WAHAWebhookGroupJoinEventMessageAckGroup     WAHAWebhookGroupJoinEvent = "message.ack.group"
	WAHAWebhookGroupJoinEventMessageWaiting      WAHAWebhookGroupJoinEvent = "message.waiting"
	WAHAWebhookGroupJoinEventMessageRevoked      WAHAWebhookGroupJoinEvent = "message.revoked"
	WAHAWebhookGroupJoinEventMessageEdited       WAHAWebhookGroupJoinEvent = "message.edited"
	WAHAWebhookGroupJoinEventStateChange         WAHAWebhookGroupJoinEvent = "state.change"
	WAHAWebhookGroupJoinEventGroupJoin           WAHAWebhookGroupJoinEvent = "group.join"
	WAHAWebhookGroupJoinEventGroupLeave          WAHAWebhookGroupJoinEvent = "group.leave"
	WAHAWebhookGroupJoinEventGroupV2Join         WAHAWebhookGroupJoinEvent = "group.v2.join"
	WAHAWebhookGroupJoinEventGroupV2Leave        WAHAWebhookGroupJoinEvent = "group.v2.leave"
	WAHAWebhookGroupJoinEventGroupV2Update       WAHAWebhookGroupJoinEvent = "group.v2.update"
	WAHAWebhookGroupJoinEventGroupV2Participants WAHAWebhookGroupJoinEvent = "group.v2.participants"
	WAHAWebhookGroupJoinEventPresenceUpdate      WAHAWebhookGroupJoinEvent = "presence.update"
	WAHAWebhookGroupJoinEventPollVote            WAHAWebhookGroupJoinEvent = "poll.vote"
	WAHAWebhookGroupJoinEventPollVoteFailed      WAHAWebhookGroupJoinEvent = "poll.vote.failed"
	WAHAWebhookGroupJoinEventChatArchive         WAHAWebhookGroupJoinEvent = "chat.archive"
	WAHAWebhookGroupJoinEventCallReceived        WAHAWebhookGroupJoinEvent = "call.received"
	WAHAWebhookGroupJoinEventCallAccepted        WAHAWebhookGroupJoinEvent = "call.accepted"
	WAHAWebhookGroupJoinEventCallRejected        WAHAWebhookGroupJoinEvent = "call.rejected"
	WAHAWebhookGroupJoinEventLabelUpsert         WAHAWebhookGroupJoinEvent = "label.upsert"
	WAHAWebhookGroupJoinEventLabelDeleted        WAHAWebhookGroupJoinEvent = "label.deleted"
	WAHAWebhookGroupJoinEventLabelChatAdded      WAHAWebhookGroupJoinEvent = "label.chat.added"
	WAHAWebhookGroupJoinEventLabelChatDeleted    WAHAWebhookGroupJoinEvent = "label.chat.deleted"
	WAHAWebhookGroupJoinEventEventResponse       WAHAWebhookGroupJoinEvent = "event.response"
	WAHAWebhookGroupJoinEventEventResponseFailed WAHAWebhookGroupJoinEvent = "event.response.failed"
	WAHAWebhookGroupJoinEventEngineEvent         WAHAWebhookGroupJoinEvent = "engine.event"
)

type WAHAWebhookGroupLeaveEngine string

const (
	WAHAWebhookGroupLeaveEngineWEBJS WAHAWebhookGroupLeaveEngine = "WEBJS"
	WAHAWebhookGroupLeaveEngineWPP   WAHAWebhookGroupLeaveEngine = "WPP"
	WAHAWebhookGroupLeaveEngineNOWEB WAHAWebhookGroupLeaveEngine = "NOWEB"
	WAHAWebhookGroupLeaveEngineGOWS  WAHAWebhookGroupLeaveEngine = "GOWS"
)

type WAHAWebhookGroupLeaveEvent string

const (
	WAHAWebhookGroupLeaveEventSessionStatus       WAHAWebhookGroupLeaveEvent = "session.status"
	WAHAWebhookGroupLeaveEventMessage             WAHAWebhookGroupLeaveEvent = "message"
	WAHAWebhookGroupLeaveEventMessageReaction     WAHAWebhookGroupLeaveEvent = "message.reaction"
	WAHAWebhookGroupLeaveEventMessageAny          WAHAWebhookGroupLeaveEvent = "message.any"
	WAHAWebhookGroupLeaveEventMessageAck          WAHAWebhookGroupLeaveEvent = "message.ack"
	WAHAWebhookGroupLeaveEventMessageAckGroup     WAHAWebhookGroupLeaveEvent = "message.ack.group"
	WAHAWebhookGroupLeaveEventMessageWaiting      WAHAWebhookGroupLeaveEvent = "message.waiting"
	WAHAWebhookGroupLeaveEventMessageRevoked      WAHAWebhookGroupLeaveEvent = "message.revoked"
	WAHAWebhookGroupLeaveEventMessageEdited       WAHAWebhookGroupLeaveEvent = "message.edited"
	WAHAWebhookGroupLeaveEventStateChange         WAHAWebhookGroupLeaveEvent = "state.change"
	WAHAWebhookGroupLeaveEventGroupJoin           WAHAWebhookGroupLeaveEvent = "group.join"
	WAHAWebhookGroupLeaveEventGroupLeave          WAHAWebhookGroupLeaveEvent = "group.leave"
	WAHAWebhookGroupLeaveEventGroupV2Join         WAHAWebhookGroupLeaveEvent = "group.v2.join"
	WAHAWebhookGroupLeaveEventGroupV2Leave        WAHAWebhookGroupLeaveEvent = "group.v2.leave"
	WAHAWebhookGroupLeaveEventGroupV2Update       WAHAWebhookGroupLeaveEvent = "group.v2.update"
	WAHAWebhookGroupLeaveEventGroupV2Participants WAHAWebhookGroupLeaveEvent = "group.v2.participants"
	WAHAWebhookGroupLeaveEventPresenceUpdate      WAHAWebhookGroupLeaveEvent = "presence.update"
	WAHAWebhookGroupLeaveEventPollVote            WAHAWebhookGroupLeaveEvent = "poll.vote"
	WAHAWebhookGroupLeaveEventPollVoteFailed      WAHAWebhookGroupLeaveEvent = "poll.vote.failed"
	WAHAWebhookGroupLeaveEventChatArchive         WAHAWebhookGroupLeaveEvent = "chat.archive"
	WAHAWebhookGroupLeaveEventCallReceived        WAHAWebhookGroupLeaveEvent = "call.received"
	WAHAWebhookGroupLeaveEventCallAccepted        WAHAWebhookGroupLeaveEvent = "call.accepted"
	WAHAWebhookGroupLeaveEventCallRejected        WAHAWebhookGroupLeaveEvent = "call.rejected"
	WAHAWebhookGroupLeaveEventLabelUpsert         WAHAWebhookGroupLeaveEvent = "label.upsert"
	WAHAWebhookGroupLeaveEventLabelDeleted        WAHAWebhookGroupLeaveEvent = "label.deleted"
	WAHAWebhookGroupLeaveEventLabelChatAdded      WAHAWebhookGroupLeaveEvent = "label.chat.added"
	WAHAWebhookGroupLeaveEventLabelChatDeleted    WAHAWebhookGroupLeaveEvent = "label.chat.deleted"
	WAHAWebhookGroupLeaveEventEventResponse       WAHAWebhookGroupLeaveEvent = "event.response"
	WAHAWebhookGroupLeaveEventEventResponseFailed WAHAWebhookGroupLeaveEvent = "event.response.failed"
	WAHAWebhookGroupLeaveEventEngineEvent         WAHAWebhookGroupLeaveEvent = "engine.event"
)

type WAHAWebhookLabelChatAddedEngine string

const (
	WAHAWebhookLabelChatAddedEngineWEBJS WAHAWebhookLabelChatAddedEngine = "WEBJS"
	WAHAWebhookLabelChatAddedEngineWPP   WAHAWebhookLabelChatAddedEngine = "WPP"
	WAHAWebhookLabelChatAddedEngineNOWEB WAHAWebhookLabelChatAddedEngine = "NOWEB"
	WAHAWebhookLabelChatAddedEngineGOWS  WAHAWebhookLabelChatAddedEngine = "GOWS"
)

type WAHAWebhookLabelChatAddedEvent string

const (
	WAHAWebhookLabelChatAddedEventSessionStatus       WAHAWebhookLabelChatAddedEvent = "session.status"
	WAHAWebhookLabelChatAddedEventMessage             WAHAWebhookLabelChatAddedEvent = "message"
	WAHAWebhookLabelChatAddedEventMessageReaction     WAHAWebhookLabelChatAddedEvent = "message.reaction"
	WAHAWebhookLabelChatAddedEventMessageAny          WAHAWebhookLabelChatAddedEvent = "message.any"
	WAHAWebhookLabelChatAddedEventMessageAck          WAHAWebhookLabelChatAddedEvent = "message.ack"
	WAHAWebhookLabelChatAddedEventMessageAckGroup     WAHAWebhookLabelChatAddedEvent = "message.ack.group"
	WAHAWebhookLabelChatAddedEventMessageWaiting      WAHAWebhookLabelChatAddedEvent = "message.waiting"
	WAHAWebhookLabelChatAddedEventMessageRevoked      WAHAWebhookLabelChatAddedEvent = "message.revoked"
	WAHAWebhookLabelChatAddedEventMessageEdited       WAHAWebhookLabelChatAddedEvent = "message.edited"
	WAHAWebhookLabelChatAddedEventStateChange         WAHAWebhookLabelChatAddedEvent = "state.change"
	WAHAWebhookLabelChatAddedEventGroupJoin           WAHAWebhookLabelChatAddedEvent = "group.join"
	WAHAWebhookLabelChatAddedEventGroupLeave          WAHAWebhookLabelChatAddedEvent = "group.leave"
	WAHAWebhookLabelChatAddedEventGroupV2Join         WAHAWebhookLabelChatAddedEvent = "group.v2.join"
	WAHAWebhookLabelChatAddedEventGroupV2Leave        WAHAWebhookLabelChatAddedEvent = "group.v2.leave"
	WAHAWebhookLabelChatAddedEventGroupV2Update       WAHAWebhookLabelChatAddedEvent = "group.v2.update"
	WAHAWebhookLabelChatAddedEventGroupV2Participants WAHAWebhookLabelChatAddedEvent = "group.v2.participants"
	WAHAWebhookLabelChatAddedEventPresenceUpdate      WAHAWebhookLabelChatAddedEvent = "presence.update"
	WAHAWebhookLabelChatAddedEventPollVote            WAHAWebhookLabelChatAddedEvent = "poll.vote"
	WAHAWebhookLabelChatAddedEventPollVoteFailed      WAHAWebhookLabelChatAddedEvent = "poll.vote.failed"
	WAHAWebhookLabelChatAddedEventChatArchive         WAHAWebhookLabelChatAddedEvent = "chat.archive"
	WAHAWebhookLabelChatAddedEventCallReceived        WAHAWebhookLabelChatAddedEvent = "call.received"
	WAHAWebhookLabelChatAddedEventCallAccepted        WAHAWebhookLabelChatAddedEvent = "call.accepted"
	WAHAWebhookLabelChatAddedEventCallRejected        WAHAWebhookLabelChatAddedEvent = "call.rejected"
	WAHAWebhookLabelChatAddedEventLabelUpsert         WAHAWebhookLabelChatAddedEvent = "label.upsert"
	WAHAWebhookLabelChatAddedEventLabelDeleted        WAHAWebhookLabelChatAddedEvent = "label.deleted"
	WAHAWebhookLabelChatAddedEventLabelChatAdded      WAHAWebhookLabelChatAddedEvent = "label.chat.added"
	WAHAWebhookLabelChatAddedEventLabelChatDeleted    WAHAWebhookLabelChatAddedEvent = "label.chat.deleted"
	WAHAWebhookLabelChatAddedEventEventResponse       WAHAWebhookLabelChatAddedEvent = "event.response"
	WAHAWebhookLabelChatAddedEventEventResponseFailed WAHAWebhookLabelChatAddedEvent = "event.response.failed"
	WAHAWebhookLabelChatAddedEventEngineEvent         WAHAWebhookLabelChatAddedEvent = "engine.event"
)

type WAHAWebhookLabelChatDeletedEngine string

const (
	WAHAWebhookLabelChatDeletedEngineWEBJS WAHAWebhookLabelChatDeletedEngine = "WEBJS"
	WAHAWebhookLabelChatDeletedEngineWPP   WAHAWebhookLabelChatDeletedEngine = "WPP"
	WAHAWebhookLabelChatDeletedEngineNOWEB WAHAWebhookLabelChatDeletedEngine = "NOWEB"
	WAHAWebhookLabelChatDeletedEngineGOWS  WAHAWebhookLabelChatDeletedEngine = "GOWS"
)

type WAHAWebhookLabelChatDeletedEvent string

const (
	WAHAWebhookLabelChatDeletedEventSessionStatus       WAHAWebhookLabelChatDeletedEvent = "session.status"
	WAHAWebhookLabelChatDeletedEventMessage             WAHAWebhookLabelChatDeletedEvent = "message"
	WAHAWebhookLabelChatDeletedEventMessageReaction     WAHAWebhookLabelChatDeletedEvent = "message.reaction"
	WAHAWebhookLabelChatDeletedEventMessageAny          WAHAWebhookLabelChatDeletedEvent = "message.any"
	WAHAWebhookLabelChatDeletedEventMessageAck          WAHAWebhookLabelChatDeletedEvent = "message.ack"
	WAHAWebhookLabelChatDeletedEventMessageAckGroup     WAHAWebhookLabelChatDeletedEvent = "message.ack.group"
	WAHAWebhookLabelChatDeletedEventMessageWaiting      WAHAWebhookLabelChatDeletedEvent = "message.waiting"
	WAHAWebhookLabelChatDeletedEventMessageRevoked      WAHAWebhookLabelChatDeletedEvent = "message.revoked"
	WAHAWebhookLabelChatDeletedEventMessageEdited       WAHAWebhookLabelChatDeletedEvent = "message.edited"
	WAHAWebhookLabelChatDeletedEventStateChange         WAHAWebhookLabelChatDeletedEvent = "state.change"
	WAHAWebhookLabelChatDeletedEventGroupJoin           WAHAWebhookLabelChatDeletedEvent = "group.join"
	WAHAWebhookLabelChatDeletedEventGroupLeave          WAHAWebhookLabelChatDeletedEvent = "group.leave"
	WAHAWebhookLabelChatDeletedEventGroupV2Join         WAHAWebhookLabelChatDeletedEvent = "group.v2.join"
	WAHAWebhookLabelChatDeletedEventGroupV2Leave        WAHAWebhookLabelChatDeletedEvent = "group.v2.leave"
	WAHAWebhookLabelChatDeletedEventGroupV2Update       WAHAWebhookLabelChatDeletedEvent = "group.v2.update"
	WAHAWebhookLabelChatDeletedEventGroupV2Participants WAHAWebhookLabelChatDeletedEvent = "group.v2.participants"
	WAHAWebhookLabelChatDeletedEventPresenceUpdate      WAHAWebhookLabelChatDeletedEvent = "presence.update"
	WAHAWebhookLabelChatDeletedEventPollVote            WAHAWebhookLabelChatDeletedEvent = "poll.vote"
	WAHAWebhookLabelChatDeletedEventPollVoteFailed      WAHAWebhookLabelChatDeletedEvent = "poll.vote.failed"
	WAHAWebhookLabelChatDeletedEventChatArchive         WAHAWebhookLabelChatDeletedEvent = "chat.archive"
	WAHAWebhookLabelChatDeletedEventCallReceived        WAHAWebhookLabelChatDeletedEvent = "call.received"
	WAHAWebhookLabelChatDeletedEventCallAccepted        WAHAWebhookLabelChatDeletedEvent = "call.accepted"
	WAHAWebhookLabelChatDeletedEventCallRejected        WAHAWebhookLabelChatDeletedEvent = "call.rejected"
	WAHAWebhookLabelChatDeletedEventLabelUpsert         WAHAWebhookLabelChatDeletedEvent = "label.upsert"
	WAHAWebhookLabelChatDeletedEventLabelDeleted        WAHAWebhookLabelChatDeletedEvent = "label.deleted"
	WAHAWebhookLabelChatDeletedEventLabelChatAdded      WAHAWebhookLabelChatDeletedEvent = "label.chat.added"
	WAHAWebhookLabelChatDeletedEventLabelChatDeleted    WAHAWebhookLabelChatDeletedEvent = "label.chat.deleted"
	WAHAWebhookLabelChatDeletedEventEventResponse       WAHAWebhookLabelChatDeletedEvent = "event.response"
	WAHAWebhookLabelChatDeletedEventEventResponseFailed WAHAWebhookLabelChatDeletedEvent = "event.response.failed"
	WAHAWebhookLabelChatDeletedEventEngineEvent         WAHAWebhookLabelChatDeletedEvent = "engine.event"
)

type WAHAWebhookLabelDeletedEngine string

const (
	WAHAWebhookLabelDeletedEngineWEBJS WAHAWebhookLabelDeletedEngine = "WEBJS"
	WAHAWebhookLabelDeletedEngineWPP   WAHAWebhookLabelDeletedEngine = "WPP"
	WAHAWebhookLabelDeletedEngineNOWEB WAHAWebhookLabelDeletedEngine = "NOWEB"
	WAHAWebhookLabelDeletedEngineGOWS  WAHAWebhookLabelDeletedEngine = "GOWS"
)

type WAHAWebhookLabelDeletedEvent string

const (
	WAHAWebhookLabelDeletedEventSessionStatus       WAHAWebhookLabelDeletedEvent = "session.status"
	WAHAWebhookLabelDeletedEventMessage             WAHAWebhookLabelDeletedEvent = "message"
	WAHAWebhookLabelDeletedEventMessageReaction     WAHAWebhookLabelDeletedEvent = "message.reaction"
	WAHAWebhookLabelDeletedEventMessageAny          WAHAWebhookLabelDeletedEvent = "message.any"
	WAHAWebhookLabelDeletedEventMessageAck          WAHAWebhookLabelDeletedEvent = "message.ack"
	WAHAWebhookLabelDeletedEventMessageAckGroup     WAHAWebhookLabelDeletedEvent = "message.ack.group"
	WAHAWebhookLabelDeletedEventMessageWaiting      WAHAWebhookLabelDeletedEvent = "message.waiting"
	WAHAWebhookLabelDeletedEventMessageRevoked      WAHAWebhookLabelDeletedEvent = "message.revoked"
	WAHAWebhookLabelDeletedEventMessageEdited       WAHAWebhookLabelDeletedEvent = "message.edited"
	WAHAWebhookLabelDeletedEventStateChange         WAHAWebhookLabelDeletedEvent = "state.change"
	WAHAWebhookLabelDeletedEventGroupJoin           WAHAWebhookLabelDeletedEvent = "group.join"
	WAHAWebhookLabelDeletedEventGroupLeave          WAHAWebhookLabelDeletedEvent = "group.leave"
	WAHAWebhookLabelDeletedEventGroupV2Join         WAHAWebhookLabelDeletedEvent = "group.v2.join"
	WAHAWebhookLabelDeletedEventGroupV2Leave        WAHAWebhookLabelDeletedEvent = "group.v2.leave"
	WAHAWebhookLabelDeletedEventGroupV2Update       WAHAWebhookLabelDeletedEvent = "group.v2.update"
	WAHAWebhookLabelDeletedEventGroupV2Participants WAHAWebhookLabelDeletedEvent = "group.v2.participants"
	WAHAWebhookLabelDeletedEventPresenceUpdate      WAHAWebhookLabelDeletedEvent = "presence.update"
	WAHAWebhookLabelDeletedEventPollVote            WAHAWebhookLabelDeletedEvent = "poll.vote"
	WAHAWebhookLabelDeletedEventPollVoteFailed      WAHAWebhookLabelDeletedEvent = "poll.vote.failed"
	WAHAWebhookLabelDeletedEventChatArchive         WAHAWebhookLabelDeletedEvent = "chat.archive"
	WAHAWebhookLabelDeletedEventCallReceived        WAHAWebhookLabelDeletedEvent = "call.received"
	WAHAWebhookLabelDeletedEventCallAccepted        WAHAWebhookLabelDeletedEvent = "call.accepted"
	WAHAWebhookLabelDeletedEventCallRejected        WAHAWebhookLabelDeletedEvent = "call.rejected"
	WAHAWebhookLabelDeletedEventLabelUpsert         WAHAWebhookLabelDeletedEvent = "label.upsert"
	WAHAWebhookLabelDeletedEventLabelDeleted        WAHAWebhookLabelDeletedEvent = "label.deleted"
	WAHAWebhookLabelDeletedEventLabelChatAdded      WAHAWebhookLabelDeletedEvent = "label.chat.added"
	WAHAWebhookLabelDeletedEventLabelChatDeleted    WAHAWebhookLabelDeletedEvent = "label.chat.deleted"
	WAHAWebhookLabelDeletedEventEventResponse       WAHAWebhookLabelDeletedEvent = "event.response"
	WAHAWebhookLabelDeletedEventEventResponseFailed WAHAWebhookLabelDeletedEvent = "event.response.failed"
	WAHAWebhookLabelDeletedEventEngineEvent         WAHAWebhookLabelDeletedEvent = "engine.event"
)

type WAHAWebhookLabelUpsertEngine string

const (
	WAHAWebhookLabelUpsertEngineWEBJS WAHAWebhookLabelUpsertEngine = "WEBJS"
	WAHAWebhookLabelUpsertEngineWPP   WAHAWebhookLabelUpsertEngine = "WPP"
	WAHAWebhookLabelUpsertEngineNOWEB WAHAWebhookLabelUpsertEngine = "NOWEB"
	WAHAWebhookLabelUpsertEngineGOWS  WAHAWebhookLabelUpsertEngine = "GOWS"
)

type WAHAWebhookLabelUpsertEvent string

const (
	WAHAWebhookLabelUpsertEventSessionStatus       WAHAWebhookLabelUpsertEvent = "session.status"
	WAHAWebhookLabelUpsertEventMessage             WAHAWebhookLabelUpsertEvent = "message"
	WAHAWebhookLabelUpsertEventMessageReaction     WAHAWebhookLabelUpsertEvent = "message.reaction"
	WAHAWebhookLabelUpsertEventMessageAny          WAHAWebhookLabelUpsertEvent = "message.any"
	WAHAWebhookLabelUpsertEventMessageAck          WAHAWebhookLabelUpsertEvent = "message.ack"
	WAHAWebhookLabelUpsertEventMessageAckGroup     WAHAWebhookLabelUpsertEvent = "message.ack.group"
	WAHAWebhookLabelUpsertEventMessageWaiting      WAHAWebhookLabelUpsertEvent = "message.waiting"
	WAHAWebhookLabelUpsertEventMessageRevoked      WAHAWebhookLabelUpsertEvent = "message.revoked"
	WAHAWebhookLabelUpsertEventMessageEdited       WAHAWebhookLabelUpsertEvent = "message.edited"
	WAHAWebhookLabelUpsertEventStateChange         WAHAWebhookLabelUpsertEvent = "state.change"
	WAHAWebhookLabelUpsertEventGroupJoin           WAHAWebhookLabelUpsertEvent = "group.join"
	WAHAWebhookLabelUpsertEventGroupLeave          WAHAWebhookLabelUpsertEvent = "group.leave"
	WAHAWebhookLabelUpsertEventGroupV2Join         WAHAWebhookLabelUpsertEvent = "group.v2.join"
	WAHAWebhookLabelUpsertEventGroupV2Leave        WAHAWebhookLabelUpsertEvent = "group.v2.leave"
	WAHAWebhookLabelUpsertEventGroupV2Update       WAHAWebhookLabelUpsertEvent = "group.v2.update"
	WAHAWebhookLabelUpsertEventGroupV2Participants WAHAWebhookLabelUpsertEvent = "group.v2.participants"
	WAHAWebhookLabelUpsertEventPresenceUpdate      WAHAWebhookLabelUpsertEvent = "presence.update"
	WAHAWebhookLabelUpsertEventPollVote            WAHAWebhookLabelUpsertEvent = "poll.vote"
	WAHAWebhookLabelUpsertEventPollVoteFailed      WAHAWebhookLabelUpsertEvent = "poll.vote.failed"
	WAHAWebhookLabelUpsertEventChatArchive         WAHAWebhookLabelUpsertEvent = "chat.archive"
	WAHAWebhookLabelUpsertEventCallReceived        WAHAWebhookLabelUpsertEvent = "call.received"
	WAHAWebhookLabelUpsertEventCallAccepted        WAHAWebhookLabelUpsertEvent = "call.accepted"
	WAHAWebhookLabelUpsertEventCallRejected        WAHAWebhookLabelUpsertEvent = "call.rejected"
	WAHAWebhookLabelUpsertEventLabelUpsert         WAHAWebhookLabelUpsertEvent = "label.upsert"
	WAHAWebhookLabelUpsertEventLabelDeleted        WAHAWebhookLabelUpsertEvent = "label.deleted"
	WAHAWebhookLabelUpsertEventLabelChatAdded      WAHAWebhookLabelUpsertEvent = "label.chat.added"
	WAHAWebhookLabelUpsertEventLabelChatDeleted    WAHAWebhookLabelUpsertEvent = "label.chat.deleted"
	WAHAWebhookLabelUpsertEventEventResponse       WAHAWebhookLabelUpsertEvent = "event.response"
	WAHAWebhookLabelUpsertEventEventResponseFailed WAHAWebhookLabelUpsertEvent = "event.response.failed"
	WAHAWebhookLabelUpsertEventEngineEvent         WAHAWebhookLabelUpsertEvent = "engine.event"
)

type WAHAWebhookMessageAckEngine string

const (
	WAHAWebhookMessageAckEngineWEBJS WAHAWebhookMessageAckEngine = "WEBJS"
	WAHAWebhookMessageAckEngineWPP   WAHAWebhookMessageAckEngine = "WPP"
	WAHAWebhookMessageAckEngineNOWEB WAHAWebhookMessageAckEngine = "NOWEB"
	WAHAWebhookMessageAckEngineGOWS  WAHAWebhookMessageAckEngine = "GOWS"
)

type WAHAWebhookMessageAckEvent string

const (
	WAHAWebhookMessageAckEventSessionStatus       WAHAWebhookMessageAckEvent = "session.status"
	WAHAWebhookMessageAckEventMessage             WAHAWebhookMessageAckEvent = "message"
	WAHAWebhookMessageAckEventMessageReaction     WAHAWebhookMessageAckEvent = "message.reaction"
	WAHAWebhookMessageAckEventMessageAny          WAHAWebhookMessageAckEvent = "message.any"
	WAHAWebhookMessageAckEventMessageAck          WAHAWebhookMessageAckEvent = "message.ack"
	WAHAWebhookMessageAckEventMessageAckGroup     WAHAWebhookMessageAckEvent = "message.ack.group"
	WAHAWebhookMessageAckEventMessageWaiting      WAHAWebhookMessageAckEvent = "message.waiting"
	WAHAWebhookMessageAckEventMessageRevoked      WAHAWebhookMessageAckEvent = "message.revoked"
	WAHAWebhookMessageAckEventMessageEdited       WAHAWebhookMessageAckEvent = "message.edited"
	WAHAWebhookMessageAckEventStateChange         WAHAWebhookMessageAckEvent = "state.change"
	WAHAWebhookMessageAckEventGroupJoin           WAHAWebhookMessageAckEvent = "group.join"
	WAHAWebhookMessageAckEventGroupLeave          WAHAWebhookMessageAckEvent = "group.leave"
	WAHAWebhookMessageAckEventGroupV2Join         WAHAWebhookMessageAckEvent = "group.v2.join"
	WAHAWebhookMessageAckEventGroupV2Leave        WAHAWebhookMessageAckEvent = "group.v2.leave"
	WAHAWebhookMessageAckEventGroupV2Update       WAHAWebhookMessageAckEvent = "group.v2.update"
	WAHAWebhookMessageAckEventGroupV2Participants WAHAWebhookMessageAckEvent = "group.v2.participants"
	WAHAWebhookMessageAckEventPresenceUpdate      WAHAWebhookMessageAckEvent = "presence.update"
	WAHAWebhookMessageAckEventPollVote            WAHAWebhookMessageAckEvent = "poll.vote"
	WAHAWebhookMessageAckEventPollVoteFailed      WAHAWebhookMessageAckEvent = "poll.vote.failed"
	WAHAWebhookMessageAckEventChatArchive         WAHAWebhookMessageAckEvent = "chat.archive"
	WAHAWebhookMessageAckEventCallReceived        WAHAWebhookMessageAckEvent = "call.received"
	WAHAWebhookMessageAckEventCallAccepted        WAHAWebhookMessageAckEvent = "call.accepted"
	WAHAWebhookMessageAckEventCallRejected        WAHAWebhookMessageAckEvent = "call.rejected"
	WAHAWebhookMessageAckEventLabelUpsert         WAHAWebhookMessageAckEvent = "label.upsert"
	WAHAWebhookMessageAckEventLabelDeleted        WAHAWebhookMessageAckEvent = "label.deleted"
	WAHAWebhookMessageAckEventLabelChatAdded      WAHAWebhookMessageAckEvent = "label.chat.added"
	WAHAWebhookMessageAckEventLabelChatDeleted    WAHAWebhookMessageAckEvent = "label.chat.deleted"
	WAHAWebhookMessageAckEventEventResponse       WAHAWebhookMessageAckEvent = "event.response"
	WAHAWebhookMessageAckEventEventResponseFailed WAHAWebhookMessageAckEvent = "event.response.failed"
	WAHAWebhookMessageAckEventEngineEvent         WAHAWebhookMessageAckEvent = "engine.event"
)

type WAHAWebhookMessageAckGroupEngine string

const (
	WAHAWebhookMessageAckGroupEngineWEBJS WAHAWebhookMessageAckGroupEngine = "WEBJS"
	WAHAWebhookMessageAckGroupEngineWPP   WAHAWebhookMessageAckGroupEngine = "WPP"
	WAHAWebhookMessageAckGroupEngineNOWEB WAHAWebhookMessageAckGroupEngine = "NOWEB"
	WAHAWebhookMessageAckGroupEngineGOWS  WAHAWebhookMessageAckGroupEngine = "GOWS"
)

type WAHAWebhookMessageAckGroupEvent string

const (
	WAHAWebhookMessageAckGroupEventSessionStatus       WAHAWebhookMessageAckGroupEvent = "session.status"
	WAHAWebhookMessageAckGroupEventMessage             WAHAWebhookMessageAckGroupEvent = "message"
	WAHAWebhookMessageAckGroupEventMessageReaction     WAHAWebhookMessageAckGroupEvent = "message.reaction"
	WAHAWebhookMessageAckGroupEventMessageAny          WAHAWebhookMessageAckGroupEvent = "message.any"
	WAHAWebhookMessageAckGroupEventMessageAck          WAHAWebhookMessageAckGroupEvent = "message.ack"
	WAHAWebhookMessageAckGroupEventMessageAckGroup     WAHAWebhookMessageAckGroupEvent = "message.ack.group"
	WAHAWebhookMessageAckGroupEventMessageWaiting      WAHAWebhookMessageAckGroupEvent = "message.waiting"
	WAHAWebhookMessageAckGroupEventMessageRevoked      WAHAWebhookMessageAckGroupEvent = "message.revoked"
	WAHAWebhookMessageAckGroupEventMessageEdited       WAHAWebhookMessageAckGroupEvent = "message.edited"
	WAHAWebhookMessageAckGroupEventStateChange         WAHAWebhookMessageAckGroupEvent = "state.change"
	WAHAWebhookMessageAckGroupEventGroupJoin           WAHAWebhookMessageAckGroupEvent = "group.join"
	WAHAWebhookMessageAckGroupEventGroupLeave          WAHAWebhookMessageAckGroupEvent = "group.leave"
	WAHAWebhookMessageAckGroupEventGroupV2Join         WAHAWebhookMessageAckGroupEvent = "group.v2.join"
	WAHAWebhookMessageAckGroupEventGroupV2Leave        WAHAWebhookMessageAckGroupEvent = "group.v2.leave"
	WAHAWebhookMessageAckGroupEventGroupV2Update       WAHAWebhookMessageAckGroupEvent = "group.v2.update"
	WAHAWebhookMessageAckGroupEventGroupV2Participants WAHAWebhookMessageAckGroupEvent = "group.v2.participants"
	WAHAWebhookMessageAckGroupEventPresenceUpdate      WAHAWebhookMessageAckGroupEvent = "presence.update"
	WAHAWebhookMessageAckGroupEventPollVote            WAHAWebhookMessageAckGroupEvent = "poll.vote"
	WAHAWebhookMessageAckGroupEventPollVoteFailed      WAHAWebhookMessageAckGroupEvent = "poll.vote.failed"
	WAHAWebhookMessageAckGroupEventChatArchive         WAHAWebhookMessageAckGroupEvent = "chat.archive"
	WAHAWebhookMessageAckGroupEventCallReceived        WAHAWebhookMessageAckGroupEvent = "call.received"
	WAHAWebhookMessageAckGroupEventCallAccepted        WAHAWebhookMessageAckGroupEvent = "call.accepted"
	WAHAWebhookMessageAckGroupEventCallRejected        WAHAWebhookMessageAckGroupEvent = "call.rejected"
	WAHAWebhookMessageAckGroupEventLabelUpsert         WAHAWebhookMessageAckGroupEvent = "label.upsert"
	WAHAWebhookMessageAckGroupEventLabelDeleted        WAHAWebhookMessageAckGroupEvent = "label.deleted"
	WAHAWebhookMessageAckGroupEventLabelChatAdded      WAHAWebhookMessageAckGroupEvent = "label.chat.added"
	WAHAWebhookMessageAckGroupEventLabelChatDeleted    WAHAWebhookMessageAckGroupEvent = "label.chat.deleted"
	WAHAWebhookMessageAckGroupEventEventResponse       WAHAWebhookMessageAckGroupEvent = "event.response"
	WAHAWebhookMessageAckGroupEventEventResponseFailed WAHAWebhookMessageAckGroupEvent = "event.response.failed"
	WAHAWebhookMessageAckGroupEventEngineEvent         WAHAWebhookMessageAckGroupEvent = "engine.event"
)

type WAHAWebhookMessageAnyEngine string

const (
	WAHAWebhookMessageAnyEngineWEBJS WAHAWebhookMessageAnyEngine = "WEBJS"
	WAHAWebhookMessageAnyEngineWPP   WAHAWebhookMessageAnyEngine = "WPP"
	WAHAWebhookMessageAnyEngineNOWEB WAHAWebhookMessageAnyEngine = "NOWEB"
	WAHAWebhookMessageAnyEngineGOWS  WAHAWebhookMessageAnyEngine = "GOWS"
)

type WAHAWebhookMessageAnyEvent string

const (
	WAHAWebhookMessageAnyEventSessionStatus       WAHAWebhookMessageAnyEvent = "session.status"
	WAHAWebhookMessageAnyEventMessage             WAHAWebhookMessageAnyEvent = "message"
	WAHAWebhookMessageAnyEventMessageReaction     WAHAWebhookMessageAnyEvent = "message.reaction"
	WAHAWebhookMessageAnyEventMessageAny          WAHAWebhookMessageAnyEvent = "message.any"
	WAHAWebhookMessageAnyEventMessageAck          WAHAWebhookMessageAnyEvent = "message.ack"
	WAHAWebhookMessageAnyEventMessageAckGroup     WAHAWebhookMessageAnyEvent = "message.ack.group"
	WAHAWebhookMessageAnyEventMessageWaiting      WAHAWebhookMessageAnyEvent = "message.waiting"
	WAHAWebhookMessageAnyEventMessageRevoked      WAHAWebhookMessageAnyEvent = "message.revoked"
	WAHAWebhookMessageAnyEventMessageEdited       WAHAWebhookMessageAnyEvent = "message.edited"
	WAHAWebhookMessageAnyEventStateChange         WAHAWebhookMessageAnyEvent = "state.change"
	WAHAWebhookMessageAnyEventGroupJoin           WAHAWebhookMessageAnyEvent = "group.join"
	WAHAWebhookMessageAnyEventGroupLeave          WAHAWebhookMessageAnyEvent = "group.leave"
	WAHAWebhookMessageAnyEventGroupV2Join         WAHAWebhookMessageAnyEvent = "group.v2.join"
	WAHAWebhookMessageAnyEventGroupV2Leave        WAHAWebhookMessageAnyEvent = "group.v2.leave"
	WAHAWebhookMessageAnyEventGroupV2Update       WAHAWebhookMessageAnyEvent = "group.v2.update"
	WAHAWebhookMessageAnyEventGroupV2Participants WAHAWebhookMessageAnyEvent = "group.v2.participants"
	WAHAWebhookMessageAnyEventPresenceUpdate      WAHAWebhookMessageAnyEvent = "presence.update"
	WAHAWebhookMessageAnyEventPollVote            WAHAWebhookMessageAnyEvent = "poll.vote"
	WAHAWebhookMessageAnyEventPollVoteFailed      WAHAWebhookMessageAnyEvent = "poll.vote.failed"
	WAHAWebhookMessageAnyEventChatArchive         WAHAWebhookMessageAnyEvent = "chat.archive"
	WAHAWebhookMessageAnyEventCallReceived        WAHAWebhookMessageAnyEvent = "call.received"
	WAHAWebhookMessageAnyEventCallAccepted        WAHAWebhookMessageAnyEvent = "call.accepted"
	WAHAWebhookMessageAnyEventCallRejected        WAHAWebhookMessageAnyEvent = "call.rejected"
	WAHAWebhookMessageAnyEventLabelUpsert         WAHAWebhookMessageAnyEvent = "label.upsert"
	WAHAWebhookMessageAnyEventLabelDeleted        WAHAWebhookMessageAnyEvent = "label.deleted"
	WAHAWebhookMessageAnyEventLabelChatAdded      WAHAWebhookMessageAnyEvent = "label.chat.added"
	WAHAWebhookMessageAnyEventLabelChatDeleted    WAHAWebhookMessageAnyEvent = "label.chat.deleted"
	WAHAWebhookMessageAnyEventEventResponse       WAHAWebhookMessageAnyEvent = "event.response"
	WAHAWebhookMessageAnyEventEventResponseFailed WAHAWebhookMessageAnyEvent = "event.response.failed"
	WAHAWebhookMessageAnyEventEngineEvent         WAHAWebhookMessageAnyEvent = "engine.event"
)

type WAHAWebhookMessageEditedEngine string

const (
	WAHAWebhookMessageEditedEngineWEBJS WAHAWebhookMessageEditedEngine = "WEBJS"
	WAHAWebhookMessageEditedEngineWPP   WAHAWebhookMessageEditedEngine = "WPP"
	WAHAWebhookMessageEditedEngineNOWEB WAHAWebhookMessageEditedEngine = "NOWEB"
	WAHAWebhookMessageEditedEngineGOWS  WAHAWebhookMessageEditedEngine = "GOWS"
)

type WAHAWebhookMessageEditedEvent string

const (
	WAHAWebhookMessageEditedEventSessionStatus       WAHAWebhookMessageEditedEvent = "session.status"
	WAHAWebhookMessageEditedEventMessage             WAHAWebhookMessageEditedEvent = "message"
	WAHAWebhookMessageEditedEventMessageReaction     WAHAWebhookMessageEditedEvent = "message.reaction"
	WAHAWebhookMessageEditedEventMessageAny          WAHAWebhookMessageEditedEvent = "message.any"
	WAHAWebhookMessageEditedEventMessageAck          WAHAWebhookMessageEditedEvent = "message.ack"
	WAHAWebhookMessageEditedEventMessageAckGroup     WAHAWebhookMessageEditedEvent = "message.ack.group"
	WAHAWebhookMessageEditedEventMessageWaiting      WAHAWebhookMessageEditedEvent = "message.waiting"
	WAHAWebhookMessageEditedEventMessageRevoked      WAHAWebhookMessageEditedEvent = "message.revoked"
	WAHAWebhookMessageEditedEventMessageEdited       WAHAWebhookMessageEditedEvent = "message.edited"
	WAHAWebhookMessageEditedEventStateChange         WAHAWebhookMessageEditedEvent = "state.change"
	WAHAWebhookMessageEditedEventGroupJoin           WAHAWebhookMessageEditedEvent = "group.join"
	WAHAWebhookMessageEditedEventGroupLeave          WAHAWebhookMessageEditedEvent = "group.leave"
	WAHAWebhookMessageEditedEventGroupV2Join         WAHAWebhookMessageEditedEvent = "group.v2.join"
	WAHAWebhookMessageEditedEventGroupV2Leave        WAHAWebhookMessageEditedEvent = "group.v2.leave"
	WAHAWebhookMessageEditedEventGroupV2Update       WAHAWebhookMessageEditedEvent = "group.v2.update"
	WAHAWebhookMessageEditedEventGroupV2Participants WAHAWebhookMessageEditedEvent = "group.v2.participants"
	WAHAWebhookMessageEditedEventPresenceUpdate      WAHAWebhookMessageEditedEvent = "presence.update"
	WAHAWebhookMessageEditedEventPollVote            WAHAWebhookMessageEditedEvent = "poll.vote"
	WAHAWebhookMessageEditedEventPollVoteFailed      WAHAWebhookMessageEditedEvent = "poll.vote.failed"
	WAHAWebhookMessageEditedEventChatArchive         WAHAWebhookMessageEditedEvent = "chat.archive"
	WAHAWebhookMessageEditedEventCallReceived        WAHAWebhookMessageEditedEvent = "call.received"
	WAHAWebhookMessageEditedEventCallAccepted        WAHAWebhookMessageEditedEvent = "call.accepted"
	WAHAWebhookMessageEditedEventCallRejected        WAHAWebhookMessageEditedEvent = "call.rejected"
	WAHAWebhookMessageEditedEventLabelUpsert         WAHAWebhookMessageEditedEvent = "label.upsert"
	WAHAWebhookMessageEditedEventLabelDeleted        WAHAWebhookMessageEditedEvent = "label.deleted"
	WAHAWebhookMessageEditedEventLabelChatAdded      WAHAWebhookMessageEditedEvent = "label.chat.added"
	WAHAWebhookMessageEditedEventLabelChatDeleted    WAHAWebhookMessageEditedEvent = "label.chat.deleted"
	WAHAWebhookMessageEditedEventEventResponse       WAHAWebhookMessageEditedEvent = "event.response"
	WAHAWebhookMessageEditedEventEventResponseFailed WAHAWebhookMessageEditedEvent = "event.response.failed"
	WAHAWebhookMessageEditedEventEngineEvent         WAHAWebhookMessageEditedEvent = "engine.event"
)

type WAHAWebhookMessageEngine string

const (
	WAHAWebhookMessageEngineWEBJS WAHAWebhookMessageEngine = "WEBJS"
	WAHAWebhookMessageEngineWPP   WAHAWebhookMessageEngine = "WPP"
	WAHAWebhookMessageEngineNOWEB WAHAWebhookMessageEngine = "NOWEB"
	WAHAWebhookMessageEngineGOWS  WAHAWebhookMessageEngine = "GOWS"
)

type WAHAWebhookMessageEvent string

const (
	WAHAWebhookMessageEventSessionStatus       WAHAWebhookMessageEvent = "session.status"
	WAHAWebhookMessageEventMessage             WAHAWebhookMessageEvent = "message"
	WAHAWebhookMessageEventMessageReaction     WAHAWebhookMessageEvent = "message.reaction"
	WAHAWebhookMessageEventMessageAny          WAHAWebhookMessageEvent = "message.any"
	WAHAWebhookMessageEventMessageAck          WAHAWebhookMessageEvent = "message.ack"
	WAHAWebhookMessageEventMessageAckGroup     WAHAWebhookMessageEvent = "message.ack.group"
	WAHAWebhookMessageEventMessageWaiting      WAHAWebhookMessageEvent = "message.waiting"
	WAHAWebhookMessageEventMessageRevoked      WAHAWebhookMessageEvent = "message.revoked"
	WAHAWebhookMessageEventMessageEdited       WAHAWebhookMessageEvent = "message.edited"
	WAHAWebhookMessageEventStateChange         WAHAWebhookMessageEvent = "state.change"
	WAHAWebhookMessageEventGroupJoin           WAHAWebhookMessageEvent = "group.join"
	WAHAWebhookMessageEventGroupLeave          WAHAWebhookMessageEvent = "group.leave"
	WAHAWebhookMessageEventGroupV2Join         WAHAWebhookMessageEvent = "group.v2.join"
	WAHAWebhookMessageEventGroupV2Leave        WAHAWebhookMessageEvent = "group.v2.leave"
	WAHAWebhookMessageEventGroupV2Update       WAHAWebhookMessageEvent = "group.v2.update"
	WAHAWebhookMessageEventGroupV2Participants WAHAWebhookMessageEvent = "group.v2.participants"
	WAHAWebhookMessageEventPresenceUpdate      WAHAWebhookMessageEvent = "presence.update"
	WAHAWebhookMessageEventPollVote            WAHAWebhookMessageEvent = "poll.vote"
	WAHAWebhookMessageEventPollVoteFailed      WAHAWebhookMessageEvent = "poll.vote.failed"
	WAHAWebhookMessageEventChatArchive         WAHAWebhookMessageEvent = "chat.archive"
	WAHAWebhookMessageEventCallReceived        WAHAWebhookMessageEvent = "call.received"
	WAHAWebhookMessageEventCallAccepted        WAHAWebhookMessageEvent = "call.accepted"
	WAHAWebhookMessageEventCallRejected        WAHAWebhookMessageEvent = "call.rejected"
	WAHAWebhookMessageEventLabelUpsert         WAHAWebhookMessageEvent = "label.upsert"
	WAHAWebhookMessageEventLabelDeleted        WAHAWebhookMessageEvent = "label.deleted"
	WAHAWebhookMessageEventLabelChatAdded      WAHAWebhookMessageEvent = "label.chat.added"
	WAHAWebhookMessageEventLabelChatDeleted    WAHAWebhookMessageEvent = "label.chat.deleted"
	WAHAWebhookMessageEventEventResponse       WAHAWebhookMessageEvent = "event.response"
	WAHAWebhookMessageEventEventResponseFailed WAHAWebhookMessageEvent = "event.response.failed"
	WAHAWebhookMessageEventEngineEvent         WAHAWebhookMessageEvent = "engine.event"
)

type WAHAWebhookMessageReactionEngine string

const (
	WAHAWebhookMessageReactionEngineWEBJS WAHAWebhookMessageReactionEngine = "WEBJS"
	WAHAWebhookMessageReactionEngineWPP   WAHAWebhookMessageReactionEngine = "WPP"
	WAHAWebhookMessageReactionEngineNOWEB WAHAWebhookMessageReactionEngine = "NOWEB"
	WAHAWebhookMessageReactionEngineGOWS  WAHAWebhookMessageReactionEngine = "GOWS"
)

type WAHAWebhookMessageReactionEvent string

const (
	WAHAWebhookMessageReactionEventSessionStatus       WAHAWebhookMessageReactionEvent = "session.status"
	WAHAWebhookMessageReactionEventMessage             WAHAWebhookMessageReactionEvent = "message"
	WAHAWebhookMessageReactionEventMessageReaction     WAHAWebhookMessageReactionEvent = "message.reaction"
	WAHAWebhookMessageReactionEventMessageAny          WAHAWebhookMessageReactionEvent = "message.any"
	WAHAWebhookMessageReactionEventMessageAck          WAHAWebhookMessageReactionEvent = "message.ack"
	WAHAWebhookMessageReactionEventMessageAckGroup     WAHAWebhookMessageReactionEvent = "message.ack.group"
	WAHAWebhookMessageReactionEventMessageWaiting      WAHAWebhookMessageReactionEvent = "message.waiting"
	WAHAWebhookMessageReactionEventMessageRevoked      WAHAWebhookMessageReactionEvent = "message.revoked"
	WAHAWebhookMessageReactionEventMessageEdited       WAHAWebhookMessageReactionEvent = "message.edited"
	WAHAWebhookMessageReactionEventStateChange         WAHAWebhookMessageReactionEvent = "state.change"
	WAHAWebhookMessageReactionEventGroupJoin           WAHAWebhookMessageReactionEvent = "group.join"
	WAHAWebhookMessageReactionEventGroupLeave          WAHAWebhookMessageReactionEvent = "group.leave"
	WAHAWebhookMessageReactionEventGroupV2Join         WAHAWebhookMessageReactionEvent = "group.v2.join"
	WAHAWebhookMessageReactionEventGroupV2Leave        WAHAWebhookMessageReactionEvent = "group.v2.leave"
	WAHAWebhookMessageReactionEventGroupV2Update       WAHAWebhookMessageReactionEvent = "group.v2.update"
	WAHAWebhookMessageReactionEventGroupV2Participants WAHAWebhookMessageReactionEvent = "group.v2.participants"
	WAHAWebhookMessageReactionEventPresenceUpdate      WAHAWebhookMessageReactionEvent = "presence.update"
	WAHAWebhookMessageReactionEventPollVote            WAHAWebhookMessageReactionEvent = "poll.vote"
	WAHAWebhookMessageReactionEventPollVoteFailed      WAHAWebhookMessageReactionEvent = "poll.vote.failed"
	WAHAWebhookMessageReactionEventChatArchive         WAHAWebhookMessageReactionEvent = "chat.archive"
	WAHAWebhookMessageReactionEventCallReceived        WAHAWebhookMessageReactionEvent = "call.received"
	WAHAWebhookMessageReactionEventCallAccepted        WAHAWebhookMessageReactionEvent = "call.accepted"
	WAHAWebhookMessageReactionEventCallRejected        WAHAWebhookMessageReactionEvent = "call.rejected"
	WAHAWebhookMessageReactionEventLabelUpsert         WAHAWebhookMessageReactionEvent = "label.upsert"
	WAHAWebhookMessageReactionEventLabelDeleted        WAHAWebhookMessageReactionEvent = "label.deleted"
	WAHAWebhookMessageReactionEventLabelChatAdded      WAHAWebhookMessageReactionEvent = "label.chat.added"
	WAHAWebhookMessageReactionEventLabelChatDeleted    WAHAWebhookMessageReactionEvent = "label.chat.deleted"
	WAHAWebhookMessageReactionEventEventResponse       WAHAWebhookMessageReactionEvent = "event.response"
	WAHAWebhookMessageReactionEventEventResponseFailed WAHAWebhookMessageReactionEvent = "event.response.failed"
	WAHAWebhookMessageReactionEventEngineEvent         WAHAWebhookMessageReactionEvent = "engine.event"
)

type WAHAWebhookMessageRevokedEngine string

const (
	WAHAWebhookMessageRevokedEngineWEBJS WAHAWebhookMessageRevokedEngine = "WEBJS"
	WAHAWebhookMessageRevokedEngineWPP   WAHAWebhookMessageRevokedEngine = "WPP"
	WAHAWebhookMessageRevokedEngineNOWEB WAHAWebhookMessageRevokedEngine = "NOWEB"
	WAHAWebhookMessageRevokedEngineGOWS  WAHAWebhookMessageRevokedEngine = "GOWS"
)

type WAHAWebhookMessageRevokedEvent string

const (
	WAHAWebhookMessageRevokedEventSessionStatus       WAHAWebhookMessageRevokedEvent = "session.status"
	WAHAWebhookMessageRevokedEventMessage             WAHAWebhookMessageRevokedEvent = "message"
	WAHAWebhookMessageRevokedEventMessageReaction     WAHAWebhookMessageRevokedEvent = "message.reaction"
	WAHAWebhookMessageRevokedEventMessageAny          WAHAWebhookMessageRevokedEvent = "message.any"
	WAHAWebhookMessageRevokedEventMessageAck          WAHAWebhookMessageRevokedEvent = "message.ack"
	WAHAWebhookMessageRevokedEventMessageAckGroup     WAHAWebhookMessageRevokedEvent = "message.ack.group"
	WAHAWebhookMessageRevokedEventMessageWaiting      WAHAWebhookMessageRevokedEvent = "message.waiting"
	WAHAWebhookMessageRevokedEventMessageRevoked      WAHAWebhookMessageRevokedEvent = "message.revoked"
	WAHAWebhookMessageRevokedEventMessageEdited       WAHAWebhookMessageRevokedEvent = "message.edited"
	WAHAWebhookMessageRevokedEventStateChange         WAHAWebhookMessageRevokedEvent = "state.change"
	WAHAWebhookMessageRevokedEventGroupJoin           WAHAWebhookMessageRevokedEvent = "group.join"
	WAHAWebhookMessageRevokedEventGroupLeave          WAHAWebhookMessageRevokedEvent = "group.leave"
	WAHAWebhookMessageRevokedEventGroupV2Join         WAHAWebhookMessageRevokedEvent = "group.v2.join"
	WAHAWebhookMessageRevokedEventGroupV2Leave        WAHAWebhookMessageRevokedEvent = "group.v2.leave"
	WAHAWebhookMessageRevokedEventGroupV2Update       WAHAWebhookMessageRevokedEvent = "group.v2.update"
	WAHAWebhookMessageRevokedEventGroupV2Participants WAHAWebhookMessageRevokedEvent = "group.v2.participants"
	WAHAWebhookMessageRevokedEventPresenceUpdate      WAHAWebhookMessageRevokedEvent = "presence.update"
	WAHAWebhookMessageRevokedEventPollVote            WAHAWebhookMessageRevokedEvent = "poll.vote"
	WAHAWebhookMessageRevokedEventPollVoteFailed      WAHAWebhookMessageRevokedEvent = "poll.vote.failed"
	WAHAWebhookMessageRevokedEventChatArchive         WAHAWebhookMessageRevokedEvent = "chat.archive"
	WAHAWebhookMessageRevokedEventCallReceived        WAHAWebhookMessageRevokedEvent = "call.received"
	WAHAWebhookMessageRevokedEventCallAccepted        WAHAWebhookMessageRevokedEvent = "call.accepted"
	WAHAWebhookMessageRevokedEventCallRejected        WAHAWebhookMessageRevokedEvent = "call.rejected"
	WAHAWebhookMessageRevokedEventLabelUpsert         WAHAWebhookMessageRevokedEvent = "label.upsert"
	WAHAWebhookMessageRevokedEventLabelDeleted        WAHAWebhookMessageRevokedEvent = "label.deleted"
	WAHAWebhookMessageRevokedEventLabelChatAdded      WAHAWebhookMessageRevokedEvent = "label.chat.added"
	WAHAWebhookMessageRevokedEventLabelChatDeleted    WAHAWebhookMessageRevokedEvent = "label.chat.deleted"
	WAHAWebhookMessageRevokedEventEventResponse       WAHAWebhookMessageRevokedEvent = "event.response"
	WAHAWebhookMessageRevokedEventEventResponseFailed WAHAWebhookMessageRevokedEvent = "event.response.failed"
	WAHAWebhookMessageRevokedEventEngineEvent         WAHAWebhookMessageRevokedEvent = "engine.event"
)

type WAHAWebhookPollVoteEngine string

const (
	WAHAWebhookPollVoteEngineWEBJS WAHAWebhookPollVoteEngine = "WEBJS"
	WAHAWebhookPollVoteEngineWPP   WAHAWebhookPollVoteEngine = "WPP"
	WAHAWebhookPollVoteEngineNOWEB WAHAWebhookPollVoteEngine = "NOWEB"
	WAHAWebhookPollVoteEngineGOWS  WAHAWebhookPollVoteEngine = "GOWS"
)

type WAHAWebhookPollVoteEvent string

const (
	WAHAWebhookPollVoteEventSessionStatus       WAHAWebhookPollVoteEvent = "session.status"
	WAHAWebhookPollVoteEventMessage             WAHAWebhookPollVoteEvent = "message"
	WAHAWebhookPollVoteEventMessageReaction     WAHAWebhookPollVoteEvent = "message.reaction"
	WAHAWebhookPollVoteEventMessageAny          WAHAWebhookPollVoteEvent = "message.any"
	WAHAWebhookPollVoteEventMessageAck          WAHAWebhookPollVoteEvent = "message.ack"
	WAHAWebhookPollVoteEventMessageAckGroup     WAHAWebhookPollVoteEvent = "message.ack.group"
	WAHAWebhookPollVoteEventMessageWaiting      WAHAWebhookPollVoteEvent = "message.waiting"
	WAHAWebhookPollVoteEventMessageRevoked      WAHAWebhookPollVoteEvent = "message.revoked"
	WAHAWebhookPollVoteEventMessageEdited       WAHAWebhookPollVoteEvent = "message.edited"
	WAHAWebhookPollVoteEventStateChange         WAHAWebhookPollVoteEvent = "state.change"
	WAHAWebhookPollVoteEventGroupJoin           WAHAWebhookPollVoteEvent = "group.join"
	WAHAWebhookPollVoteEventGroupLeave          WAHAWebhookPollVoteEvent = "group.leave"
	WAHAWebhookPollVoteEventGroupV2Join         WAHAWebhookPollVoteEvent = "group.v2.join"
	WAHAWebhookPollVoteEventGroupV2Leave        WAHAWebhookPollVoteEvent = "group.v2.leave"
	WAHAWebhookPollVoteEventGroupV2Update       WAHAWebhookPollVoteEvent = "group.v2.update"
	WAHAWebhookPollVoteEventGroupV2Participants WAHAWebhookPollVoteEvent = "group.v2.participants"
	WAHAWebhookPollVoteEventPresenceUpdate      WAHAWebhookPollVoteEvent = "presence.update"
	WAHAWebhookPollVoteEventPollVote            WAHAWebhookPollVoteEvent = "poll.vote"
	WAHAWebhookPollVoteEventPollVoteFailed      WAHAWebhookPollVoteEvent = "poll.vote.failed"
	WAHAWebhookPollVoteEventChatArchive         WAHAWebhookPollVoteEvent = "chat.archive"
	WAHAWebhookPollVoteEventCallReceived        WAHAWebhookPollVoteEvent = "call.received"
	WAHAWebhookPollVoteEventCallAccepted        WAHAWebhookPollVoteEvent = "call.accepted"
	WAHAWebhookPollVoteEventCallRejected        WAHAWebhookPollVoteEvent = "call.rejected"
	WAHAWebhookPollVoteEventLabelUpsert         WAHAWebhookPollVoteEvent = "label.upsert"
	WAHAWebhookPollVoteEventLabelDeleted        WAHAWebhookPollVoteEvent = "label.deleted"
	WAHAWebhookPollVoteEventLabelChatAdded      WAHAWebhookPollVoteEvent = "label.chat.added"
	WAHAWebhookPollVoteEventLabelChatDeleted    WAHAWebhookPollVoteEvent = "label.chat.deleted"
	WAHAWebhookPollVoteEventEventResponse       WAHAWebhookPollVoteEvent = "event.response"
	WAHAWebhookPollVoteEventEventResponseFailed WAHAWebhookPollVoteEvent = "event.response.failed"
	WAHAWebhookPollVoteEventEngineEvent         WAHAWebhookPollVoteEvent = "engine.event"
)

type WAHAWebhookPollVoteFailedEngine string

const (
	WAHAWebhookPollVoteFailedEngineWEBJS WAHAWebhookPollVoteFailedEngine = "WEBJS"
	WAHAWebhookPollVoteFailedEngineWPP   WAHAWebhookPollVoteFailedEngine = "WPP"
	WAHAWebhookPollVoteFailedEngineNOWEB WAHAWebhookPollVoteFailedEngine = "NOWEB"
	WAHAWebhookPollVoteFailedEngineGOWS  WAHAWebhookPollVoteFailedEngine = "GOWS"
)

type WAHAWebhookPollVoteFailedEvent string

const (
	WAHAWebhookPollVoteFailedEventSessionStatus       WAHAWebhookPollVoteFailedEvent = "session.status"
	WAHAWebhookPollVoteFailedEventMessage             WAHAWebhookPollVoteFailedEvent = "message"
	WAHAWebhookPollVoteFailedEventMessageReaction     WAHAWebhookPollVoteFailedEvent = "message.reaction"
	WAHAWebhookPollVoteFailedEventMessageAny          WAHAWebhookPollVoteFailedEvent = "message.any"
	WAHAWebhookPollVoteFailedEventMessageAck          WAHAWebhookPollVoteFailedEvent = "message.ack"
	WAHAWebhookPollVoteFailedEventMessageAckGroup     WAHAWebhookPollVoteFailedEvent = "message.ack.group"
	WAHAWebhookPollVoteFailedEventMessageWaiting      WAHAWebhookPollVoteFailedEvent = "message.waiting"
	WAHAWebhookPollVoteFailedEventMessageRevoked      WAHAWebhookPollVoteFailedEvent = "message.revoked"
	WAHAWebhookPollVoteFailedEventMessageEdited       WAHAWebhookPollVoteFailedEvent = "message.edited"
	WAHAWebhookPollVoteFailedEventStateChange         WAHAWebhookPollVoteFailedEvent = "state.change"
	WAHAWebhookPollVoteFailedEventGroupJoin           WAHAWebhookPollVoteFailedEvent = "group.join"
	WAHAWebhookPollVoteFailedEventGroupLeave          WAHAWebhookPollVoteFailedEvent = "group.leave"
	WAHAWebhookPollVoteFailedEventGroupV2Join         WAHAWebhookPollVoteFailedEvent = "group.v2.join"
	WAHAWebhookPollVoteFailedEventGroupV2Leave        WAHAWebhookPollVoteFailedEvent = "group.v2.leave"
	WAHAWebhookPollVoteFailedEventGroupV2Update       WAHAWebhookPollVoteFailedEvent = "group.v2.update"
	WAHAWebhookPollVoteFailedEventGroupV2Participants WAHAWebhookPollVoteFailedEvent = "group.v2.participants"
	WAHAWebhookPollVoteFailedEventPresenceUpdate      WAHAWebhookPollVoteFailedEvent = "presence.update"
	WAHAWebhookPollVoteFailedEventPollVote            WAHAWebhookPollVoteFailedEvent = "poll.vote"
	WAHAWebhookPollVoteFailedEventPollVoteFailed      WAHAWebhookPollVoteFailedEvent = "poll.vote.failed"
	WAHAWebhookPollVoteFailedEventChatArchive         WAHAWebhookPollVoteFailedEvent = "chat.archive"
	WAHAWebhookPollVoteFailedEventCallReceived        WAHAWebhookPollVoteFailedEvent = "call.received"
	WAHAWebhookPollVoteFailedEventCallAccepted        WAHAWebhookPollVoteFailedEvent = "call.accepted"
	WAHAWebhookPollVoteFailedEventCallRejected        WAHAWebhookPollVoteFailedEvent = "call.rejected"
	WAHAWebhookPollVoteFailedEventLabelUpsert         WAHAWebhookPollVoteFailedEvent = "label.upsert"
	WAHAWebhookPollVoteFailedEventLabelDeleted        WAHAWebhookPollVoteFailedEvent = "label.deleted"
	WAHAWebhookPollVoteFailedEventLabelChatAdded      WAHAWebhookPollVoteFailedEvent = "label.chat.added"
	WAHAWebhookPollVoteFailedEventLabelChatDeleted    WAHAWebhookPollVoteFailedEvent = "label.chat.deleted"
	WAHAWebhookPollVoteFailedEventEventResponse       WAHAWebhookPollVoteFailedEvent = "event.response"
	WAHAWebhookPollVoteFailedEventEventResponseFailed WAHAWebhookPollVoteFailedEvent = "event.response.failed"
	WAHAWebhookPollVoteFailedEventEngineEvent         WAHAWebhookPollVoteFailedEvent = "engine.event"
)

type WAHAWebhookPresenceUpdateEngine string

const (
	WAHAWebhookPresenceUpdateEngineWEBJS WAHAWebhookPresenceUpdateEngine = "WEBJS"
	WAHAWebhookPresenceUpdateEngineWPP   WAHAWebhookPresenceUpdateEngine = "WPP"
	WAHAWebhookPresenceUpdateEngineNOWEB WAHAWebhookPresenceUpdateEngine = "NOWEB"
	WAHAWebhookPresenceUpdateEngineGOWS  WAHAWebhookPresenceUpdateEngine = "GOWS"
)

type WAHAWebhookPresenceUpdateEvent string

const (
	WAHAWebhookPresenceUpdateEventSessionStatus       WAHAWebhookPresenceUpdateEvent = "session.status"
	WAHAWebhookPresenceUpdateEventMessage             WAHAWebhookPresenceUpdateEvent = "message"
	WAHAWebhookPresenceUpdateEventMessageReaction     WAHAWebhookPresenceUpdateEvent = "message.reaction"
	WAHAWebhookPresenceUpdateEventMessageAny          WAHAWebhookPresenceUpdateEvent = "message.any"
	WAHAWebhookPresenceUpdateEventMessageAck          WAHAWebhookPresenceUpdateEvent = "message.ack"
	WAHAWebhookPresenceUpdateEventMessageAckGroup     WAHAWebhookPresenceUpdateEvent = "message.ack.group"
	WAHAWebhookPresenceUpdateEventMessageWaiting      WAHAWebhookPresenceUpdateEvent = "message.waiting"
	WAHAWebhookPresenceUpdateEventMessageRevoked      WAHAWebhookPresenceUpdateEvent = "message.revoked"
	WAHAWebhookPresenceUpdateEventMessageEdited       WAHAWebhookPresenceUpdateEvent = "message.edited"
	WAHAWebhookPresenceUpdateEventStateChange         WAHAWebhookPresenceUpdateEvent = "state.change"
	WAHAWebhookPresenceUpdateEventGroupJoin           WAHAWebhookPresenceUpdateEvent = "group.join"
	WAHAWebhookPresenceUpdateEventGroupLeave          WAHAWebhookPresenceUpdateEvent = "group.leave"
	WAHAWebhookPresenceUpdateEventGroupV2Join         WAHAWebhookPresenceUpdateEvent = "group.v2.join"
	WAHAWebhookPresenceUpdateEventGroupV2Leave        WAHAWebhookPresenceUpdateEvent = "group.v2.leave"
	WAHAWebhookPresenceUpdateEventGroupV2Update       WAHAWebhookPresenceUpdateEvent = "group.v2.update"
	WAHAWebhookPresenceUpdateEventGroupV2Participants WAHAWebhookPresenceUpdateEvent = "group.v2.participants"
	WAHAWebhookPresenceUpdateEventPresenceUpdate      WAHAWebhookPresenceUpdateEvent = "presence.update"
	WAHAWebhookPresenceUpdateEventPollVote            WAHAWebhookPresenceUpdateEvent = "poll.vote"
	WAHAWebhookPresenceUpdateEventPollVoteFailed      WAHAWebhookPresenceUpdateEvent = "poll.vote.failed"
	WAHAWebhookPresenceUpdateEventChatArchive         WAHAWebhookPresenceUpdateEvent = "chat.archive"
	WAHAWebhookPresenceUpdateEventCallReceived        WAHAWebhookPresenceUpdateEvent = "call.received"
	WAHAWebhookPresenceUpdateEventCallAccepted        WAHAWebhookPresenceUpdateEvent = "call.accepted"
	WAHAWebhookPresenceUpdateEventCallRejected        WAHAWebhookPresenceUpdateEvent = "call.rejected"
	WAHAWebhookPresenceUpdateEventLabelUpsert         WAHAWebhookPresenceUpdateEvent = "label.upsert"
	WAHAWebhookPresenceUpdateEventLabelDeleted        WAHAWebhookPresenceUpdateEvent = "label.deleted"
	WAHAWebhookPresenceUpdateEventLabelChatAdded      WAHAWebhookPresenceUpdateEvent = "label.chat.added"
	WAHAWebhookPresenceUpdateEventLabelChatDeleted    WAHAWebhookPresenceUpdateEvent = "label.chat.deleted"
	WAHAWebhookPresenceUpdateEventEventResponse       WAHAWebhookPresenceUpdateEvent = "event.response"
	WAHAWebhookPresenceUpdateEventEventResponseFailed WAHAWebhookPresenceUpdateEvent = "event.response.failed"
	WAHAWebhookPresenceUpdateEventEngineEvent         WAHAWebhookPresenceUpdateEvent = "engine.event"
)

type WAHAWebhookSessionStatusEngine string

const (
	WAHAWebhookSessionStatusEngineWEBJS WAHAWebhookSessionStatusEngine = "WEBJS"
	WAHAWebhookSessionStatusEngineWPP   WAHAWebhookSessionStatusEngine = "WPP"
	WAHAWebhookSessionStatusEngineNOWEB WAHAWebhookSessionStatusEngine = "NOWEB"
	WAHAWebhookSessionStatusEngineGOWS  WAHAWebhookSessionStatusEngine = "GOWS"
)

type WAHAWebhookSessionStatusEvent string

const (
	WAHAWebhookSessionStatusEventSessionStatus       WAHAWebhookSessionStatusEvent = "session.status"
	WAHAWebhookSessionStatusEventMessage             WAHAWebhookSessionStatusEvent = "message"
	WAHAWebhookSessionStatusEventMessageReaction     WAHAWebhookSessionStatusEvent = "message.reaction"
	WAHAWebhookSessionStatusEventMessageAny          WAHAWebhookSessionStatusEvent = "message.any"
	WAHAWebhookSessionStatusEventMessageAck          WAHAWebhookSessionStatusEvent = "message.ack"
	WAHAWebhookSessionStatusEventMessageAckGroup     WAHAWebhookSessionStatusEvent = "message.ack.group"
	WAHAWebhookSessionStatusEventMessageWaiting      WAHAWebhookSessionStatusEvent = "message.waiting"
	WAHAWebhookSessionStatusEventMessageRevoked      WAHAWebhookSessionStatusEvent = "message.revoked"
	WAHAWebhookSessionStatusEventMessageEdited       WAHAWebhookSessionStatusEvent = "message.edited"
	WAHAWebhookSessionStatusEventStateChange         WAHAWebhookSessionStatusEvent = "state.change"
	WAHAWebhookSessionStatusEventGroupJoin           WAHAWebhookSessionStatusEvent = "group.join"
	WAHAWebhookSessionStatusEventGroupLeave          WAHAWebhookSessionStatusEvent = "group.leave"
	WAHAWebhookSessionStatusEventGroupV2Join         WAHAWebhookSessionStatusEvent = "group.v2.join"
	WAHAWebhookSessionStatusEventGroupV2Leave        WAHAWebhookSessionStatusEvent = "group.v2.leave"
	WAHAWebhookSessionStatusEventGroupV2Update       WAHAWebhookSessionStatusEvent = "group.v2.update"
	WAHAWebhookSessionStatusEventGroupV2Participants WAHAWebhookSessionStatusEvent = "group.v2.participants"
	WAHAWebhookSessionStatusEventPresenceUpdate      WAHAWebhookSessionStatusEvent = "presence.update"
	WAHAWebhookSessionStatusEventPollVote            WAHAWebhookSessionStatusEvent = "poll.vote"
	WAHAWebhookSessionStatusEventPollVoteFailed      WAHAWebhookSessionStatusEvent = "poll.vote.failed"
	WAHAWebhookSessionStatusEventChatArchive         WAHAWebhookSessionStatusEvent = "chat.archive"
	WAHAWebhookSessionStatusEventCallReceived        WAHAWebhookSessionStatusEvent = "call.received"
	WAHAWebhookSessionStatusEventCallAccepted        WAHAWebhookSessionStatusEvent = "call.accepted"
	WAHAWebhookSessionStatusEventCallRejected        WAHAWebhookSessionStatusEvent = "call.rejected"
	WAHAWebhookSessionStatusEventLabelUpsert         WAHAWebhookSessionStatusEvent = "label.upsert"
	WAHAWebhookSessionStatusEventLabelDeleted        WAHAWebhookSessionStatusEvent = "label.deleted"
	WAHAWebhookSessionStatusEventLabelChatAdded      WAHAWebhookSessionStatusEvent = "label.chat.added"
	WAHAWebhookSessionStatusEventLabelChatDeleted    WAHAWebhookSessionStatusEvent = "label.chat.deleted"
	WAHAWebhookSessionStatusEventEventResponse       WAHAWebhookSessionStatusEvent = "event.response"
	WAHAWebhookSessionStatusEventEventResponseFailed WAHAWebhookSessionStatusEvent = "event.response.failed"
	WAHAWebhookSessionStatusEventEngineEvent         WAHAWebhookSessionStatusEvent = "engine.event"
)

type WAHAWebhookStateChangeEngine string

const (
	WAHAWebhookStateChangeEngineWEBJS WAHAWebhookStateChangeEngine = "WEBJS"
	WAHAWebhookStateChangeEngineWPP   WAHAWebhookStateChangeEngine = "WPP"
	WAHAWebhookStateChangeEngineNOWEB WAHAWebhookStateChangeEngine = "NOWEB"
	WAHAWebhookStateChangeEngineGOWS  WAHAWebhookStateChangeEngine = "GOWS"
)

type WAHAWebhookStateChangeEvent string

const (
	WAHAWebhookStateChangeEventSessionStatus       WAHAWebhookStateChangeEvent = "session.status"
	WAHAWebhookStateChangeEventMessage             WAHAWebhookStateChangeEvent = "message"
	WAHAWebhookStateChangeEventMessageReaction     WAHAWebhookStateChangeEvent = "message.reaction"
	WAHAWebhookStateChangeEventMessageAny          WAHAWebhookStateChangeEvent = "message.any"
	WAHAWebhookStateChangeEventMessageAck          WAHAWebhookStateChangeEvent = "message.ack"
	WAHAWebhookStateChangeEventMessageAckGroup     WAHAWebhookStateChangeEvent = "message.ack.group"
	WAHAWebhookStateChangeEventMessageWaiting      WAHAWebhookStateChangeEvent = "message.waiting"
	WAHAWebhookStateChangeEventMessageRevoked      WAHAWebhookStateChangeEvent = "message.revoked"
	WAHAWebhookStateChangeEventMessageEdited       WAHAWebhookStateChangeEvent = "message.edited"
	WAHAWebhookStateChangeEventStateChange         WAHAWebhookStateChangeEvent = "state.change"
	WAHAWebhookStateChangeEventGroupJoin           WAHAWebhookStateChangeEvent = "group.join"
	WAHAWebhookStateChangeEventGroupLeave          WAHAWebhookStateChangeEvent = "group.leave"
	WAHAWebhookStateChangeEventGroupV2Join         WAHAWebhookStateChangeEvent = "group.v2.join"
	WAHAWebhookStateChangeEventGroupV2Leave        WAHAWebhookStateChangeEvent = "group.v2.leave"
	WAHAWebhookStateChangeEventGroupV2Update       WAHAWebhookStateChangeEvent = "group.v2.update"
	WAHAWebhookStateChangeEventGroupV2Participants WAHAWebhookStateChangeEvent = "group.v2.participants"
	WAHAWebhookStateChangeEventPresenceUpdate      WAHAWebhookStateChangeEvent = "presence.update"
	WAHAWebhookStateChangeEventPollVote            WAHAWebhookStateChangeEvent = "poll.vote"
	WAHAWebhookStateChangeEventPollVoteFailed      WAHAWebhookStateChangeEvent = "poll.vote.failed"
	WAHAWebhookStateChangeEventChatArchive         WAHAWebhookStateChangeEvent = "chat.archive"
	WAHAWebhookStateChangeEventCallReceived        WAHAWebhookStateChangeEvent = "call.received"
	WAHAWebhookStateChangeEventCallAccepted        WAHAWebhookStateChangeEvent = "call.accepted"
	WAHAWebhookStateChangeEventCallRejected        WAHAWebhookStateChangeEvent = "call.rejected"
	WAHAWebhookStateChangeEventLabelUpsert         WAHAWebhookStateChangeEvent = "label.upsert"
	WAHAWebhookStateChangeEventLabelDeleted        WAHAWebhookStateChangeEvent = "label.deleted"
	WAHAWebhookStateChangeEventLabelChatAdded      WAHAWebhookStateChangeEvent = "label.chat.added"
	WAHAWebhookStateChangeEventLabelChatDeleted    WAHAWebhookStateChangeEvent = "label.chat.deleted"
	WAHAWebhookStateChangeEventEventResponse       WAHAWebhookStateChangeEvent = "event.response"
	WAHAWebhookStateChangeEventEventResponseFailed WAHAWebhookStateChangeEvent = "event.response.failed"
	WAHAWebhookStateChangeEventEngineEvent         WAHAWebhookStateChangeEvent = "engine.event"
)

type WAMessageAck float64

const (
	WAMessageAckValue1  WAMessageAck = -1
	WAMessageAckValue0  WAMessageAck = 0
	WAMessageAckValue12 WAMessageAck = 1
	WAMessageAckValue2  WAMessageAck = 2
	WAMessageAckValue3  WAMessageAck = 3
	WAMessageAckValue4  WAMessageAck = 4
)

type WAMessageAckBodyAck float64

const (
	WAMessageAckBodyAckValue1  WAMessageAckBodyAck = -1
	WAMessageAckBodyAckValue0  WAMessageAckBodyAck = 0
	WAMessageAckBodyAckValue12 WAMessageAckBodyAck = 1
	WAMessageAckBodyAckValue2  WAMessageAckBodyAck = 2
	WAMessageAckBodyAckValue3  WAMessageAckBodyAck = 3
	WAMessageAckBodyAckValue4  WAMessageAckBodyAck = 4
)

type WAMessageEditedBodyAck float64

const (
	WAMessageEditedBodyAckValue1  WAMessageEditedBodyAck = -1
	WAMessageEditedBodyAckValue0  WAMessageEditedBodyAck = 0
	WAMessageEditedBodyAckValue12 WAMessageEditedBodyAck = 1
	WAMessageEditedBodyAckValue2  WAMessageEditedBodyAck = 2
	WAMessageEditedBodyAckValue3  WAMessageEditedBodyAck = 3
	WAMessageEditedBodyAckValue4  WAMessageEditedBodyAck = 4
)

type WAMessageEditedBodySource string

const (
	WAMessageEditedBodySourceAPI WAMessageEditedBodySource = "api"
	WAMessageEditedBodySourceApp WAMessageEditedBodySource = "app"
)

type WAMessageReactionSource string

const (
	WAMessageReactionSourceAPI WAMessageReactionSource = "api"
	WAMessageReactionSourceApp WAMessageReactionSource = "app"
)

type WAMessageSource string

const (
	WAMessageSourceAPI WAMessageSource = "api"
	WAMessageSourceApp WAMessageSource = "app"
)

type WASessionStatusBodyStatus string

const (
	WASessionStatusBodyStatusSTOPPED                     WASessionStatusBodyStatus = "STOPPED"
	WASessionStatusBodyStatusSTARTING                    WASessionStatusBodyStatus = "STARTING"
	WASessionStatusBodyStatusSCANQRCODE                  WASessionStatusBodyStatus = "SCAN_QR_CODE"
	WASessionStatusBodyStatusPASSKEYREQUIRED             WASessionStatusBodyStatus = "PASSKEY_REQUIRED"
	WASessionStatusBodyStatusPASSKEYCONFIRMATIONREQUIRED WASessionStatusBodyStatus = "PASSKEY_CONFIRMATION_REQUIRED"
	WASessionStatusBodyStatusWORKING                     WASessionStatusBodyStatus = "WORKING"
	WASessionStatusBodyStatusFAILED                      WASessionStatusBodyStatus = "FAILED"
)

type WebhookGroupV2JoinEngine string

const (
	WebhookGroupV2JoinEngineWEBJS WebhookGroupV2JoinEngine = "WEBJS"
	WebhookGroupV2JoinEngineWPP   WebhookGroupV2JoinEngine = "WPP"
	WebhookGroupV2JoinEngineNOWEB WebhookGroupV2JoinEngine = "NOWEB"
	WebhookGroupV2JoinEngineGOWS  WebhookGroupV2JoinEngine = "GOWS"
)

type WebhookGroupV2JoinEvent string

const (
	WebhookGroupV2JoinEventSessionStatus       WebhookGroupV2JoinEvent = "session.status"
	WebhookGroupV2JoinEventMessage             WebhookGroupV2JoinEvent = "message"
	WebhookGroupV2JoinEventMessageReaction     WebhookGroupV2JoinEvent = "message.reaction"
	WebhookGroupV2JoinEventMessageAny          WebhookGroupV2JoinEvent = "message.any"
	WebhookGroupV2JoinEventMessageAck          WebhookGroupV2JoinEvent = "message.ack"
	WebhookGroupV2JoinEventMessageAckGroup     WebhookGroupV2JoinEvent = "message.ack.group"
	WebhookGroupV2JoinEventMessageWaiting      WebhookGroupV2JoinEvent = "message.waiting"
	WebhookGroupV2JoinEventMessageRevoked      WebhookGroupV2JoinEvent = "message.revoked"
	WebhookGroupV2JoinEventMessageEdited       WebhookGroupV2JoinEvent = "message.edited"
	WebhookGroupV2JoinEventStateChange         WebhookGroupV2JoinEvent = "state.change"
	WebhookGroupV2JoinEventGroupJoin           WebhookGroupV2JoinEvent = "group.join"
	WebhookGroupV2JoinEventGroupLeave          WebhookGroupV2JoinEvent = "group.leave"
	WebhookGroupV2JoinEventGroupV2Join         WebhookGroupV2JoinEvent = "group.v2.join"
	WebhookGroupV2JoinEventGroupV2Leave        WebhookGroupV2JoinEvent = "group.v2.leave"
	WebhookGroupV2JoinEventGroupV2Update       WebhookGroupV2JoinEvent = "group.v2.update"
	WebhookGroupV2JoinEventGroupV2Participants WebhookGroupV2JoinEvent = "group.v2.participants"
	WebhookGroupV2JoinEventPresenceUpdate      WebhookGroupV2JoinEvent = "presence.update"
	WebhookGroupV2JoinEventPollVote            WebhookGroupV2JoinEvent = "poll.vote"
	WebhookGroupV2JoinEventPollVoteFailed      WebhookGroupV2JoinEvent = "poll.vote.failed"
	WebhookGroupV2JoinEventChatArchive         WebhookGroupV2JoinEvent = "chat.archive"
	WebhookGroupV2JoinEventCallReceived        WebhookGroupV2JoinEvent = "call.received"
	WebhookGroupV2JoinEventCallAccepted        WebhookGroupV2JoinEvent = "call.accepted"
	WebhookGroupV2JoinEventCallRejected        WebhookGroupV2JoinEvent = "call.rejected"
	WebhookGroupV2JoinEventLabelUpsert         WebhookGroupV2JoinEvent = "label.upsert"
	WebhookGroupV2JoinEventLabelDeleted        WebhookGroupV2JoinEvent = "label.deleted"
	WebhookGroupV2JoinEventLabelChatAdded      WebhookGroupV2JoinEvent = "label.chat.added"
	WebhookGroupV2JoinEventLabelChatDeleted    WebhookGroupV2JoinEvent = "label.chat.deleted"
	WebhookGroupV2JoinEventEventResponse       WebhookGroupV2JoinEvent = "event.response"
	WebhookGroupV2JoinEventEventResponseFailed WebhookGroupV2JoinEvent = "event.response.failed"
	WebhookGroupV2JoinEventEngineEvent         WebhookGroupV2JoinEvent = "engine.event"
)

type WebhookGroupV2LeaveEngine string

const (
	WebhookGroupV2LeaveEngineWEBJS WebhookGroupV2LeaveEngine = "WEBJS"
	WebhookGroupV2LeaveEngineWPP   WebhookGroupV2LeaveEngine = "WPP"
	WebhookGroupV2LeaveEngineNOWEB WebhookGroupV2LeaveEngine = "NOWEB"
	WebhookGroupV2LeaveEngineGOWS  WebhookGroupV2LeaveEngine = "GOWS"
)

type WebhookGroupV2LeaveEvent string

const (
	WebhookGroupV2LeaveEventSessionStatus       WebhookGroupV2LeaveEvent = "session.status"
	WebhookGroupV2LeaveEventMessage             WebhookGroupV2LeaveEvent = "message"
	WebhookGroupV2LeaveEventMessageReaction     WebhookGroupV2LeaveEvent = "message.reaction"
	WebhookGroupV2LeaveEventMessageAny          WebhookGroupV2LeaveEvent = "message.any"
	WebhookGroupV2LeaveEventMessageAck          WebhookGroupV2LeaveEvent = "message.ack"
	WebhookGroupV2LeaveEventMessageAckGroup     WebhookGroupV2LeaveEvent = "message.ack.group"
	WebhookGroupV2LeaveEventMessageWaiting      WebhookGroupV2LeaveEvent = "message.waiting"
	WebhookGroupV2LeaveEventMessageRevoked      WebhookGroupV2LeaveEvent = "message.revoked"
	WebhookGroupV2LeaveEventMessageEdited       WebhookGroupV2LeaveEvent = "message.edited"
	WebhookGroupV2LeaveEventStateChange         WebhookGroupV2LeaveEvent = "state.change"
	WebhookGroupV2LeaveEventGroupJoin           WebhookGroupV2LeaveEvent = "group.join"
	WebhookGroupV2LeaveEventGroupLeave          WebhookGroupV2LeaveEvent = "group.leave"
	WebhookGroupV2LeaveEventGroupV2Join         WebhookGroupV2LeaveEvent = "group.v2.join"
	WebhookGroupV2LeaveEventGroupV2Leave        WebhookGroupV2LeaveEvent = "group.v2.leave"
	WebhookGroupV2LeaveEventGroupV2Update       WebhookGroupV2LeaveEvent = "group.v2.update"
	WebhookGroupV2LeaveEventGroupV2Participants WebhookGroupV2LeaveEvent = "group.v2.participants"
	WebhookGroupV2LeaveEventPresenceUpdate      WebhookGroupV2LeaveEvent = "presence.update"
	WebhookGroupV2LeaveEventPollVote            WebhookGroupV2LeaveEvent = "poll.vote"
	WebhookGroupV2LeaveEventPollVoteFailed      WebhookGroupV2LeaveEvent = "poll.vote.failed"
	WebhookGroupV2LeaveEventChatArchive         WebhookGroupV2LeaveEvent = "chat.archive"
	WebhookGroupV2LeaveEventCallReceived        WebhookGroupV2LeaveEvent = "call.received"
	WebhookGroupV2LeaveEventCallAccepted        WebhookGroupV2LeaveEvent = "call.accepted"
	WebhookGroupV2LeaveEventCallRejected        WebhookGroupV2LeaveEvent = "call.rejected"
	WebhookGroupV2LeaveEventLabelUpsert         WebhookGroupV2LeaveEvent = "label.upsert"
	WebhookGroupV2LeaveEventLabelDeleted        WebhookGroupV2LeaveEvent = "label.deleted"
	WebhookGroupV2LeaveEventLabelChatAdded      WebhookGroupV2LeaveEvent = "label.chat.added"
	WebhookGroupV2LeaveEventLabelChatDeleted    WebhookGroupV2LeaveEvent = "label.chat.deleted"
	WebhookGroupV2LeaveEventEventResponse       WebhookGroupV2LeaveEvent = "event.response"
	WebhookGroupV2LeaveEventEventResponseFailed WebhookGroupV2LeaveEvent = "event.response.failed"
	WebhookGroupV2LeaveEventEngineEvent         WebhookGroupV2LeaveEvent = "engine.event"
)

type WebhookGroupV2ParticipantsEngine string

const (
	WebhookGroupV2ParticipantsEngineWEBJS WebhookGroupV2ParticipantsEngine = "WEBJS"
	WebhookGroupV2ParticipantsEngineWPP   WebhookGroupV2ParticipantsEngine = "WPP"
	WebhookGroupV2ParticipantsEngineNOWEB WebhookGroupV2ParticipantsEngine = "NOWEB"
	WebhookGroupV2ParticipantsEngineGOWS  WebhookGroupV2ParticipantsEngine = "GOWS"
)

type WebhookGroupV2ParticipantsEvent string

const (
	WebhookGroupV2ParticipantsEventSessionStatus       WebhookGroupV2ParticipantsEvent = "session.status"
	WebhookGroupV2ParticipantsEventMessage             WebhookGroupV2ParticipantsEvent = "message"
	WebhookGroupV2ParticipantsEventMessageReaction     WebhookGroupV2ParticipantsEvent = "message.reaction"
	WebhookGroupV2ParticipantsEventMessageAny          WebhookGroupV2ParticipantsEvent = "message.any"
	WebhookGroupV2ParticipantsEventMessageAck          WebhookGroupV2ParticipantsEvent = "message.ack"
	WebhookGroupV2ParticipantsEventMessageAckGroup     WebhookGroupV2ParticipantsEvent = "message.ack.group"
	WebhookGroupV2ParticipantsEventMessageWaiting      WebhookGroupV2ParticipantsEvent = "message.waiting"
	WebhookGroupV2ParticipantsEventMessageRevoked      WebhookGroupV2ParticipantsEvent = "message.revoked"
	WebhookGroupV2ParticipantsEventMessageEdited       WebhookGroupV2ParticipantsEvent = "message.edited"
	WebhookGroupV2ParticipantsEventStateChange         WebhookGroupV2ParticipantsEvent = "state.change"
	WebhookGroupV2ParticipantsEventGroupJoin           WebhookGroupV2ParticipantsEvent = "group.join"
	WebhookGroupV2ParticipantsEventGroupLeave          WebhookGroupV2ParticipantsEvent = "group.leave"
	WebhookGroupV2ParticipantsEventGroupV2Join         WebhookGroupV2ParticipantsEvent = "group.v2.join"
	WebhookGroupV2ParticipantsEventGroupV2Leave        WebhookGroupV2ParticipantsEvent = "group.v2.leave"
	WebhookGroupV2ParticipantsEventGroupV2Update       WebhookGroupV2ParticipantsEvent = "group.v2.update"
	WebhookGroupV2ParticipantsEventGroupV2Participants WebhookGroupV2ParticipantsEvent = "group.v2.participants"
	WebhookGroupV2ParticipantsEventPresenceUpdate      WebhookGroupV2ParticipantsEvent = "presence.update"
	WebhookGroupV2ParticipantsEventPollVote            WebhookGroupV2ParticipantsEvent = "poll.vote"
	WebhookGroupV2ParticipantsEventPollVoteFailed      WebhookGroupV2ParticipantsEvent = "poll.vote.failed"
	WebhookGroupV2ParticipantsEventChatArchive         WebhookGroupV2ParticipantsEvent = "chat.archive"
	WebhookGroupV2ParticipantsEventCallReceived        WebhookGroupV2ParticipantsEvent = "call.received"
	WebhookGroupV2ParticipantsEventCallAccepted        WebhookGroupV2ParticipantsEvent = "call.accepted"
	WebhookGroupV2ParticipantsEventCallRejected        WebhookGroupV2ParticipantsEvent = "call.rejected"
	WebhookGroupV2ParticipantsEventLabelUpsert         WebhookGroupV2ParticipantsEvent = "label.upsert"
	WebhookGroupV2ParticipantsEventLabelDeleted        WebhookGroupV2ParticipantsEvent = "label.deleted"
	WebhookGroupV2ParticipantsEventLabelChatAdded      WebhookGroupV2ParticipantsEvent = "label.chat.added"
	WebhookGroupV2ParticipantsEventLabelChatDeleted    WebhookGroupV2ParticipantsEvent = "label.chat.deleted"
	WebhookGroupV2ParticipantsEventEventResponse       WebhookGroupV2ParticipantsEvent = "event.response"
	WebhookGroupV2ParticipantsEventEventResponseFailed WebhookGroupV2ParticipantsEvent = "event.response.failed"
	WebhookGroupV2ParticipantsEventEngineEvent         WebhookGroupV2ParticipantsEvent = "engine.event"
)

type WebhookGroupV2UpdateEngine string

const (
	WebhookGroupV2UpdateEngineWEBJS WebhookGroupV2UpdateEngine = "WEBJS"
	WebhookGroupV2UpdateEngineWPP   WebhookGroupV2UpdateEngine = "WPP"
	WebhookGroupV2UpdateEngineNOWEB WebhookGroupV2UpdateEngine = "NOWEB"
	WebhookGroupV2UpdateEngineGOWS  WebhookGroupV2UpdateEngine = "GOWS"
)

type WebhookGroupV2UpdateEvent string

const (
	WebhookGroupV2UpdateEventSessionStatus       WebhookGroupV2UpdateEvent = "session.status"
	WebhookGroupV2UpdateEventMessage             WebhookGroupV2UpdateEvent = "message"
	WebhookGroupV2UpdateEventMessageReaction     WebhookGroupV2UpdateEvent = "message.reaction"
	WebhookGroupV2UpdateEventMessageAny          WebhookGroupV2UpdateEvent = "message.any"
	WebhookGroupV2UpdateEventMessageAck          WebhookGroupV2UpdateEvent = "message.ack"
	WebhookGroupV2UpdateEventMessageAckGroup     WebhookGroupV2UpdateEvent = "message.ack.group"
	WebhookGroupV2UpdateEventMessageWaiting      WebhookGroupV2UpdateEvent = "message.waiting"
	WebhookGroupV2UpdateEventMessageRevoked      WebhookGroupV2UpdateEvent = "message.revoked"
	WebhookGroupV2UpdateEventMessageEdited       WebhookGroupV2UpdateEvent = "message.edited"
	WebhookGroupV2UpdateEventStateChange         WebhookGroupV2UpdateEvent = "state.change"
	WebhookGroupV2UpdateEventGroupJoin           WebhookGroupV2UpdateEvent = "group.join"
	WebhookGroupV2UpdateEventGroupLeave          WebhookGroupV2UpdateEvent = "group.leave"
	WebhookGroupV2UpdateEventGroupV2Join         WebhookGroupV2UpdateEvent = "group.v2.join"
	WebhookGroupV2UpdateEventGroupV2Leave        WebhookGroupV2UpdateEvent = "group.v2.leave"
	WebhookGroupV2UpdateEventGroupV2Update       WebhookGroupV2UpdateEvent = "group.v2.update"
	WebhookGroupV2UpdateEventGroupV2Participants WebhookGroupV2UpdateEvent = "group.v2.participants"
	WebhookGroupV2UpdateEventPresenceUpdate      WebhookGroupV2UpdateEvent = "presence.update"
	WebhookGroupV2UpdateEventPollVote            WebhookGroupV2UpdateEvent = "poll.vote"
	WebhookGroupV2UpdateEventPollVoteFailed      WebhookGroupV2UpdateEvent = "poll.vote.failed"
	WebhookGroupV2UpdateEventChatArchive         WebhookGroupV2UpdateEvent = "chat.archive"
	WebhookGroupV2UpdateEventCallReceived        WebhookGroupV2UpdateEvent = "call.received"
	WebhookGroupV2UpdateEventCallAccepted        WebhookGroupV2UpdateEvent = "call.accepted"
	WebhookGroupV2UpdateEventCallRejected        WebhookGroupV2UpdateEvent = "call.rejected"
	WebhookGroupV2UpdateEventLabelUpsert         WebhookGroupV2UpdateEvent = "label.upsert"
	WebhookGroupV2UpdateEventLabelDeleted        WebhookGroupV2UpdateEvent = "label.deleted"
	WebhookGroupV2UpdateEventLabelChatAdded      WebhookGroupV2UpdateEvent = "label.chat.added"
	WebhookGroupV2UpdateEventLabelChatDeleted    WebhookGroupV2UpdateEvent = "label.chat.deleted"
	WebhookGroupV2UpdateEventEventResponse       WebhookGroupV2UpdateEvent = "event.response"
	WebhookGroupV2UpdateEventEventResponseFailed WebhookGroupV2UpdateEvent = "event.response.failed"
	WebhookGroupV2UpdateEventEngineEvent         WebhookGroupV2UpdateEvent = "engine.event"
)

// APIKeyDTO is generated from the WAHA OpenAPI contract.
type APIKeyDTO struct {
	Actions  *SessionActionsDTO `json:"actions,omitempty"`
	ID       string             `json:"id"`
	IsActive bool               `json:"isActive"`
	IsAdmin  bool               `json:"isAdmin"`
	Key      string             `json:"key"`
	Session  *string            `json:"session,omitempty"`
}

// APIKeyRequest is generated from the WAHA OpenAPI contract.
type APIKeyRequest struct {
	Actions  *SessionActionsDTO `json:"actions,omitempty"`
	IsActive bool               `json:"isActive"`
	IsAdmin  bool               `json:"isAdmin"`
	Session  *string            `json:"session,omitempty"`
}

// App is generated from the WAHA OpenAPI contract.
type App struct {
	App    AppApp         `json:"app"`
	Config map[string]any `json:"config"`
	// Enabled Enable or disable this app without deleting it. If omitted, treated as enabled (true).
	Enabled *bool  `json:"enabled,omitempty"`
	ID      string `json:"id"`
	Session string `json:"session"`
}

// Base64File is generated from the WAHA OpenAPI contract.
type Base64File struct {
	Data     string `json:"data"`
	Mimetype string `json:"mimetype"`
}

// BinaryFile is generated from the WAHA OpenAPI contract.
type BinaryFile struct {
	// Data Base64-encoded data of the file.
	Data string `json:"data"`
	// Filename Document file name. Optional.
	Filename *string `json:"filename,omitempty"`
	// Mimetype MIME type of the attachment.
	Mimetype string `json:"mimetype"`
}

// Button is generated from the WAHA OpenAPI contract.
type Button struct {
	CopyCode    *string    `json:"copyCode,omitempty"`
	ID          *string    `json:"id,omitempty"`
	PhoneNumber *string    `json:"phoneNumber,omitempty"`
	Text        string     `json:"text"`
	Type        ButtonType `json:"type"`
	URL         *string    `json:"url,omitempty"`
}

// CallData is generated from the WAHA OpenAPI contract.
type CallData struct {
	Data map[string]any `json:"_data"`
	From *string        `json:"from,omitempty"`
	// ID Call ID.
	ID        string  `json:"id"`
	IsGroup   bool    `json:"isGroup"`
	IsVideo   bool    `json:"isVideo"`
	Timestamp float64 `json:"timestamp"`
}

// CallsAppChannelConfig is generated from the WAHA OpenAPI contract.
type CallsAppChannelConfig struct {
	// Message Optional auto-reply message sent after the call is rejected. If empty, no message is sent.
	Message *string `json:"message,omitempty"`
	// Reject Reject incoming calls for this chat type.
	Reject bool `json:"reject"`
	// WaitBeforeDecline Seconds to wait before declining the call. If not set or undefined, the call is declined immediately (0 seconds).
	WaitBeforeDecline *float64 `json:"waitBeforeDecline,omitempty"`
	// WaitBeforeResponse Seconds to wait before sending the auto-reply message. If not set or undefined, the message is sent immediately (0 seconds).
	WaitBeforeResponse *float64 `json:"waitBeforeResponse,omitempty"`
}

// CallsAppConfig is generated from the WAHA OpenAPI contract.
type CallsAppConfig struct {
	// Dm Rules applied to direct messages (non-group calls).
	Dm CallsAppChannelConfig `json:"dm"`
	// Group Rules applied to group calls.
	Group CallsAppChannelConfig `json:"group"`
}

// Channel is generated from the WAHA OpenAPI contract.
type Channel struct {
	Description *string `json:"description,omitempty"`
	// ID Newsletter id.
	ID string `json:"id"`
	// Invite Invite link.
	Invite string `json:"invite"`
	// Name Channel name.
	Name string `json:"name"`
	// Picture Channel's picture.
	Picture *string `json:"picture,omitempty"`
	// Preview Preview for channel's picture.
	Preview          *string     `json:"preview,omitempty"`
	Role             ChannelRole `json:"role"`
	SubscribersCount float64     `json:"subscribersCount"`
	Verified         bool        `json:"verified"`
}

// ChannelCategory is generated from the WAHA OpenAPI contract.
type ChannelCategory struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// ChannelCountry is generated from the WAHA OpenAPI contract.
type ChannelCountry struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// ChannelListResult is generated from the WAHA OpenAPI contract.
type ChannelListResult struct {
	Channels []ChannelPublicInfo `json:"channels"`
	Page     ChannelPagination   `json:"page"`
}

// ChannelMessage is generated from the WAHA OpenAPI contract.
type ChannelMessage struct {
	Message   WAMessage          `json:"message"`
	Reactions map[string]float64 `json:"reactions"`
	ViewCount float64            `json:"viewCount"`
}

// ChannelPagination is generated from the WAHA OpenAPI contract.
type ChannelPagination struct {
	EndCursor       *string `json:"endCursor,omitempty"`
	HasNextPage     bool    `json:"hasNextPage"`
	HasPreviousPage bool    `json:"hasPreviousPage"`
	StartCursor     *string `json:"startCursor,omitempty"`
}

// ChannelPublicInfo is generated from the WAHA OpenAPI contract.
type ChannelPublicInfo struct {
	Description *string `json:"description,omitempty"`
	// ID Newsletter id.
	ID string `json:"id"`
	// Invite Invite link.
	Invite string `json:"invite"`
	// Name Channel name.
	Name string `json:"name"`
	// Picture Channel's picture.
	Picture *string `json:"picture,omitempty"`
	// Preview Preview for channel's picture.
	Preview          *string `json:"preview,omitempty"`
	SubscribersCount float64 `json:"subscribersCount"`
	Verified         bool    `json:"verified"`
}

// ChannelSearchByText is generated from the WAHA OpenAPI contract.
type ChannelSearchByText struct {
	Categories  []string `json:"categories"`
	Limit       float64  `json:"limit"`
	StartCursor string   `json:"startCursor"`
	Text        string   `json:"text"`
}

// ChannelSearchByView is generated from the WAHA OpenAPI contract.
type ChannelSearchByView struct {
	Categories  []string `json:"categories"`
	Countries   []string `json:"countries"`
	Limit       float64  `json:"limit"`
	StartCursor string   `json:"startCursor"`
	View        string   `json:"view"`
}

// ChannelView is generated from the WAHA OpenAPI contract.
type ChannelView struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// ChatArchiveEvent is generated from the WAHA OpenAPI contract.
type ChatArchiveEvent struct {
	Archived  bool    `json:"archived"`
	ID        string  `json:"id"`
	Timestamp float64 `json:"timestamp"`
}

// ChatPictureResponse is generated from the WAHA OpenAPI contract.
type ChatPictureResponse struct {
	URL string `json:"url"`
}

// ChatRequest is generated from the WAHA OpenAPI contract.
type ChatRequest struct {
	ChatID  string `json:"chatId"`
	Session string `json:"session"`
}

// ChatSummary is generated from the WAHA OpenAPI contract.
type ChatSummary struct {
	Chat        map[string]any `json:"_chat"`
	ID          string         `json:"id"`
	LastMessage map[string]any `json:"lastMessage"`
	Name        *string        `json:"name,omitempty"`
	Picture     *string        `json:"picture,omitempty"`
}

// ChatWootAppConfig is generated from the WAHA OpenAPI contract.
type ChatWootAppConfig struct {
	AccountID       float64                       `json:"accountId"`
	AccountToken    string                        `json:"accountToken"`
	Commands        *ChatWootCommandsConfig       `json:"commands,omitempty"`
	Conversations   *ChatWootConversationsConfig  `json:"conversations,omitempty"`
	InboxID         float64                       `json:"inboxId"`
	InboxIDentifier string                        `json:"inboxIdentifier"`
	LinkPreview     *ChatWootAppConfigLinkPreview `json:"linkPreview,omitempty"`
	Locale          string                        `json:"locale"`
	Templates       *map[string]any               `json:"templates,omitempty"`
	URL             string                        `json:"url"`
}

// ChatWootCommandsConfig is generated from the WAHA OpenAPI contract.
type ChatWootCommandsConfig struct {
	Queue  *bool `json:"queue,omitempty"`
	Server bool  `json:"server"`
}

// ChatWootConversationsConfig is generated from the WAHA OpenAPI contract.
type ChatWootConversationsConfig struct {
	// MarkAsRead Process message.ack events to mark ChatWoot conversations as read. Enabled by default.
	MarkAsRead *bool                                    `json:"markAsRead,omitempty"`
	Sort       ChatWootConversationsConfigSort          `json:"sort"`
	Status     *[]ChatWootConversationsConfigStatusItem `json:"status,omitempty"`
}

// ClientSessionConfig is generated from the WAHA OpenAPI contract.
type ClientSessionConfig struct {
	BrowserName *string `json:"browserName,omitempty"`
	DeviceName  *string `json:"deviceName,omitempty"`
}

// Contact is generated from the WAHA OpenAPI contract.
type Contact struct {
	// FullName The full name of the contact.
	FullName string `json:"fullName"`
	// Organization The organization of the contact.
	Organization *string `json:"organization,omitempty"`
	// PhoneNumber The phone number of the contact.
	PhoneNumber string `json:"phoneNumber"`
	Vcard       string `json:"vcard"`
	// WhatsappID The whatsapp id of the contact. DO NOT add + or @c.us.
	WhatsappID *string `json:"whatsappId,omitempty"`
}

// ContactRequest is generated from the WAHA OpenAPI contract.
type ContactRequest struct {
	ContactID string `json:"contactId"`
	Session   string `json:"session"`
}

// ContactUpdateBody is generated from the WAHA OpenAPI contract.
type ContactUpdateBody struct {
	// FirstName Contact First Name.
	FirstName string `json:"firstName"`
	// LastName Contact Last Name.
	LastName string `json:"lastName"`
}

// CountResponse is generated from the WAHA OpenAPI contract.
type CountResponse struct {
	Count float64 `json:"count"`
}

// CreateChannelRequest is generated from the WAHA OpenAPI contract.
type CreateChannelRequest struct {
	Description *string `json:"description,omitempty"`
	Name        string  `json:"name"`
	// Picture One of: RemoteFile, BinaryFile.
	Picture *JSONUnion `json:"picture,omitempty"`
}

// CreateGroupRequest is generated from the WAHA OpenAPI contract.
type CreateGroupRequest struct {
	Name         string        `json:"name"`
	Participants []Participant `json:"participants"`
}

// CustomHeader is generated from the WAHA OpenAPI contract.
type CustomHeader struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// DeleteStatusRequest is generated from the WAHA OpenAPI contract.
type DeleteStatusRequest struct {
	// Contacts Contact list to send the status to.
	Contacts *[]string `json:"contacts,omitempty"`
	// ID Status message id to delete.
	ID *string `json:"id,omitempty"`
}

// DescriptionRequest is generated from the WAHA OpenAPI contract.
type DescriptionRequest struct {
	Description string `json:"description"`
}

// EditMessageRequest is generated from the WAHA OpenAPI contract.
type EditMessageRequest struct {
	LinkPreview            *bool  `json:"linkPreview,omitempty"`
	LinkPreviewHighQuality *bool  `json:"linkPreviewHighQuality,omitempty"`
	Text                   string `json:"text"`
}

// EnginePayload is generated from the WAHA OpenAPI contract.
type EnginePayload struct {
	Data  map[string]any `json:"data"`
	Event string         `json:"event"`
}

// EventLocation is generated from the WAHA OpenAPI contract.
type EventLocation struct {
	// Name Name of the location.
	Name string `json:"name"`
}

// EventMessage is generated from the WAHA OpenAPI contract.
type EventMessage struct {
	// Description Description of the event.
	Description *string `json:"description,omitempty"`
	// EndTime End time of the event (Unix timestamp in seconds).
	EndTime *float64 `json:"endTime,omitempty"`
	// ExtraGuestsAllowed Whether extra guests are allowed.
	ExtraGuestsAllowed *bool `json:"extraGuestsAllowed,omitempty"`
	// Location Location of the event.
	Location *EventLocation `json:"location,omitempty"`
	// Name Name of the event.
	Name string `json:"name"`
	// StartTime Start time of the event (Unix timestamp in seconds).
	StartTime float64 `json:"startTime"`
}

// EventMessageRequest is generated from the WAHA OpenAPI contract.
type EventMessageRequest struct {
	ChatID string       `json:"chatId"`
	Event  EventMessage `json:"event"`
	// ReplyTo The ID of the message to reply to - false_11111111111@c.us_AAAAAAAAAAAAAAAAAAAA.
	ReplyTo *string `json:"reply_to,omitempty"`
}

// EventResponse is generated from the WAHA OpenAPI contract.
type EventResponse struct {
	ExtraGuestCount float64               `json:"extraGuestCount"`
	Response        EventResponseResponse `json:"response"`
	TimestampMs     float64               `json:"timestampMs"`
}

// EventResponsePayload is generated from the WAHA OpenAPI contract.
type EventResponsePayload struct {
	// Data Message in a raw format that we get from WhatsApp. May be changed anytime, use it with caution! It depends a lot on the underlying backend.
	Data             *map[string]any    `json:"_data,omitempty"`
	EventCreationKey MessageDestination `json:"eventCreationKey"`
	EventResponse    *EventResponse     `json:"eventResponse,omitempty"`
	// From ID for the Chat that this message was sent to, except if the message was sent by the current user.
	From string `json:"from"`
	// FromMe Indicates if the message was sent by the current user.
	FromMe bool `json:"fromMe"`
	// ID Message ID.
	ID string `json:"id"`
	// Participant For groups - participant who sent the message.
	Participant string `json:"participant"`
	// Source The device that sent the message - either API or APP. Available in events (webhooks/websockets) only and only "fromMe: true" messages.
	Source EventResponsePayloadSource `json:"source"`
	// Timestamp Unix timestamp for when the message was created.
	Timestamp float64 `json:"timestamp"`
	// To * ID for who this message is for. * If the message is sent by the current user, it will be the Chat to which the message is being sent. * If the message is sent by another user, it will be the ID for the current user.
	To string `json:"to"`
}

// FileContent is generated from the WAHA OpenAPI contract.
type FileContent struct {
	// Data Base64-encoded data of the file.
	Data *string `json:"data,omitempty"`
}

// FileURL is generated from the WAHA OpenAPI contract.
type FileURL struct {
	URL *string `json:"url,omitempty"`
}

// GetChatsOverviewParams is generated from the WAHA OpenAPI contract.
type GetChatsOverviewParams struct {
	Limit *float64 `json:"limit,omitempty"`
	// Merge Merge LID (@lid) and phone-number (@c.us) chats referencing the same contact.
	Merge  *bool    `json:"merge,omitempty"`
	Offset *float64 `json:"offset,omitempty"`
}

// GowsConfig is generated from the WAHA OpenAPI contract.
type GowsConfig struct {
	Storage *GowsStorageConfig `json:"storage,omitempty"`
}

// GowsStorageConfig is generated from the WAHA OpenAPI contract.
type GowsStorageConfig struct {
	// Chats Store chats locally. Set to false to disable; omit or null to keep enabled.
	Chats *bool `json:"chats,omitempty"`
	// Groups Store groups locally. Set to false to disable; omit or null to keep enabled.
	Groups *bool `json:"groups,omitempty"`
	// Labels Store labels locally. Set to false to disable; omit or null to keep enabled.
	Labels *bool `json:"labels,omitempty"`
	// Messages Store messages locally. Set to false to disable; omit or null to keep enabled.
	Messages *bool `json:"messages,omitempty"`
}

// GroupID is generated from the WAHA OpenAPI contract.
type GroupID struct {
	ID string `json:"id"`
}

// GroupInfo is generated from the WAHA OpenAPI contract.
type GroupInfo struct {
	Description string `json:"description"`
	ID          string `json:"id"`
	// Invite Invite URL.
	Invite *string `json:"invite,omitempty"`
	// MembersCanAddNewMember Members can add new members.
	MembersCanAddNewMember bool `json:"membersCanAddNewMember"`
	// MembersCanSendMessages Members can send messages to the group.
	MembersCanSendMessages bool `json:"membersCanSendMessages"`
	// NewMembersApprovalRequired Admin approval required for new members.
	NewMembersApprovalRequired bool               `json:"newMembersApprovalRequired"`
	Participants               []GroupParticipant `json:"participants"`
	Subject                    string             `json:"subject"`
}

// GroupParticipant is generated from the WAHA OpenAPI contract.
type GroupParticipant struct {
	// ID Member ID in @c.us or @lid format.
	ID string `json:"id"`
	// PN Member ID in @c.us format.
	PN   *string              `json:"pn,omitempty"`
	Role GroupParticipantRole `json:"role"`
}

// GroupV2JoinEvent is generated from the WAHA OpenAPI contract.
type GroupV2JoinEvent struct {
	Data  map[string]any `json:"_data"`
	Group GroupInfo      `json:"group"`
	// Timestamp Unix timestamp.
	Timestamp float64 `json:"timestamp"`
}

// GroupV2LeaveEvent is generated from the WAHA OpenAPI contract.
type GroupV2LeaveEvent struct {
	Data  map[string]any `json:"_data"`
	Group GroupID        `json:"group"`
	// Timestamp Unix timestamp.
	Timestamp float64 `json:"timestamp"`
}

// GroupV2ParticipantsEvent is generated from the WAHA OpenAPI contract.
type GroupV2ParticipantsEvent struct {
	Data         map[string]any     `json:"_data"`
	Group        GroupID            `json:"group"`
	Participants []GroupParticipant `json:"participants"`
	// Timestamp Unix timestamp.
	Timestamp float64 `json:"timestamp"`
	// Type Type of the event.
	Type GroupV2ParticipantsEventType `json:"type"`
}

// GroupV2UpdateEvent is generated from the WAHA OpenAPI contract.
type GroupV2UpdateEvent struct {
	Data  map[string]any `json:"_data"`
	Group map[string]any `json:"group"`
	// Timestamp Unix timestamp.
	Timestamp float64 `json:"timestamp"`
}

// HMACConfiguration is generated from the WAHA OpenAPI contract.
type HMACConfiguration struct {
	Key *string `json:"key,omitempty"`
}

// HealthControllerCheckJSON200 is generated from the WAHA OpenAPI contract.
type HealthControllerCheckJSON200 struct {
	Details *map[string]HealthControllerCheckJSON200DetailsValue `json:"details,omitempty"`
	Error   *map[string]HealthControllerCheckJSON200ErrorValue   `json:"error,omitempty"`
	Info    *map[string]HealthControllerCheckJSON200InfoValue    `json:"info,omitempty"`
	Status  *string                                              `json:"status,omitempty"`
}

// HealthControllerCheckJSON200DetailsValue is generated from the WAHA OpenAPI contract.
type HealthControllerCheckJSON200DetailsValue struct {
	Status string `json:"status"`
}

// HealthControllerCheckJSON200ErrorValue is generated from the WAHA OpenAPI contract.
type HealthControllerCheckJSON200ErrorValue struct {
	Status string `json:"status"`
}

// HealthControllerCheckJSON200InfoValue is generated from the WAHA OpenAPI contract.
type HealthControllerCheckJSON200InfoValue struct {
	Status string `json:"status"`
}

// HealthControllerCheckJSON503 is generated from the WAHA OpenAPI contract.
type HealthControllerCheckJSON503 struct {
	Details *map[string]HealthControllerCheckJSON503DetailsValue `json:"details,omitempty"`
	Error   *map[string]HealthControllerCheckJSON503ErrorValue   `json:"error,omitempty"`
	Info    *map[string]HealthControllerCheckJSON503InfoValue    `json:"info,omitempty"`
	Status  *string                                              `json:"status,omitempty"`
}

// HealthControllerCheckJSON503DetailsValue is generated from the WAHA OpenAPI contract.
type HealthControllerCheckJSON503DetailsValue struct {
	Status string `json:"status"`
}

// HealthControllerCheckJSON503ErrorValue is generated from the WAHA OpenAPI contract.
type HealthControllerCheckJSON503ErrorValue struct {
	Status string `json:"status"`
}

// HealthControllerCheckJSON503InfoValue is generated from the WAHA OpenAPI contract.
type HealthControllerCheckJSON503InfoValue struct {
	Status string `json:"status"`
}

// IgnoreConfig is generated from the WAHA OpenAPI contract.
type IgnoreConfig struct {
	// Broadcast Ignore broadcast events (broadcast list and status).
	Broadcast *bool `json:"broadcast,omitempty"`
	// Channels Ignore channels events.
	Channels *bool `json:"channels,omitempty"`
	// Groups Ignore groups events.
	Groups *bool `json:"groups,omitempty"`
	// Status Ignore a status@broadcast (stories) events.
	Status *bool `json:"status,omitempty"`
}

// ImageStatus is generated from the WAHA OpenAPI contract.
type ImageStatus struct {
	Caption *string `json:"caption,omitempty"`
	// Contacts Contact list to send the status to.
	Contacts *[]string `json:"contacts,omitempty"`
	// File One of: RemoteFile, BinaryFile.
	File JSONUnion `json:"file"`
	// ID Pre-generated status message id.
	ID *string `json:"id,omitempty"`
}

// JoinGroupRequest is generated from the WAHA OpenAPI contract.
type JoinGroupRequest struct {
	// Code Group code (123) or url (https://chat.whatsapp.com/123).
	Code string `json:"code"`
}

// JoinGroupResponse is generated from the WAHA OpenAPI contract.
type JoinGroupResponse struct {
	// ID Group ID.
	ID string `json:"id"`
}

// LIDToPhoneNumber is generated from the WAHA OpenAPI contract.
type LIDToPhoneNumber struct {
	// LID Linked ID for the user.
	LID *string `json:"lid,omitempty"`
	// PN Phone number (chat id) for the user.
	PN *string `json:"pn,omitempty"`
}

// Label is generated from the WAHA OpenAPI contract.
type Label struct {
	// Color Color number, not hex.
	Color float64 `json:"color"`
	// ColorHex Color in hex.
	ColorHex string `json:"colorHex"`
	// ID Label ID.
	ID string `json:"id"`
	// Name Label name.
	Name string `json:"name"`
}

// LabelBody is generated from the WAHA OpenAPI contract.
type LabelBody struct {
	// Color Color number, not hex.
	Color *float64 `json:"color,omitempty"`
	// ColorHex Color in hex.
	ColorHex *string `json:"colorHex,omitempty"`
	// Name Label name.
	Name string `json:"name"`
}

// LabelChatAssociation is generated from the WAHA OpenAPI contract.
type LabelChatAssociation struct {
	// ChatID Chat ID.
	ChatID string `json:"chatId"`
	Label  *Label `json:"label,omitempty"`
	// LabelID Label ID.
	LabelID string `json:"labelId"`
}

// LabelID is generated from the WAHA OpenAPI contract.
type LabelID struct {
	// ID Label ID.
	ID string `json:"id"`
}

// LinkPreviewData is generated from the WAHA OpenAPI contract.
type LinkPreviewData struct {
	Description string `json:"description"`
	// Image One of: FileURL, FileContent.
	Image *JSONUnion `json:"image,omitempty"`
	Title string     `json:"title"`
	URL   string     `json:"url"`
}

// McpAppConfig is generated from the WAHA OpenAPI contract.
type McpAppConfig struct {
	// Actions Permission scopes for the generated API key.
	Actions SessionActionsDTO `json:"actions"`
	// Key The API key value. Populated on read; not persisted in this record.
	Key *string `json:"key,omitempty"`
	// KeyID ID of the API key created for this app. Read-only.
	KeyID *string `json:"key_id,omitempty"`
}

// MeInfo is generated from the WAHA OpenAPI contract.
type MeInfo struct {
	ID string `json:"id"`
	// Jid Your id with device number.
	Jid      *string `json:"jid,omitempty"`
	LID      *string `json:"lid,omitempty"`
	PushName string  `json:"pushName"`
}

// MessageButtonReply is generated from the WAHA OpenAPI contract.
type MessageButtonReply struct {
	ChatID string `json:"chatId"`
	// ReplyTo The ID of the message to reply to - false_11111111111@c.us_AAAAAAAAAAAAAAAAAAAA.
	ReplyTo             *string `json:"replyTo,omitempty"`
	SelectedButtonID    string  `json:"selectedButtonID"`
	SelectedDisplayText string  `json:"selectedDisplayText"`
	Session             string  `json:"session"`
}

// MessageContactVcardRequest is generated from the WAHA OpenAPI contract.
type MessageContactVcardRequest struct {
	ChatID string `json:"chatId"`
	// Contacts One of: VCardContact, Contact.
	Contacts []JSONUnion `json:"contacts"`
	// ID Pre-generated message id.
	ID *string `json:"id,omitempty"`
	// ReplyTo The ID of the message to reply to - false_11111111111@c.us_AAAAAAAAAAAAAAAAAAAA.
	ReplyTo *string `json:"reply_to,omitempty"`
	Session string  `json:"session"`
}

// MessageDestination is generated from the WAHA OpenAPI contract.
type MessageDestination struct {
	From   string `json:"from"`
	FromMe bool   `json:"fromMe"`
	// ID Message ID.
	ID          string  `json:"id"`
	Participant *string `json:"participant,omitempty"`
	To          string  `json:"to"`
}

// MessageFileRequest is generated from the WAHA OpenAPI contract.
type MessageFileRequest struct {
	Caption *string `json:"caption,omitempty"`
	ChatID  string  `json:"chatId"`
	// File One of: RemoteFile, BinaryFile.
	File JSONUnion `json:"file"`
	// ReplyTo The ID of the message to reply to - false_11111111111@c.us_AAAAAAAAAAAAAAAAAAAA.
	ReplyTo *string `json:"reply_to,omitempty"`
	Session string  `json:"session"`
}

// MessageForwardRequest is generated from the WAHA OpenAPI contract.
type MessageForwardRequest struct {
	ChatID string `json:"chatId"`
	// ID Pre-generated message id.
	ID        *string `json:"id,omitempty"`
	MessageID string  `json:"messageId"`
	Session   string  `json:"session"`
}

// MessageImageRequest is generated from the WAHA OpenAPI contract.
type MessageImageRequest struct {
	Caption *string `json:"caption,omitempty"`
	ChatID  string  `json:"chatId"`
	// File One of: RemoteFile, BinaryFile.
	File JSONUnion `json:"file"`
	// ReplyTo The ID of the message to reply to - false_11111111111@c.us_AAAAAAAAAAAAAAAAAAAA.
	ReplyTo *string `json:"reply_to,omitempty"`
	Session string  `json:"session"`
}

// MessageLinkCustomPreviewRequest is generated from the WAHA OpenAPI contract.
type MessageLinkCustomPreviewRequest struct {
	ChatID                 string          `json:"chatId"`
	LinkPreviewHighQuality *bool           `json:"linkPreviewHighQuality,omitempty"`
	Preview                LinkPreviewData `json:"preview"`
	// ReplyTo The ID of the message to reply to - false_11111111111@c.us_AAAAAAAAAAAAAAAAAAAA.
	ReplyTo *string `json:"reply_to,omitempty"`
	Session string  `json:"session"`
	// Text The text to send. MUST include the URL provided in preview.url.
	Text string `json:"text"`
}

// MessageLinkPreviewRequest is generated from the WAHA OpenAPI contract.
type MessageLinkPreviewRequest struct {
	ChatID string `json:"chatId"`
	// ID Pre-generated message id.
	ID      *string `json:"id,omitempty"`
	Session string  `json:"session"`
	Title   string  `json:"title"`
	URL     string  `json:"url"`
}

// MessageLocationRequest is generated from the WAHA OpenAPI contract.
type MessageLocationRequest struct {
	ChatID string `json:"chatId"`
	// ID Pre-generated message id.
	ID        *string `json:"id,omitempty"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	// ReplyTo The ID of the message to reply to - false_11111111111@c.us_AAAAAAAAAAAAAAAAAAAA.
	ReplyTo *string `json:"reply_to,omitempty"`
	Session string  `json:"session"`
	Title   string  `json:"title"`
}

// MessagePoll is generated from the WAHA OpenAPI contract.
type MessagePoll struct {
	MultipleAnswers map[string]any `json:"multipleAnswers"`
	Name            string         `json:"name"`
	Options         []string       `json:"options"`
}

// MessagePollRequest is generated from the WAHA OpenAPI contract.
type MessagePollRequest struct {
	ChatID string `json:"chatId"`
	// ID Pre-generated message id.
	ID   *string     `json:"id,omitempty"`
	Poll MessagePoll `json:"poll"`
	// ReplyTo The ID of the message to reply to - false_11111111111@c.us_AAAAAAAAAAAAAAAAAAAA.
	ReplyTo *string `json:"reply_to,omitempty"`
	Session string  `json:"session"`
}

// MessagePollVoteRequest is generated from the WAHA OpenAPI contract.
type MessagePollVoteRequest struct {
	ChatID string `json:"chatId"`
	// PollMessageID The ID of the poll message. Format: {fromMe}_{chatID}_{messageId}[_{participant}] or just ID for GOWS.
	PollMessageID string `json:"pollMessageId"`
	// PollServerID Only for Channels - server message id (if known); if omitted, API may look it up in the storage.
	PollServerID *float64   `json:"pollServerId,omitempty"`
	Session      string     `json:"session"`
	Votes        [][]string `json:"votes"`
}

// MessageReactionRequest is generated from the WAHA OpenAPI contract.
type MessageReactionRequest struct {
	MessageID string `json:"messageId"`
	// Reaction Emoji to react with. Send an empty string to remove the reaction.
	Reaction string `json:"reaction"`
	Session  string `json:"session"`
}

// MessageReplyRequest is generated from the WAHA OpenAPI contract.
type MessageReplyRequest struct {
	ChatID string `json:"chatId"`
	// ID Pre-generated message id.
	ID                     *string `json:"id,omitempty"`
	LinkPreview            *bool   `json:"linkPreview,omitempty"`
	LinkPreviewHighQuality *bool   `json:"linkPreviewHighQuality,omitempty"`
	// ReplyTo The ID of the message to reply to - false_11111111111@c.us_AAAAAAAAAAAAAAAAAAAA.
	ReplyTo *string `json:"reply_to,omitempty"`
	Session string  `json:"session"`
	Text    string  `json:"text"`
}

// MessageStarRequest is generated from the WAHA OpenAPI contract.
type MessageStarRequest struct {
	ChatID    string `json:"chatId"`
	MessageID string `json:"messageId"`
	Session   string `json:"session"`
	Star      bool   `json:"star"`
}

// MessageTextRequest is generated from the WAHA OpenAPI contract.
type MessageTextRequest struct {
	ChatID string `json:"chatId"`
	// ID Pre-generated message id.
	ID                     *string `json:"id,omitempty"`
	LinkPreview            *bool   `json:"linkPreview,omitempty"`
	LinkPreviewHighQuality *bool   `json:"linkPreviewHighQuality,omitempty"`
	// ReplyTo The ID of the message to reply to - false_11111111111@c.us_AAAAAAAAAAAAAAAAAAAA.
	ReplyTo *string `json:"reply_to,omitempty"`
	Session string  `json:"session"`
	Text    string  `json:"text"`
}

// MessageVideoRequest is generated from the WAHA OpenAPI contract.
type MessageVideoRequest struct {
	// AsNote Send as video note (aka instant or round video).
	AsNote  *bool   `json:"asNote,omitempty"`
	Caption *string `json:"caption,omitempty"`
	ChatID  string  `json:"chatId"`
	// Convert Convert the input file to the required format using ffmpeg before sending.
	Convert bool `json:"convert"`
	// File One of: VideoRemoteFile, VideoBinaryFile.
	File JSONUnion `json:"file"`
	// ReplyTo The ID of the message to reply to - false_11111111111@c.us_AAAAAAAAAAAAAAAAAAAA.
	ReplyTo *string `json:"reply_to,omitempty"`
	Session string  `json:"session"`
}

// MessageVoiceRequest is generated from the WAHA OpenAPI contract.
type MessageVoiceRequest struct {
	ChatID string `json:"chatId"`
	// Convert Convert the input file to the required format using ffmpeg before sending.
	Convert bool `json:"convert"`
	// File One of: VoiceRemoteFile, VoiceBinaryFile.
	File JSONUnion `json:"file"`
	// ReplyTo The ID of the message to reply to - false_11111111111@c.us_AAAAAAAAAAAAAAAAAAAA.
	ReplyTo *string `json:"reply_to,omitempty"`
	Session string  `json:"session"`
}

// MyProfile is generated from the WAHA OpenAPI contract.
type MyProfile struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Picture *string `json:"picture,omitempty"`
}

// NewMessageIDResponse is generated from the WAHA OpenAPI contract.
type NewMessageIDResponse struct {
	// ID Pre-generated message id.
	ID string `json:"id"`
}

// NowebConfig is generated from the WAHA OpenAPI contract.
type NowebConfig struct {
	// MarkOnline Mark the session as online when it connects to the server.
	MarkOnline bool              `json:"markOnline"`
	Store      *NowebStoreConfig `json:"store,omitempty"`
}

// NowebStoreConfig is generated from the WAHA OpenAPI contract.
type NowebStoreConfig struct {
	// Enabled Enable or disable the store for contacts, chats, and messages.
	Enabled bool `json:"enabled"`
	// FullSync Enable full sync on session initialization (when scanning QR code). Full sync will download all contacts, chats, and messages from the phone. If disabled, only messages early than 90 days will be downloaded and some contacts may be missing.
	FullSync bool `json:"fullSync"`
}

// OverviewBodyRequest is generated from the WAHA OpenAPI contract.
type OverviewBodyRequest struct {
	Filter     *OverviewFilter        `json:"filter,omitempty"`
	Pagination GetChatsOverviewParams `json:"pagination"`
}

// OverviewFilter is generated from the WAHA OpenAPI contract.
type OverviewFilter struct {
	// IDs Filter by chat ids.
	IDs *[]string `json:"ids,omitempty"`
}

// Participant is generated from the WAHA OpenAPI contract.
type Participant struct {
	ID string `json:"id"`
}

// ParticipantsRequest is generated from the WAHA OpenAPI contract.
type ParticipantsRequest struct {
	Participants []Participant `json:"participants"`
}

// PasskeyAllowedCredential is generated from the WAHA OpenAPI contract.
type PasskeyAllowedCredential struct {
	// ID Base64url-encoded credential ID.
	ID string `json:"id"`
	// Transports Authenticator transports the credential supports.
	Transports *[]string `json:"transports,omitempty"`
	// Type Always "public-key".
	Type string `json:"type"`
}

// PasskeyAssertionRequest is generated from the WAHA OpenAPI contract.
type PasskeyAssertionRequest struct {
	// ID Credential ID, as returned by navigator.credentials.get().toJSON().
	ID string `json:"id"`
	// RawID Base64url-encoded raw credential ID.
	RawID    string                       `json:"rawId"`
	Response PasskeyAssertionResponseData `json:"response"`
	// Type Always "public-key".
	Type string `json:"type"`
}

// PasskeyAssertionResponseData is generated from the WAHA OpenAPI contract.
type PasskeyAssertionResponseData struct {
	// AuthenticatorData Base64url-encoded authenticatorData from the authenticator.
	AuthenticatorData string `json:"authenticatorData"`
	// ClientDataJSON Base64url-encoded clientDataJSON from the authenticator.
	ClientDataJSON string `json:"clientDataJSON"`
	// Signature Base64url-encoded signature from the authenticator.
	Signature string `json:"signature"`
	// UserHandle Base64url-encoded user handle, if returned by the authenticator.
	UserHandle *string `json:"userHandle,omitempty"`
}

// PasskeyChallenge is generated from the WAHA OpenAPI contract.
type PasskeyChallenge struct {
	AllowCredentials []PasskeyAllowedCredential `json:"allowCredentials"`
	// Challenge Base64url-encoded challenge to sign.
	Challenge string `json:"challenge"`
	// Extensions WebAuthn extensions requested by WhatsApp.
	Extensions *map[string]any `json:"extensions,omitempty"`
	// RpID Relying party ID.
	RpID string `json:"rpId"`
	// Timeout How long the challenge is valid for, in milliseconds.
	Timeout          float64 `json:"timeout"`
	UserVerification string  `json:"userVerification"`
}

// PasskeyConfirmationResponse is generated from the WAHA OpenAPI contract.
type PasskeyConfirmationResponse struct {
	// Code The code the user must verify against the one shown on their phone.
	Code string `json:"code"`
}

// PinMessageRequest is generated from the WAHA OpenAPI contract.
type PinMessageRequest struct {
	// Duration Duration in seconds. 24 hours (86400), 7 days (604800), 30 days (2592000).
	Duration float64 `json:"duration"`
}

// PingResponse is generated from the WAHA OpenAPI contract.
type PingResponse struct {
	Message string `json:"message"`
}

// PollVote is generated from the WAHA OpenAPI contract.
type PollVote struct {
	From   string `json:"from"`
	FromMe bool   `json:"fromMe"`
	// ID Message ID.
	ID          string  `json:"id"`
	Participant *string `json:"participant,omitempty"`
	// SelectedOptions Option that user has selected.
	SelectedOptions []string `json:"selectedOptions"`
	// Timestamp Timestamp, ms.
	Timestamp float64 `json:"timestamp"`
	To        string  `json:"to"`
}

// PollVotePayload is generated from the WAHA OpenAPI contract.
type PollVotePayload struct {
	Data *map[string]any    `json:"_data,omitempty"`
	Poll MessageDestination `json:"poll"`
	Vote PollVote           `json:"vote"`
}

// ProfileNameRequest is generated from the WAHA OpenAPI contract.
type ProfileNameRequest struct {
	Name string `json:"name"`
}

// ProfilePictureRequest is generated from the WAHA OpenAPI contract.
type ProfilePictureRequest struct {
	// File One of: RemoteFile, BinaryFile.
	File JSONUnion `json:"file"`
}

// ProfileStatusRequest is generated from the WAHA OpenAPI contract.
type ProfileStatusRequest struct {
	Status string `json:"status"`
}

// ProxyConfig is generated from the WAHA OpenAPI contract.
type ProxyConfig struct {
	Password *string `json:"password,omitempty"`
	Server   string  `json:"server"`
	Username *string `json:"username,omitempty"`
}

// QRCodeValue is generated from the WAHA OpenAPI contract.
type QRCodeValue struct {
	Value string `json:"value"`
}

// ReadChatMessagesResponse is generated from the WAHA OpenAPI contract.
type ReadChatMessagesResponse struct {
	// IDs Messages IDs that have been read.
	IDs *[]string `json:"ids,omitempty"`
}

// RejectCallRequest is generated from the WAHA OpenAPI contract.
type RejectCallRequest struct {
	From string `json:"from"`
	// ID Call ID.
	ID string `json:"id"`
}

// RemoteFile is generated from the WAHA OpenAPI contract.
type RemoteFile struct {
	// Filename Document file name. Value can be null.
	Filename *string `json:"filename,omitempty"`
	// Mimetype MIME type of the attachment.
	Mimetype string `json:"mimetype"`
	URL      string `json:"url"`
}

// ReplyToMessage is generated from the WAHA OpenAPI contract.
type ReplyToMessage struct {
	// Data Raw data from reply's message.
	Data *map[string]any `json:"_data,omitempty"`
	Body *string         `json:"body,omitempty"`
	// HasMedia Indicates if the message has media available for download.
	HasMedia bool `json:"hasMedia"`
	// ID Message ID.
	ID string `json:"id"`
	// Media Media object for the message if any and downloaded.
	Media       *WAMedia `json:"media,omitempty"`
	Participant *string  `json:"participant,omitempty"`
}

// RequestCodeRequest is generated from the WAHA OpenAPI contract.
type RequestCodeRequest struct {
	// Method How would you like to receive the one time code for registration? |sms|voice. Leave empty for Web pairing.
	Method *string `json:"method,omitempty"`
	// PhoneNumber Mobile phone number in international format.
	PhoneNumber string `json:"phoneNumber"`
}

// Result is generated from the WAHA OpenAPI contract.
type Result struct {
	Success bool `json:"success"`
}

// RetriesConfiguration is generated from the WAHA OpenAPI contract.
type RetriesConfiguration struct {
	Attempts     *float64                    `json:"attempts,omitempty"`
	DelaySeconds *float64                    `json:"delaySeconds,omitempty"`
	Policy       *RetriesConfigurationPolicy `json:"policy,omitempty"`
}

// Row is generated from the WAHA OpenAPI contract.
type Row struct {
	Description *string `json:"description,omitempty"`
	RowID       string  `json:"rowId"`
	Title       string  `json:"title"`
}

// S3MediaData is generated from the WAHA OpenAPI contract.
type S3MediaData struct {
	// Bucket The name of the S3 bucket.
	Bucket string `json:"Bucket"`
	// Key The key of the object in the S3 bucket.
	Key string `json:"Key"`
}

// ScopedAPIKeyRequest is generated from the WAHA OpenAPI contract.
type ScopedAPIKeyRequest struct {
	Session string `json:"session"`
}

// Section is generated from the WAHA OpenAPI contract.
type Section struct {
	Rows  []Row  `json:"rows"`
	Title string `json:"title"`
}

// SendButtonsRequest is generated from the WAHA OpenAPI contract.
type SendButtonsRequest struct {
	Body    string   `json:"body"`
	Buttons []Button `json:"buttons"`
	ChatID  string   `json:"chatId"`
	Footer  string   `json:"footer"`
	Header  string   `json:"header"`
	// HeaderImage One of: RemoteFile, BinaryFile.
	HeaderImage *JSONUnion `json:"headerImage,omitempty"`
	Session     string     `json:"session"`
}

// SendListMessage is generated from the WAHA OpenAPI contract.
type SendListMessage struct {
	Button      string    `json:"button"`
	Description *string   `json:"description,omitempty"`
	Footer      *string   `json:"footer,omitempty"`
	Sections    []Section `json:"sections"`
	Title       string    `json:"title"`
}

// SendListRequest is generated from the WAHA OpenAPI contract.
type SendListRequest struct {
	ChatID  string          `json:"chatId"`
	Message SendListMessage `json:"message"`
	// ReplyTo The ID of the message to reply to - false_11111111111@c.us_AAAAAAAAAAAAAAAAAAAA.
	ReplyTo *string `json:"reply_to,omitempty"`
	Session string  `json:"session"`
}

// SendSeenRequest is generated from the WAHA OpenAPI contract.
type SendSeenRequest struct {
	ChatID     string    `json:"chatId"`
	MessageID  *string   `json:"messageId,omitempty"`
	MessageIDs *[]string `json:"messageIds,omitempty"`
	// Participant NOWEB engine only - the ID of the user that sent the message (undefined for individual chats).
	Participant *string `json:"participant,omitempty"`
	Session     string  `json:"session"`
}

// ServerStatusResponse is generated from the WAHA OpenAPI contract.
type ServerStatusResponse struct {
	// StartTimestamp The timestamp when the server started (milliseconds).
	StartTimestamp float64 `json:"startTimestamp"`
	// Uptime The uptime of the server in milliseconds.
	Uptime float64    `json:"uptime"`
	Worker WorkerInfo `json:"worker"`
}

// SessionActionsDTO is generated from the WAHA OpenAPI contract.
type SessionActionsDTO struct {
	// App Manage apps.
	App *bool `json:"app,omitempty"`
	// Control Session lifecycle: start, stop, restart, logout, authenticate.
	Control *bool `json:"control,omitempty"`
	// Delete Delete the session.
	Delete *bool `json:"delete,omitempty"`
	// Read Read session data (messages, contacts, chats, groups, etc.).
	Read *bool `json:"read,omitempty"`
	// Send Send messages and manage session entities (groups, labels, channels, contacts, profile).
	Send *bool `json:"send,omitempty"`
	// Setting Session config: update session settings.
	Setting *bool `json:"setting,omitempty"`
}

// SessionConfig is generated from the WAHA OpenAPI contract.
type SessionConfig struct {
	// Client How connected session renders in device - in format 'Browser (Device)' - Firefox (MacOS).
	Client *ClientSessionConfig `json:"client,omitempty"`
	Debug  *bool                `json:"debug,omitempty"`
	Gows   *GowsConfig          `json:"gows,omitempty"`
	// Ignore Ignore some events related to specific chats.
	Ignore *IgnoreConfig `json:"ignore,omitempty"`
	// Metadata Metadata for the session. You'll get 'metadata' in all webhooks.
	Metadata *map[string]any  `json:"metadata,omitempty"`
	Noweb    *NowebConfig     `json:"noweb,omitempty"`
	Proxy    *ProxyConfig     `json:"proxy,omitempty"`
	Webhooks *[]WebhookConfig `json:"webhooks,omitempty"`
	// Webjs WebJS-specific settings.
	Webjs *WebjsConfig `json:"webjs,omitempty"`
}

// SessionCreateRequest is generated from the WAHA OpenAPI contract.
type SessionCreateRequest struct {
	// Apps Apps to be synchronized for this session.
	Apps   *[]App         `json:"apps,omitempty"`
	Config *SessionConfig `json:"config,omitempty"`
	// Name Session name (id).
	Name *string `json:"name,omitempty"`
	// Start Start session after creation.
	Start *bool `json:"start,omitempty"`
}

// SessionDTO is generated from the WAHA OpenAPI contract.
type SessionDTO struct {
	Config *SessionConfig `json:"config,omitempty"`
	// Name Session name (id).
	Name   string           `json:"name"`
	Status SessionDTOStatus `json:"status"`
}

// SessionInfo is generated from the WAHA OpenAPI contract.
type SessionInfo struct {
	// Apps Apps configured for the session.
	Apps           *[]App         `json:"apps,omitempty"`
	AssignedWorker *string        `json:"assignedWorker,omitempty"`
	Config         *SessionConfig `json:"config,omitempty"`
	Me             *MeInfo        `json:"me,omitempty"`
	// Name Session name (id).
	Name       string                `json:"name"`
	Presence   map[string]any        `json:"presence"`
	Status     SessionInfoStatus     `json:"status"`
	Timestamps SessionInfoTimestamps `json:"timestamps"`
}

// SessionInfoTimestamps is generated from the WAHA OpenAPI contract.
type SessionInfoTimestamps struct {
	Activity *float64 `json:"activity,omitempty"`
}

// SessionLogoutDeprecatedRequest is generated from the WAHA OpenAPI contract.
type SessionLogoutDeprecatedRequest struct {
	// Name Session name (id).
	Name string `json:"name"`
}

// SessionStartDeprecatedRequest is generated from the WAHA OpenAPI contract.
type SessionStartDeprecatedRequest struct {
	Config *SessionConfig `json:"config,omitempty"`
	// Name Session name (id).
	Name string `json:"name"`
}

// SessionStatusPoint is generated from the WAHA OpenAPI contract.
type SessionStatusPoint struct {
	Status    SessionStatusPointStatus `json:"status"`
	Timestamp float64                  `json:"timestamp"`
}

// SessionStopDeprecatedRequest is generated from the WAHA OpenAPI contract.
type SessionStopDeprecatedRequest struct {
	// Logout Stop and logout from the session.
	Logout *bool `json:"logout,omitempty"`
	// Name Session name (id).
	Name string `json:"name"`
}

// SessionUpdateRequest is generated from the WAHA OpenAPI contract.
type SessionUpdateRequest struct {
	// Apps Apps to be synchronized for this session.
	Apps   *[]App         `json:"apps,omitempty"`
	Config *SessionConfig `json:"config,omitempty"`
}

// SetLabelsRequest is generated from the WAHA OpenAPI contract.
type SetLabelsRequest struct {
	Labels []LabelID `json:"labels"`
}

// SettingsSecurityChangeInfo is generated from the WAHA OpenAPI contract.
type SettingsSecurityChangeInfo struct {
	AdminsOnly bool `json:"adminsOnly"`
}

// StopRequest is generated from the WAHA OpenAPI contract.
type StopRequest struct {
	// Force By default, it gracefully stops the server, but you can force it to terminate immediately.
	Force *bool `json:"force,omitempty"`
}

// StopResponse is generated from the WAHA OpenAPI contract.
type StopResponse struct {
	// Stopping Always 'true' if the server is stopping.
	Stopping bool `json:"stopping"`
}

// SubjectRequest is generated from the WAHA OpenAPI contract.
type SubjectRequest struct {
	Subject string `json:"subject"`
}

// TextStatus is generated from the WAHA OpenAPI contract.
type TextStatus struct {
	BackgroundColor string `json:"backgroundColor"`
	// Contacts Contact list to send the status to.
	Contacts *[]string `json:"contacts,omitempty"`
	Font     float64   `json:"font"`
	// ID Pre-generated status message id.
	ID                     *string `json:"id,omitempty"`
	LinkPreview            *bool   `json:"linkPreview,omitempty"`
	LinkPreviewHighQuality *bool   `json:"linkPreviewHighQuality,omitempty"`
	Text                   string  `json:"text"`
}

// VCardContact is generated from the WAHA OpenAPI contract.
type VCardContact struct {
	// Vcard The vcard string.
	Vcard string `json:"vcard"`
}

// VideoBinaryFile is generated from the WAHA OpenAPI contract.
type VideoBinaryFile struct {
	// Data Base64-encoded data of the file.
	Data string `json:"data"`
	// Filename Document file name. Optional.
	Filename map[string]any `json:"filename"`
	// Mimetype MIME type of the attachment.
	Mimetype map[string]any `json:"mimetype"`
}

// VideoFileDTO is generated from the WAHA OpenAPI contract.
type VideoFileDTO struct {
	// Data Base64 content of the file.
	Data *string `json:"data,omitempty"`
	// URL The URL for the video file.
	URL *string `json:"url,omitempty"`
}

// VideoRemoteFile is generated from the WAHA OpenAPI contract.
type VideoRemoteFile struct {
	// Filename Document file name. Optional.
	Filename map[string]any `json:"filename"`
	// Mimetype MIME type of the attachment.
	Mimetype map[string]any `json:"mimetype"`
	URL      string         `json:"url"`
}

// VideoStatus is generated from the WAHA OpenAPI contract.
type VideoStatus struct {
	Caption *string `json:"caption,omitempty"`
	// Contacts Contact list to send the status to.
	Contacts *[]string `json:"contacts,omitempty"`
	// Convert Convert the input file to the required format using ffmpeg before sending.
	Convert bool `json:"convert"`
	// File One of: VideoRemoteFile, VideoBinaryFile.
	File JSONUnion `json:"file"`
	// ID Pre-generated status message id.
	ID *string `json:"id,omitempty"`
}

// VoiceBinaryFile is generated from the WAHA OpenAPI contract.
type VoiceBinaryFile struct {
	// Data Base64-encoded data of the file.
	Data string `json:"data"`
	// Filename Document file name. Optional.
	Filename map[string]any `json:"filename"`
	// Mimetype MIME type of the attachment.
	Mimetype map[string]any `json:"mimetype"`
}

// VoiceFileDTO is generated from the WAHA OpenAPI contract.
type VoiceFileDTO struct {
	// Data Base64 content of the file.
	Data *string `json:"data,omitempty"`
	// URL The URL for the voice file.
	URL *string `json:"url,omitempty"`
}

// VoiceRemoteFile is generated from the WAHA OpenAPI contract.
type VoiceRemoteFile struct {
	// Mimetype MIME type of the attachment.
	Mimetype map[string]any `json:"mimetype"`
	URL      string         `json:"url"`
}

// VoiceStatus is generated from the WAHA OpenAPI contract.
type VoiceStatus struct {
	BackgroundColor string `json:"backgroundColor"`
	// Contacts Contact list to send the status to.
	Contacts *[]string `json:"contacts,omitempty"`
	// Convert Convert the input file to the required format using ffmpeg before sending.
	Convert bool `json:"convert"`
	// File One of: VoiceRemoteFile, VoiceBinaryFile.
	File JSONUnion `json:"file"`
	// ID Pre-generated status message id.
	ID *string `json:"id,omitempty"`
}

// WAHAChatPresences is generated from the WAHA OpenAPI contract.
type WAHAChatPresences struct {
	// ID Chat ID - either group id or contact id.
	ID        string             `json:"id"`
	Presences []WAHAPresenceData `json:"presences"`
}

// WAHAEnvironment is generated from the WAHA OpenAPI contract.
type WAHAEnvironment struct {
	Browser  string                `json:"browser"`
	Engine   string                `json:"engine"`
	Platform string                `json:"platform"`
	Tier     string                `json:"tier"`
	Version  string                `json:"version"`
	Worker   WAHAEnvironmentWorker `json:"worker"`
}

// WAHAEnvironmentWorker is generated from the WAHA OpenAPI contract.
type WAHAEnvironmentWorker struct {
	ID *string `json:"id,omitempty"`
}

// WAHAPresenceData is generated from the WAHA OpenAPI contract.
type WAHAPresenceData struct {
	LastKnownPresence WAHAPresenceDataLastKnownPresence `json:"lastKnownPresence"`
	LastSeen          *float64                          `json:"lastSeen,omitempty"`
	// Participant Chat ID - participant or contact id.
	Participant string `json:"participant"`
}

// WAHASessionPresence is generated from the WAHA OpenAPI contract.
type WAHASessionPresence struct {
	// ChatID Chat ID - either group id or contact id. Required for chat-related presence statuses; omit for ONLINE/OFFLINE.
	ChatID   *string                     `json:"chatId,omitempty"`
	Presence WAHASessionPresencePresence `json:"presence"`
}

// WAHAWebhookCallAccepted is generated from the WAHA OpenAPI contract.
type WAHAWebhookCallAccepted struct {
	Engine      WAHAWebhookCallAcceptedEngine `json:"engine"`
	Environment WAHAEnvironment               `json:"environment"`
	// Event The event is triggered when the call is accepted by the user.
	Event WAHAWebhookCallAcceptedEvent `json:"event"`
	// ID Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec.
	ID string  `json:"id"`
	Me *MeInfo `json:"me,omitempty"`
	// Metadata Metadata for the session.
	Metadata *map[string]any `json:"metadata,omitempty"`
	Payload  CallData        `json:"payload"`
	Session  string          `json:"session"`
	// Timestamp Unix timestamp (ms) for when the event was created.
	Timestamp float64 `json:"timestamp"`
}

// WAHAWebhookCallReceived is generated from the WAHA OpenAPI contract.
type WAHAWebhookCallReceived struct {
	Engine      WAHAWebhookCallReceivedEngine `json:"engine"`
	Environment WAHAEnvironment               `json:"environment"`
	// Event The event is triggered when the call is received by the user.
	Event WAHAWebhookCallReceivedEvent `json:"event"`
	// ID Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec.
	ID string  `json:"id"`
	Me *MeInfo `json:"me,omitempty"`
	// Metadata Metadata for the session.
	Metadata *map[string]any `json:"metadata,omitempty"`
	Payload  CallData        `json:"payload"`
	Session  string          `json:"session"`
	// Timestamp Unix timestamp (ms) for when the event was created.
	Timestamp float64 `json:"timestamp"`
}

// WAHAWebhookCallRejected is generated from the WAHA OpenAPI contract.
type WAHAWebhookCallRejected struct {
	Engine      WAHAWebhookCallRejectedEngine `json:"engine"`
	Environment WAHAEnvironment               `json:"environment"`
	// Event The event is triggered when the call is rejected by the user.
	Event WAHAWebhookCallRejectedEvent `json:"event"`
	// ID Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec.
	ID string  `json:"id"`
	Me *MeInfo `json:"me,omitempty"`
	// Metadata Metadata for the session.
	Metadata *map[string]any `json:"metadata,omitempty"`
	Payload  CallData        `json:"payload"`
	Session  string          `json:"session"`
	// Timestamp Unix timestamp (ms) for when the event was created.
	Timestamp float64 `json:"timestamp"`
}

// WAHAWebhookChatArchive is generated from the WAHA OpenAPI contract.
type WAHAWebhookChatArchive struct {
	Engine      WAHAWebhookChatArchiveEngine `json:"engine"`
	Environment WAHAEnvironment              `json:"environment"`
	// Event The event is triggered when the chat is archived or unarchived.
	Event WAHAWebhookChatArchiveEvent `json:"event"`
	// ID Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec.
	ID string  `json:"id"`
	Me *MeInfo `json:"me,omitempty"`
	// Metadata Metadata for the session.
	Metadata *map[string]any  `json:"metadata,omitempty"`
	Payload  ChatArchiveEvent `json:"payload"`
	Session  string           `json:"session"`
	// Timestamp Unix timestamp (ms) for when the event was created.
	Timestamp float64 `json:"timestamp"`
}

// WAHAWebhookEngineEvent is generated from the WAHA OpenAPI contract.
type WAHAWebhookEngineEvent struct {
	Engine      WAHAWebhookEngineEventEngine `json:"engine"`
	Environment WAHAEnvironment              `json:"environment"`
	// Event Internal engine event.
	Event WAHAWebhookEngineEventEvent `json:"event"`
	// ID Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec.
	ID string  `json:"id"`
	Me *MeInfo `json:"me,omitempty"`
	// Metadata Metadata for the session.
	Metadata *map[string]any `json:"metadata,omitempty"`
	Payload  EnginePayload   `json:"payload"`
	Session  string          `json:"session"`
	// Timestamp Unix timestamp (ms) for when the event was created.
	Timestamp float64 `json:"timestamp"`
}

// WAHAWebhookEventResponse is generated from the WAHA OpenAPI contract.
type WAHAWebhookEventResponse struct {
	Engine      WAHAWebhookEventResponseEngine `json:"engine"`
	Environment WAHAEnvironment                `json:"environment"`
	// Event The event is triggered when the event response is received.
	Event WAHAWebhookEventResponseEvent `json:"event"`
	// ID Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec.
	ID string  `json:"id"`
	Me *MeInfo `json:"me,omitempty"`
	// Metadata Metadata for the session.
	Metadata *map[string]any      `json:"metadata,omitempty"`
	Payload  EventResponsePayload `json:"payload"`
	Session  string               `json:"session"`
	// Timestamp Unix timestamp (ms) for when the event was created.
	Timestamp float64 `json:"timestamp"`
}

// WAHAWebhookEventResponseFailed is generated from the WAHA OpenAPI contract.
type WAHAWebhookEventResponseFailed struct {
	Engine      WAHAWebhookEventResponseFailedEngine `json:"engine"`
	Environment WAHAEnvironment                      `json:"environment"`
	// Event The event is triggered when the event response is failed to decrypt.
	Event WAHAWebhookEventResponseFailedEvent `json:"event"`
	// ID Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec.
	ID string  `json:"id"`
	Me *MeInfo `json:"me,omitempty"`
	// Metadata Metadata for the session.
	Metadata *map[string]any      `json:"metadata,omitempty"`
	Payload  EventResponsePayload `json:"payload"`
	Session  string               `json:"session"`
	// Timestamp Unix timestamp (ms) for when the event was created.
	Timestamp float64 `json:"timestamp"`
}

// WAHAWebhookGroupJoin is generated from the WAHA OpenAPI contract.
type WAHAWebhookGroupJoin struct {
	Engine      WAHAWebhookGroupJoinEngine `json:"engine"`
	Environment WAHAEnvironment            `json:"environment"`
	// Event Some one join a group.
	Event WAHAWebhookGroupJoinEvent `json:"event"`
	// ID Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec.
	ID string  `json:"id"`
	Me *MeInfo `json:"me,omitempty"`
	// Metadata Metadata for the session.
	Metadata *map[string]any `json:"metadata,omitempty"`
	Payload  map[string]any  `json:"payload"`
	Session  string          `json:"session"`
	// Timestamp Unix timestamp (ms) for when the event was created.
	Timestamp float64 `json:"timestamp"`
}

// WAHAWebhookGroupLeave is generated from the WAHA OpenAPI contract.
type WAHAWebhookGroupLeave struct {
	Engine      WAHAWebhookGroupLeaveEngine `json:"engine"`
	Environment WAHAEnvironment             `json:"environment"`
	// Event Some one left a group.
	Event WAHAWebhookGroupLeaveEvent `json:"event"`
	// ID Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec.
	ID string  `json:"id"`
	Me *MeInfo `json:"me,omitempty"`
	// Metadata Metadata for the session.
	Metadata *map[string]any `json:"metadata,omitempty"`
	Payload  map[string]any  `json:"payload"`
	Session  string          `json:"session"`
	// Timestamp Unix timestamp (ms) for when the event was created.
	Timestamp float64 `json:"timestamp"`
}

// WAHAWebhookLabelChatAdded is generated from the WAHA OpenAPI contract.
type WAHAWebhookLabelChatAdded struct {
	Engine      WAHAWebhookLabelChatAddedEngine `json:"engine"`
	Environment WAHAEnvironment                 `json:"environment"`
	// Event The event is triggered when a label is added to a chat.
	Event WAHAWebhookLabelChatAddedEvent `json:"event"`
	// ID Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec.
	ID string  `json:"id"`
	Me *MeInfo `json:"me,omitempty"`
	// Metadata Metadata for the session.
	Metadata *map[string]any      `json:"metadata,omitempty"`
	Payload  LabelChatAssociation `json:"payload"`
	Session  string               `json:"session"`
	// Timestamp Unix timestamp (ms) for when the event was created.
	Timestamp float64 `json:"timestamp"`
}

// WAHAWebhookLabelChatDeleted is generated from the WAHA OpenAPI contract.
type WAHAWebhookLabelChatDeleted struct {
	Engine      WAHAWebhookLabelChatDeletedEngine `json:"engine"`
	Environment WAHAEnvironment                   `json:"environment"`
	// Event The event is triggered when a label is deleted from a chat.
	Event WAHAWebhookLabelChatDeletedEvent `json:"event"`
	// ID Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec.
	ID string  `json:"id"`
	Me *MeInfo `json:"me,omitempty"`
	// Metadata Metadata for the session.
	Metadata *map[string]any      `json:"metadata,omitempty"`
	Payload  LabelChatAssociation `json:"payload"`
	Session  string               `json:"session"`
	// Timestamp Unix timestamp (ms) for when the event was created.
	Timestamp float64 `json:"timestamp"`
}

// WAHAWebhookLabelDeleted is generated from the WAHA OpenAPI contract.
type WAHAWebhookLabelDeleted struct {
	Engine      WAHAWebhookLabelDeletedEngine `json:"engine"`
	Environment WAHAEnvironment               `json:"environment"`
	// Event The event is triggered when a label is deleted.
	Event WAHAWebhookLabelDeletedEvent `json:"event"`
	// ID Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec.
	ID string  `json:"id"`
	Me *MeInfo `json:"me,omitempty"`
	// Metadata Metadata for the session.
	Metadata *map[string]any `json:"metadata,omitempty"`
	Payload  Label           `json:"payload"`
	Session  string          `json:"session"`
	// Timestamp Unix timestamp (ms) for when the event was created.
	Timestamp float64 `json:"timestamp"`
}

// WAHAWebhookLabelUpsert is generated from the WAHA OpenAPI contract.
type WAHAWebhookLabelUpsert struct {
	Engine      WAHAWebhookLabelUpsertEngine `json:"engine"`
	Environment WAHAEnvironment              `json:"environment"`
	// Event The event is triggered when a label is created or updated.
	Event WAHAWebhookLabelUpsertEvent `json:"event"`
	// ID Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec.
	ID string  `json:"id"`
	Me *MeInfo `json:"me,omitempty"`
	// Metadata Metadata for the session.
	Metadata *map[string]any `json:"metadata,omitempty"`
	Payload  Label           `json:"payload"`
	Session  string          `json:"session"`
	// Timestamp Unix timestamp (ms) for when the event was created.
	Timestamp float64 `json:"timestamp"`
}

// WAHAWebhookMessage is generated from the WAHA OpenAPI contract.
type WAHAWebhookMessage struct {
	Engine      WAHAWebhookMessageEngine `json:"engine"`
	Environment WAHAEnvironment          `json:"environment"`
	// Event Incoming message.
	Event WAHAWebhookMessageEvent `json:"event"`
	// ID Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec.
	ID string  `json:"id"`
	Me *MeInfo `json:"me,omitempty"`
	// Metadata Metadata for the session.
	Metadata *map[string]any `json:"metadata,omitempty"`
	Payload  WAMessage       `json:"payload"`
	Session  string          `json:"session"`
	// Timestamp Unix timestamp (ms) for when the event was created.
	Timestamp float64 `json:"timestamp"`
}

// WAHAWebhookMessageAck is generated from the WAHA OpenAPI contract.
type WAHAWebhookMessageAck struct {
	Engine      WAHAWebhookMessageAckEngine `json:"engine"`
	Environment WAHAEnvironment             `json:"environment"`
	// Event Receive events when server or recipient gets the message, read or played it (contacts only).
	Event WAHAWebhookMessageAckEvent `json:"event"`
	// ID Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec.
	ID string  `json:"id"`
	Me *MeInfo `json:"me,omitempty"`
	// Metadata Metadata for the session.
	Metadata *map[string]any  `json:"metadata,omitempty"`
	Payload  WAMessageAckBody `json:"payload"`
	Session  string           `json:"session"`
	// Timestamp Unix timestamp (ms) for when the event was created.
	Timestamp float64 `json:"timestamp"`
}

// WAHAWebhookMessageAckGroup is generated from the WAHA OpenAPI contract.
type WAHAWebhookMessageAckGroup struct {
	Engine      WAHAWebhookMessageAckGroupEngine `json:"engine"`
	Environment WAHAEnvironment                  `json:"environment"`
	// Event Receive events when participants in a group read or play messages.
	Event WAHAWebhookMessageAckGroupEvent `json:"event"`
	// ID Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec.
	ID string  `json:"id"`
	Me *MeInfo `json:"me,omitempty"`
	// Metadata Metadata for the session.
	Metadata *map[string]any  `json:"metadata,omitempty"`
	Payload  WAMessageAckBody `json:"payload"`
	Session  string           `json:"session"`
	// Timestamp Unix timestamp (ms) for when the event was created.
	Timestamp float64 `json:"timestamp"`
}

// WAHAWebhookMessageAny is generated from the WAHA OpenAPI contract.
type WAHAWebhookMessageAny struct {
	Engine      WAHAWebhookMessageAnyEngine `json:"engine"`
	Environment WAHAEnvironment             `json:"environment"`
	// Event Fired on all message creations, including your own.
	Event WAHAWebhookMessageAnyEvent `json:"event"`
	// ID Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec.
	ID string  `json:"id"`
	Me *MeInfo `json:"me,omitempty"`
	// Metadata Metadata for the session.
	Metadata *map[string]any `json:"metadata,omitempty"`
	Payload  WAMessage       `json:"payload"`
	Session  string          `json:"session"`
	// Timestamp Unix timestamp (ms) for when the event was created.
	Timestamp float64 `json:"timestamp"`
}

// WAHAWebhookMessageEdited is generated from the WAHA OpenAPI contract.
type WAHAWebhookMessageEdited struct {
	Engine      WAHAWebhookMessageEditedEngine `json:"engine"`
	Environment WAHAEnvironment                `json:"environment"`
	// Event The event is triggered when a user edits a previously sent message.
	Event WAHAWebhookMessageEditedEvent `json:"event"`
	// ID Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec.
	ID string  `json:"id"`
	Me *MeInfo `json:"me,omitempty"`
	// Metadata Metadata for the session.
	Metadata *map[string]any     `json:"metadata,omitempty"`
	Payload  WAMessageEditedBody `json:"payload"`
	Session  string              `json:"session"`
	// Timestamp Unix timestamp (ms) for when the event was created.
	Timestamp float64 `json:"timestamp"`
}

// WAHAWebhookMessageReaction is generated from the WAHA OpenAPI contract.
type WAHAWebhookMessageReaction struct {
	Engine      WAHAWebhookMessageReactionEngine `json:"engine"`
	Environment WAHAEnvironment                  `json:"environment"`
	// Event The event is triggered when a user reacts or removes a reaction.
	Event WAHAWebhookMessageReactionEvent `json:"event"`
	// ID Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec.
	ID string  `json:"id"`
	Me *MeInfo `json:"me,omitempty"`
	// Metadata Metadata for the session.
	Metadata *map[string]any   `json:"metadata,omitempty"`
	Payload  WAMessageReaction `json:"payload"`
	Session  string            `json:"session"`
	// Timestamp Unix timestamp (ms) for when the event was created.
	Timestamp float64 `json:"timestamp"`
}

// WAHAWebhookMessageRevoked is generated from the WAHA OpenAPI contract.
type WAHAWebhookMessageRevoked struct {
	Engine      WAHAWebhookMessageRevokedEngine `json:"engine"`
	Environment WAHAEnvironment                 `json:"environment"`
	// Event The event is triggered when a user, whether it be you or any other participant, revokes a previously sent message.
	Event WAHAWebhookMessageRevokedEvent `json:"event"`
	// ID Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec.
	ID string  `json:"id"`
	Me *MeInfo `json:"me,omitempty"`
	// Metadata Metadata for the session.
	Metadata *map[string]any      `json:"metadata,omitempty"`
	Payload  WAMessageRevokedBody `json:"payload"`
	Session  string               `json:"session"`
	// Timestamp Unix timestamp (ms) for when the event was created.
	Timestamp float64 `json:"timestamp"`
}

// WAHAWebhookPollVote is generated from the WAHA OpenAPI contract.
type WAHAWebhookPollVote struct {
	Engine      WAHAWebhookPollVoteEngine `json:"engine"`
	Environment WAHAEnvironment           `json:"environment"`
	// Event With this event, you receive new votes for the poll sent.
	Event WAHAWebhookPollVoteEvent `json:"event"`
	// ID Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec.
	ID string  `json:"id"`
	Me *MeInfo `json:"me,omitempty"`
	// Metadata Metadata for the session.
	Metadata *map[string]any `json:"metadata,omitempty"`
	Payload  PollVotePayload `json:"payload"`
	Session  string          `json:"session"`
	// Timestamp Unix timestamp (ms) for when the event was created.
	Timestamp float64 `json:"timestamp"`
}

// WAHAWebhookPollVoteFailed is generated from the WAHA OpenAPI contract.
type WAHAWebhookPollVoteFailed struct {
	Engine      WAHAWebhookPollVoteFailedEngine `json:"engine"`
	Environment WAHAEnvironment                 `json:"environment"`
	// Event There may be cases when it fails to decrypt a vote from the user. Read more about how to handle such events in the documentations.
	Event WAHAWebhookPollVoteFailedEvent `json:"event"`
	// ID Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec.
	ID string  `json:"id"`
	Me *MeInfo `json:"me,omitempty"`
	// Metadata Metadata for the session.
	Metadata *map[string]any `json:"metadata,omitempty"`
	Payload  PollVotePayload `json:"payload"`
	Session  string          `json:"session"`
	// Timestamp Unix timestamp (ms) for when the event was created.
	Timestamp float64 `json:"timestamp"`
}

// WAHAWebhookPresenceUpdate is generated from the WAHA OpenAPI contract.
type WAHAWebhookPresenceUpdate struct {
	Engine      WAHAWebhookPresenceUpdateEngine `json:"engine"`
	Environment WAHAEnvironment                 `json:"environment"`
	// Event The most recent presence information for a chat.
	Event WAHAWebhookPresenceUpdateEvent `json:"event"`
	// ID Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec.
	ID string  `json:"id"`
	Me *MeInfo `json:"me,omitempty"`
	// Metadata Metadata for the session.
	Metadata *map[string]any   `json:"metadata,omitempty"`
	Payload  WAHAChatPresences `json:"payload"`
	Session  string            `json:"session"`
	// Timestamp Unix timestamp (ms) for when the event was created.
	Timestamp float64 `json:"timestamp"`
}

// WAHAWebhookSessionStatus is generated from the WAHA OpenAPI contract.
type WAHAWebhookSessionStatus struct {
	Engine      WAHAWebhookSessionStatusEngine `json:"engine"`
	Environment WAHAEnvironment                `json:"environment"`
	// Event The event is triggered when the session status changes.
	Event WAHAWebhookSessionStatusEvent `json:"event"`
	// ID Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec.
	ID string  `json:"id"`
	Me *MeInfo `json:"me,omitempty"`
	// Metadata Metadata for the session.
	Metadata *map[string]any     `json:"metadata,omitempty"`
	Payload  WASessionStatusBody `json:"payload"`
	Session  string              `json:"session"`
	// Timestamp Unix timestamp (ms) for when the event was created.
	Timestamp float64 `json:"timestamp"`
}

// WAHAWebhookStateChange is generated from the WAHA OpenAPI contract.
type WAHAWebhookStateChange struct {
	Engine      WAHAWebhookStateChangeEngine `json:"engine"`
	Environment WAHAEnvironment              `json:"environment"`
	// Event It’s an internal engine’s state, not session status.
	Event WAHAWebhookStateChangeEvent `json:"event"`
	// ID Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec.
	ID string  `json:"id"`
	Me *MeInfo `json:"me,omitempty"`
	// Metadata Metadata for the session.
	Metadata *map[string]any `json:"metadata,omitempty"`
	Payload  map[string]any  `json:"payload"`
	Session  string          `json:"session"`
	// Timestamp Unix timestamp (ms) for when the event was created.
	Timestamp float64 `json:"timestamp"`
}

// WALocation is generated from the WAHA OpenAPI contract.
type WALocation struct {
	Address     *string `json:"address,omitempty"`
	Description *string `json:"description,omitempty"`
	Latitude    string  `json:"latitude"`
	Live        bool    `json:"live"`
	Longitude   string  `json:"longitude"`
	Name        *string `json:"name,omitempty"`
	Thumbnail   *string `json:"thumbnail,omitempty"`
	URL         *string `json:"url,omitempty"`
}

// WAMedia is generated from the WAHA OpenAPI contract.
type WAMedia struct {
	// Error Error message if there's an error downloading the media.
	Error *map[string]any `json:"error,omitempty"`
	// Filename The original filename in mediaUrl in the message if any.
	Filename *string `json:"filename,omitempty"`
	// Mimetype mimetype for the media in the message if any.
	Mimetype *string `json:"mimetype,omitempty"`
	// S3 S3 attributes for the media in the message if you are using S3 media storage.
	S3 *S3MediaData `json:"s3,omitempty"`
	// URL The URL for the media in the message if any.
	URL *string `json:"url,omitempty"`
}

// WAMessage is generated from the WAHA OpenAPI contract.
type WAMessage struct {
	// Data Message in a raw format that we get from WhatsApp. May be changed anytime, use it with caution! It depends a lot on the underlying backend.
	Data *map[string]any `json:"_data,omitempty"`
	// Ack ACK status for the message.
	Ack WAMessageAck `json:"ack"`
	// AckName ACK status name for the message.
	AckName string `json:"ackName"`
	// Author If the message was sent to a group, this field will contain the user that sent the message.
	Author *string `json:"author,omitempty"`
	// Body Message content.
	Body string `json:"body"`
	// From ID for the Chat that this message was sent to, except if the message was sent by the current user.
	From string `json:"from"`
	// FromMe Indicates if the message was sent by the current user.
	FromMe bool `json:"fromMe"`
	// HasMedia Indicates if the message has media available for download.
	HasMedia bool `json:"hasMedia"`
	// ID Message ID.
	ID string `json:"id"`
	// Location Location information contained in the message, if the message is type "location".
	Location *WALocation `json:"location,omitempty"`
	// Media Media object for the message if any and downloaded.
	Media *WAMedia `json:"media,omitempty"`
	// MediaURL Use `media.url` instead! The URL for the media in the message if any.
	MediaURL string `json:"mediaUrl"`
	// Participant For groups - participant who sent the message.
	Participant string          `json:"participant"`
	ReplyTo     *ReplyToMessage `json:"replyTo,omitempty"`
	// Source The device that sent the message - either API or APP. Available in events (webhooks/websockets) only and only "fromMe: true" messages.
	Source WAMessageSource `json:"source"`
	// Timestamp Unix timestamp for when the message was created.
	Timestamp float64 `json:"timestamp"`
	// To * ID for who this message is for. * If the message is sent by the current user, it will be the Chat to which the message is being sent. * If the message is sent by another user, it will be the ID for the current user.
	To string `json:"to"`
	// VCards List of vCards contained in the message.
	VCards *[]string `json:"vCards,omitempty"`
}

// WAMessageAckBody is generated from the WAHA OpenAPI contract.
type WAMessageAckBody struct {
	Data    *map[string]any     `json:"_data,omitempty"`
	Ack     WAMessageAckBodyAck `json:"ack"`
	AckName string              `json:"ackName"`
	From    string              `json:"from"`
	FromMe  bool                `json:"fromMe"`
	// ID Message ID.
	ID          string `json:"id"`
	Participant string `json:"participant"`
	To          string `json:"to"`
}

// WAMessageEditedBody is generated from the WAHA OpenAPI contract.
type WAMessageEditedBody struct {
	// Data Message in a raw format that we get from WhatsApp. May be changed anytime, use it with caution! It depends a lot on the underlying backend.
	Data *map[string]any `json:"_data,omitempty"`
	// Ack ACK status for the message.
	Ack WAMessageEditedBodyAck `json:"ack"`
	// AckName ACK status name for the message.
	AckName string `json:"ackName"`
	// Author If the message was sent to a group, this field will contain the user that sent the message.
	Author *string `json:"author,omitempty"`
	// Body Message content.
	Body string `json:"body"`
	// EditedMessageID ID of the original message that was edited.
	EditedMessageID *string `json:"editedMessageId,omitempty"`
	// From ID for the Chat that this message was sent to, except if the message was sent by the current user.
	From string `json:"from"`
	// FromMe Indicates if the message was sent by the current user.
	FromMe bool `json:"fromMe"`
	// HasMedia Indicates if the message has media available for download.
	HasMedia bool `json:"hasMedia"`
	// ID Message ID.
	ID string `json:"id"`
	// Location Location information contained in the message, if the message is type "location".
	Location *WALocation `json:"location,omitempty"`
	// Media Media object for the message if any and downloaded.
	Media *WAMedia `json:"media,omitempty"`
	// MediaURL Use `media.url` instead! The URL for the media in the message if any.
	MediaURL string `json:"mediaUrl"`
	// Participant For groups - participant who sent the message.
	Participant string          `json:"participant"`
	ReplyTo     *ReplyToMessage `json:"replyTo,omitempty"`
	// Source The device that sent the message - either API or APP. Available in events (webhooks/websockets) only and only "fromMe: true" messages.
	Source WAMessageEditedBodySource `json:"source"`
	// Timestamp Unix timestamp for when the message was created.
	Timestamp float64 `json:"timestamp"`
	// To * ID for who this message is for. * If the message is sent by the current user, it will be the Chat to which the message is being sent. * If the message is sent by another user, it will be the ID for the current user.
	To string `json:"to"`
	// VCards List of vCards contained in the message.
	VCards *[]string `json:"vCards,omitempty"`
}

// WAMessageReaction is generated from the WAHA OpenAPI contract.
type WAMessageReaction struct {
	// From ID for the Chat that this message was sent to, except if the message was sent by the current user.
	From string `json:"from"`
	// FromMe Indicates if the message was sent by the current user.
	FromMe bool `json:"fromMe"`
	// ID Message ID.
	ID string `json:"id"`
	// Participant For groups - participant who sent the message.
	Participant string `json:"participant"`
	// Reaction Reaction to the message. Either the reaction (emoji) or empty string to remove the reaction.
	Reaction WAReaction `json:"reaction"`
	// Source The device that sent the message - either API or APP. Available in events (webhooks/websockets) only and only "fromMe: true" messages.
	Source WAMessageReactionSource `json:"source"`
	// Timestamp Unix timestamp for when the message was created.
	Timestamp float64 `json:"timestamp"`
	// To * ID for who this message is for. * If the message is sent by the current user, it will be the Chat to which the message is being sent. * If the message is sent by another user, it will be the ID for the current user.
	To string `json:"to"`
}

// WAMessageRevokedBody is generated from the WAHA OpenAPI contract.
type WAMessageRevokedBody struct {
	Data   *map[string]any `json:"_data,omitempty"`
	After  *WAMessage      `json:"after,omitempty"`
	Before *WAMessage      `json:"before,omitempty"`
	// RevokedMessageID ID of the message that was revoked.
	RevokedMessageID *string `json:"revokedMessageId,omitempty"`
}

// WANumberExistResult is generated from the WAHA OpenAPI contract.
type WANumberExistResult struct {
	ChatID       *string `json:"chatId,omitempty"`
	NumberExists bool    `json:"numberExists"`
}

// WAReaction is generated from the WAHA OpenAPI contract.
type WAReaction struct {
	// MessageID Message ID for the message to react to.
	MessageID string `json:"messageId"`
	// Text Reaction to the message. Either the reaction (emoji) or empty string to remove the reaction.
	Text string `json:"text"`
}

// WASessionStatusBody is generated from the WAHA OpenAPI contract.
type WASessionStatusBody struct {
	// Data Extra info that belongs to the current status, null for most of them. PASSKEY_REQUIRED - the WebAuthn challenge, pass it to navigator.credentials.get({ publicKey: data }). PASSKEY_CONFIRMATION_REQUIRED - { code } - the code to verify against the phone.
	Data     *map[string]any           `json:"data,omitempty"`
	Name     string                    `json:"name"`
	Status   WASessionStatusBodyStatus `json:"status"`
	Statuses []SessionStatusPoint      `json:"statuses"`
}

// WebhookConfig is generated from the WAHA OpenAPI contract.
type WebhookConfig struct {
	CustomHeaders *[]CustomHeader       `json:"customHeaders,omitempty"`
	Events        []map[string]any      `json:"events"`
	HMAC          *HMACConfiguration    `json:"hmac,omitempty"`
	Retries       *RetriesConfiguration `json:"retries,omitempty"`
	// URL You can use https://docs.webhook.site/ to test webhooks and see the payload.
	URL string `json:"url"`
}

// WebhookGroupV2Join is generated from the WAHA OpenAPI contract.
type WebhookGroupV2Join struct {
	Engine      WebhookGroupV2JoinEngine `json:"engine"`
	Environment WAHAEnvironment          `json:"environment"`
	// Event When you joined or were added to a group.
	Event WebhookGroupV2JoinEvent `json:"event"`
	// ID Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec.
	ID string  `json:"id"`
	Me *MeInfo `json:"me,omitempty"`
	// Metadata Metadata for the session.
	Metadata *map[string]any  `json:"metadata,omitempty"`
	Payload  GroupV2JoinEvent `json:"payload"`
	Session  string           `json:"session"`
	// Timestamp Unix timestamp (ms) for when the event was created.
	Timestamp float64 `json:"timestamp"`
}

// WebhookGroupV2Leave is generated from the WAHA OpenAPI contract.
type WebhookGroupV2Leave struct {
	Engine      WebhookGroupV2LeaveEngine `json:"engine"`
	Environment WAHAEnvironment           `json:"environment"`
	// Event When you left or were removed from a group.
	Event WebhookGroupV2LeaveEvent `json:"event"`
	// ID Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec.
	ID string  `json:"id"`
	Me *MeInfo `json:"me,omitempty"`
	// Metadata Metadata for the session.
	Metadata *map[string]any   `json:"metadata,omitempty"`
	Payload  GroupV2LeaveEvent `json:"payload"`
	Session  string            `json:"session"`
	// Timestamp Unix timestamp (ms) for when the event was created.
	Timestamp float64 `json:"timestamp"`
}

// WebhookGroupV2Participants is generated from the WAHA OpenAPI contract.
type WebhookGroupV2Participants struct {
	Engine      WebhookGroupV2ParticipantsEngine `json:"engine"`
	Environment WAHAEnvironment                  `json:"environment"`
	// Event When participants changed - join, leave, promote to admin.
	Event WebhookGroupV2ParticipantsEvent `json:"event"`
	// ID Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec.
	ID string  `json:"id"`
	Me *MeInfo `json:"me,omitempty"`
	// Metadata Metadata for the session.
	Metadata *map[string]any          `json:"metadata,omitempty"`
	Payload  GroupV2ParticipantsEvent `json:"payload"`
	Session  string                   `json:"session"`
	// Timestamp Unix timestamp (ms) for when the event was created.
	Timestamp float64 `json:"timestamp"`
}

// WebhookGroupV2Update is generated from the WAHA OpenAPI contract.
type WebhookGroupV2Update struct {
	Engine      WebhookGroupV2UpdateEngine `json:"engine"`
	Environment WAHAEnvironment            `json:"environment"`
	// Event When group info is updated.
	Event WebhookGroupV2UpdateEvent `json:"event"`
	// ID Unique identifier for the event - lower case ULID format. https://github.com/ulid/spec.
	ID string  `json:"id"`
	Me *MeInfo `json:"me,omitempty"`
	// Metadata Metadata for the session.
	Metadata *map[string]any    `json:"metadata,omitempty"`
	Payload  GroupV2UpdateEvent `json:"payload"`
	Session  string             `json:"session"`
	// Timestamp Unix timestamp (ms) for when the event was created.
	Timestamp float64 `json:"timestamp"`
}

// WebjsConfig is generated from the WAHA OpenAPI contract.
type WebjsConfig struct {
	// TagsEventsOn Enable emission of special 'tag:*' engine events required for presence.update and message.ack. WARNING: Enabling this may have performance and stability impact. Disabled by default.
	TagsEventsOn *bool `json:"tagsEventsOn,omitempty"`
}

// WorkerInfo is generated from the WAHA OpenAPI contract.
type WorkerInfo struct {
	// ID The worker ID.
	ID string `json:"id"`
}
