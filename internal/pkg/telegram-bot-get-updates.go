package pkg

import (
	"context"
	"net/http"
	"time"
)

type TelegramBotGetUpdates struct {
	pollingTimeout time.Duration
	pollingClient  *http.Client
}

func (b TelegramBotGetUpdates) StartPolling(updateChan chan interface{}) error {
	var (
		err error
	)

	ctx, cancel := context.WithTimeout(context.Background(), b.pollingTimeout)

	defer cancel()

	b.pollingClient.Timeout = b.pollingTimeout

	req := http.Request{
		Method: http.MethodGet,
		URL:    nil, // TODO: set URL
	}

	resp, err := b.pollingClient.Do(req.WithContext(ctx))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return err
}
