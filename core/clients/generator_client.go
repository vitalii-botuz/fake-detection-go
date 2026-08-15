package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type GeneratorClient interface {
	Generate(
		ctx context.Context,
		text string,
	) (string, error)
}

type generatorClient struct {
	baseURL    string
	httpClient *http.Client
}

type generateRequest struct {
	Text string `json:"text"`
}

type generateResponse struct {
	GeneratedText string `json:"generated_text"`
}

func NewGeneratorClient(
	baseURL string,
) GeneratorClient {
	return &generatorClient{
		baseURL:    baseURL,
		httpClient: &http.Client{},
	}
}

func (c *generatorClient) Generate(
	ctx context.Context,
	text string,
) (string, error) {
	payload := generateRequest{
		Text: text,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf(
			"marshal generator request: %w",
			err,
		)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+"/generate",
		bytes.NewReader(body),
	)
	if err != nil {
		return "", fmt.Errorf(
			"create generator request: %w",
			err,
		)
	}

	req.Header.Set(
		"Content-Type",
		"application/json",
	)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf(
			"generator request failed: %w",
			err,
		)
	}

	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf(
			"generator returned status %d",
			resp.StatusCode,
		)
	}

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf(
			"read generator response: %w",
			err,
		)
	}

	var response generateResponse

	if err := json.Unmarshal(
		responseBody,
		&response,
	); err != nil {
		return "", fmt.Errorf(
			"decode generator response: %w",
			err,
		)
	}

	return response.GeneratedText, nil
}
