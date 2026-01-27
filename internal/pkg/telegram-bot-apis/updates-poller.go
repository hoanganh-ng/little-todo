package telegrambotapis

import (
	"time"
)

type TelegramUpdatesPoller struct {
	pollingTimeout time.Duration
}

// StartPolling starts polling for updates and returns a channel of updates.
// It runs in a goroutine and sends updates to the channel.
// Consumers can read from the channel and handle different update types.
func (p *TelegramUpdatesPoller) StartPolling(api *TelegramBotAPIs) <-chan Update {
	ch := make(chan Update, 100) // buffered channel to avoid blocking
	go func() {
		defer close(ch)
		offset := 0
		for {
			req := GetUpdatesRequest{
				Offset:  offset,
				Timeout: int(p.pollingTimeout.Seconds()),
				Limit:   100,
			}
			updates, err := api.GetUpdates(req)
			if err != nil {
				// Log error or handle it, sleep before retry
				time.Sleep(5 * time.Second)
				continue
			}
			for _, update := range updates {
				select {
				case ch <- update:
					offset = update.UpdateID + 1
				default:
					// Channel is full, skip this update to avoid blocking
					// In production, you might want to handle this differently
				}
			}
		}
	}()
	return ch
}
