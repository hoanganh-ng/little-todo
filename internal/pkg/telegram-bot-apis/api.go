package telegrambotapis

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
)

/**
* Methods to interact with Telegram Bot APIs.
* 1. sendMessage -> to reply to user messages.
* 2. copyMessages -> to copy todo messages and forward them to user.
* 3. pinMessage -> to pin the encoded list of todo items.
* 4. getChat -> to get chat information.
 */

// TelegramBotAPIs holds the base URL and token for Telegram Bot API interactions.
type TelegramBotAPIs struct {
	baseURL string
	token   string
}

func NewTelegramBotAPIs(token string) TelegramBotAPIs {
	return TelegramBotAPIs{
		baseURL: "https://api.telegram.org/bot" + token,
		token:   token,
	}
}

// SendMessage sends a text message to the specified chat.
func (t TelegramBotAPIs) SendMessage(req SendMessageRequest) (*Message, error) {
	url := t.baseURL + "/sendMessage"
	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var apiResp APIResponse
	err = json.NewDecoder(resp.Body).Decode(&apiResp)
	if err != nil {
		return nil, err
	}
	if !apiResp.OK {
		return nil, &APIError{Description: apiResp.Description, ErrorCode: apiResp.ErrorCode}
	}
	messageData, err := json.Marshal(apiResp.Result)
	if err != nil {
		return nil, err
	}
	var message Message
	err = json.Unmarshal(messageData, &message)
	if err != nil {
		return nil, err
	}
	return &message, nil
}

// CopyMessage copies a message from one chat to another.
func (t TelegramBotAPIs) CopyMessage(req CopyMessageRequest) (*MessageId, error) {
	url := t.baseURL + "/copyMessage"
	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var apiResp APIResponse
	err = json.NewDecoder(resp.Body).Decode(&apiResp)
	if err != nil {
		return nil, err
	}
	if !apiResp.OK {
		return nil, &APIError{Description: apiResp.Description, ErrorCode: apiResp.ErrorCode}
	}
	messageIdData, err := json.Marshal(apiResp.Result)
	if err != nil {
		return nil, err
	}
	var messageId MessageId
	err = json.Unmarshal(messageIdData, &messageId)
	if err != nil {
		return nil, err
	}
	return &messageId, nil
}

// CopyMessages copies multiple messages from one chat to another.
func (t TelegramBotAPIs) CopyMessages(req CopyMessagesRequest) ([]MessageId, error) {
	url := t.baseURL + "/copyMessages"
	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var apiResp APIResponse
	err = json.NewDecoder(resp.Body).Decode(&apiResp)
	if err != nil {
		return nil, err
	}
	if !apiResp.OK {
		return nil, &APIError{Description: apiResp.Description, ErrorCode: apiResp.ErrorCode}
	}
	messageIdsData, err := json.Marshal(apiResp.Result)
	if err != nil {
		return nil, err
	}
	var messageIds []MessageId
	err = json.Unmarshal(messageIdsData, &messageIds)
	if err != nil {
		return nil, err
	}
	return messageIds, nil
}

// PinChatMessage pins a message in the chat.
func (t TelegramBotAPIs) PinChatMessage(req PinChatMessageRequest) error {
	url := t.baseURL + "/pinChatMessage"
	jsonData, err := json.Marshal(req)
	if err != nil {
		return err
	}
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var apiResp APIResponse
	err = json.NewDecoder(resp.Body).Decode(&apiResp)
	if err != nil {
		return err
	}
	if !apiResp.OK {
		return &APIError{Description: apiResp.Description, ErrorCode: apiResp.ErrorCode}
	}
	return nil
}

// GetChat retrieves information about the chat.
func (t TelegramBotAPIs) GetChat(req GetChatRequest) (*ChatFullInfo, error) {
	url := t.baseURL + "/getChat"
	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var apiResp APIResponse
	err = json.NewDecoder(resp.Body).Decode(&apiResp)
	if err != nil {
		return nil, err
	}
	if !apiResp.OK {
		return nil, &APIError{Description: apiResp.Description, ErrorCode: apiResp.ErrorCode}
	}
	chatData, err := json.Marshal(apiResp.Result)
	if err != nil {
		return nil, err
	}
	var chat ChatFullInfo
	err = json.Unmarshal(chatData, &chat)
	if err != nil {
		return nil, err
	}
	return &chat, nil
}

// GetUpdates retrieves incoming updates using long polling.
func (t TelegramBotAPIs) GetUpdates(req GetUpdatesRequest) ([]Update, error) {
	url := t.baseURL + "/getUpdates"
	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var apiResp APIResponse
	err = json.Unmarshal(body, &apiResp)
	if err != nil {
		return nil, err
	}
	if !apiResp.OK {
		return nil, &APIError{Description: apiResp.Description, ErrorCode: apiResp.ErrorCode}
	}
	var updates []Update
	resultData, err := json.Marshal(apiResp.Result)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(resultData, &updates)
	if err != nil {
		return nil, err
	}
	return updates, nil
}
