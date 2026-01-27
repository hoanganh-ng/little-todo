package telegrambotapis

import "fmt"

// APIResponse represents the standard response from Telegram Bot API
type APIResponse struct {
	OK          bool                `json:"ok"`
	Result      interface{}         `json:"result,omitempty"`
	Description string              `json:"description,omitempty"`
	ErrorCode   int                 `json:"error_code,omitempty"`
	Parameters  *ResponseParameters `json:"parameters,omitempty"`
}

// ResponseParameters represents additional parameters for API errors
type ResponseParameters struct {
	MigrateToChatID int64 `json:"migrate_to_chat_id,omitempty"`
	RetryAfter      int   `json:"retry_after,omitempty"`
}

// APIError represents an error from the Telegram Bot API
type APIError struct {
	Description string              `json:"description"`
	ErrorCode   int                 `json:"error_code"`
	Parameters  *ResponseParameters `json:"parameters,omitempty"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API Error %d: %s", e.ErrorCode, e.Description)
}

// User represents a Telegram user
type User struct {
	ID           int64  `json:"id"`
	IsBot        bool   `json:"is_bot"`
	FirstName    string `json:"first_name"`
	LastName     string `json:"last_name,omitempty"`
	Username     string `json:"username,omitempty"`
	LanguageCode string `json:"language_code,omitempty"`
}

// Chat represents a Telegram chat
type Chat struct {
	ID    int64  `json:"id"`
	Type  string `json:"type"`
	Title string `json:"title,omitempty"`
}

// MessageId represents a message identifier
type MessageId struct {
	MessageID int `json:"message_id"`
}

// Message represents a Telegram message (simplified)
type Message struct {
	MessageID int    `json:"message_id"`
	From      *User  `json:"from,omitempty"`
	Chat      Chat   `json:"chat"`
	Date      int    `json:"date"`
	Text      string `json:"text,omitempty"`
}

// ChatFullInfo represents full information about a chat
type ChatFullInfo struct {
	ID    int64  `json:"id"`
	Type  string `json:"type"`
	Title string `json:"title,omitempty"`
	// Add more fields as needed
}

// SendMessageRequest represents the request for sendMessage
type SendMessageRequest struct {
	ChatID              string              `json:"chat_id"`
	Text                string              `json:"text"`
	ParseMode           string              `json:"parse_mode,omitempty"`
	Entities            []MessageEntity     `json:"entities,omitempty"`
	LinkPreviewOptions  *LinkPreviewOptions `json:"link_preview_options,omitempty"`
	DisableNotification bool                `json:"disable_notification,omitempty"`
	ProtectContent      bool                `json:"protect_content,omitempty"`
	MessageEffectID     string              `json:"message_effect_id,omitempty"`
	ReplyParameters     *ReplyParameters    `json:"reply_parameters,omitempty"`
	ReplyMarkup         interface{}         `json:"reply_markup,omitempty"`
}

// MessageEntity represents a special entity in a text message
type MessageEntity struct {
	Type   string `json:"type"`
	Offset int    `json:"offset"`
	Length int    `json:"length"`
}

// LinkPreviewOptions represents link preview options
type LinkPreviewOptions struct {
	IsDisabled bool `json:"is_disabled,omitempty"`
}

// ReplyParameters describes reply parameters
type ReplyParameters struct {
	MessageID int `json:"message_id"`
}

// CopyMessageRequest represents the request for copyMessage
type CopyMessageRequest struct {
	ChatID                string           `json:"chat_id"`
	FromChatID            string           `json:"from_chat_id"`
	MessageID             int              `json:"message_id"`
	MessageThreadID       int              `json:"message_thread_id,omitempty"`
	Caption               string           `json:"caption,omitempty"`
	ParseMode             string           `json:"parse_mode,omitempty"`
	CaptionEntities       []MessageEntity  `json:"caption_entities,omitempty"`
	ShowCaptionAboveMedia bool             `json:"show_caption_above_media,omitempty"`
	DisableNotification   bool             `json:"disable_notification,omitempty"`
	ProtectContent        bool             `json:"protect_content,omitempty"`
	ReplyParameters       *ReplyParameters `json:"reply_parameters,omitempty"`
	ReplyMarkup           interface{}      `json:"reply_markup,omitempty"`
}

// CopyMessagesRequest represents the request for copyMessages
type CopyMessagesRequest struct {
	ChatID              string `json:"chat_id"`
	FromChatID          string `json:"from_chat_id"`
	MessageIDs          []int  `json:"message_ids"`
	MessageThreadID     int    `json:"message_thread_id,omitempty"`
	DisableNotification bool   `json:"disable_notification,omitempty"`
	ProtectContent      bool   `json:"protect_content,omitempty"`
	RemoveCaption       bool   `json:"remove_caption,omitempty"`
}

// PinChatMessageRequest represents the request for pinChatMessage
type PinChatMessageRequest struct {
	ChatID              string `json:"chat_id"`
	MessageID           int    `json:"message_id"`
	DisableNotification bool   `json:"disable_notification,omitempty"`
}

// GetChatRequest represents the request for getChat
type GetChatRequest struct {
	ChatID string `json:"chat_id"`
}

// NewSendMessageRequest creates a new SendMessageRequest with required fields
func NewSendMessageRequest(chatID, text string) SendMessageRequest {
	return SendMessageRequest{
		ChatID: chatID,
		Text:   text,
	}
}

// NewCopyMessageRequest creates a new CopyMessageRequest with required fields
func NewCopyMessageRequest(chatID, fromChatID string, messageID int) CopyMessageRequest {
	return CopyMessageRequest{
		ChatID:     chatID,
		FromChatID: fromChatID,
		MessageID:  messageID,
	}
}

// NewCopyMessagesRequest creates a new CopyMessagesRequest with required fields
func NewCopyMessagesRequest(chatID, fromChatID string, messageIDs []int) CopyMessagesRequest {
	return CopyMessagesRequest{
		ChatID:     chatID,
		FromChatID: fromChatID,
		MessageIDs: messageIDs,
	}
}

// NewPinChatMessageRequest creates a new PinChatMessageRequest with required fields
func NewPinChatMessageRequest(chatID string, messageID int) PinChatMessageRequest {
	return PinChatMessageRequest{
		ChatID:    chatID,
		MessageID: messageID,
	}
}

// NewGetChatRequest creates a new GetChatRequest with required fields
func NewGetChatRequest(chatID string) GetChatRequest {
	return GetChatRequest{
		ChatID: chatID,
	}
}

// GetUpdatesRequest represents the request for getUpdates
type GetUpdatesRequest struct {
	Offset         int      `json:"offset,omitempty"`
	Limit          int      `json:"limit,omitempty"`
	Timeout        int      `json:"timeout,omitempty"`
	AllowedUpdates []string `json:"allowed_updates,omitempty"`
}

// Update represents an incoming update from Telegram
type Update struct {
	UpdateID      int            `json:"update_id"`
	Message       *Message       `json:"message,omitempty"`
	CallbackQuery *CallbackQuery `json:"callback_query,omitempty"`
}

// CallbackQuery represents an incoming callback query from a callback button
type CallbackQuery struct {
	ID           string   `json:"id"`
	From         User     `json:"from"`
	Message      *Message `json:"message,omitempty"`
	Data         string   `json:"data,omitempty"`
	ChatInstance string   `json:"chat_instance"`
}
