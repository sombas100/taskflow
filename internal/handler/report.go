package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

type ReportPayload struct {
	Name   string `json:"name"`
	Format string `json:"format"`
}

func GenerateReport(
	ctx context.Context,
	payload []byte,
) error {
	var data ReportPayload

	if err := json.Unmarshal(payload, &data); err != nil {
		return fmt.Errorf("invalid report payload: %w", err)
	}

	if data.Name == "" {
		return errors.New("report name is required")
	}

	if data.Format != "pdf" && data.Format != "csv" {
		return errors.New("unsupported report format")
	}

	select {
	case <-ctx.Done():
		return ctx.Err()

	case <-time.After(time.Second):
		fmt.Printf(
			"Simulated report generated: %s.%s\n",
			data.Name,
			data.Format,
		)

		return nil
	}
}
