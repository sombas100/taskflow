package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

type EmailPayload struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
}

func SendEmail(ctx context.Context, payload []byte) error {
	var data EmailPayload

	if err := json.Unmarshal(payload, &data); err != nil {
		return fmt.Errorf("invalid email payload: %w", err)
	}

	if data.To == "" || data.Subject == "" {
		return errors.New("recipient and subject required")
	}

	select {
	case <-ctx.Done():
		return ctx.Err()

	case <-time.After(500 * time.Millisecond):
		fmt.Printf(
			"Simulated email sent to %s | Subject: %s\n",
			data.To, data.Subject,
		)
		return nil
	}
}
