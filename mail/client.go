package mail

import (
	"context"
	"net/http"
	"time"
)

type BrevoMailClient struct {
	httpClient *http.Client
	apiKey     string
	apiURL     string
}

func (b *BrevoMailClient) SendEmail(ctx context.Context, email *EmailBuilder) error {
	reqData, err := email.Build()
	if err != nil {
		return err
	}

	err = b.send(ctx, reqData)
	if err != nil {
		return err
	}

	return nil
}

func NewBrevoMailClient(httpClient *http.Client, apiKey, apiURL string) *BrevoMailClient {
	client := &BrevoMailClient{
		apiKey:     apiKey,
		apiURL:     apiURL,
		httpClient: httpClient,
	}

	if client.httpClient == nil {
		client.httpClient = &http.Client{
			Timeout: 30 * time.Second,
		}
	}

	return client
}
