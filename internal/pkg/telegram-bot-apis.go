package pkg

/**
* Methods to interact with Telegram Bot APIs.
* 1. sendMessage -> to reply to user messages.
* 2. copyMessages -> to copy todo messages and forward them to user.
* 3. pinMessage -> to pin the encoded list of todo items.
* 4. getChat -> to get chat information.
 */

// TelegramBotAPIs holds the base URL and token for Telegram Bot API interactions.
type TelegramBotAPIs struct {
	BaseURL string
	token   string
}

func NewTelegramBotAPIs(token string) TelegramBotAPIs {
	return TelegramBotAPIs{
		BaseURL: "https://api.telegram.org/bot" + token,
		token:   token,
	}
}
