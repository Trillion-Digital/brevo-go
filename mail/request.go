package mail

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type BrevoEmail struct {
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
}

type BrevoMessageVersion struct {
	To      []BrevoEmail   `json:"to"`
	Params  map[string]any `json:"params,omitempty"`
	Subject string         `json:"subject,omitempty"`
}

type BrevoEmailRequest struct {
	Identifier      int                   `json:"-"`
	Sender          BrevoEmail            `json:"sender"`
	ReplyTo         *BrevoEmail           `json:"replyTo,omitempty"`
	To              []BrevoEmail          `json:"to,omitempty"`
	TemplateID      int                   `json:"templateId"`
	Params          map[string]any        `json:"params,omitempty"`
	MessageVersions []BrevoMessageVersion `json:"messageVersions,omitempty"`
	Subject         string                `json:"subject,omitempty"`
}

func (b *BrevoMailClient) send(ctx context.Context, data *BrevoEmailRequest) error {
	body, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("error while serializing JSON: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, b.apiURL, bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("error while creating request: %w", err)
	}

	req.Header.Set("accept", "application/json")
	req.Header.Set("content-type", "application/json")
	req.Header.Set("api-key", b.apiKey)

	resp, err := b.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("error while sending request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusCreated {
		var responseBody map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&responseBody); err != nil {
			return fmt.Errorf("error while decoding response body: %w", err)
		}

		return nil
	}

	var errorBody map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&errorBody); err != nil {
		return fmt.Errorf("status code: %d, invalid response body: %w", resp.StatusCode, err)
	}

	return fmt.Errorf("error status code: %d, message: %v", resp.StatusCode, errorBody)
}
