package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
)

type Tier string

const (
	TierSol   Tier = "sol"
	TierLuna  Tier = "luna"
	TierAstra Tier = "astra"
)

var ErrNotConfigured = errors.New("AI API key is not configured")

type ChatResult struct {
	Content      string
	Model        string
	InputTokens  int
	OutputTokens int
	LatencyMS    int
}

type Client interface {
	IsConfigured() bool
	ModelForTier(tier Tier) string
	ChatJSON(ctx context.Context, tier Tier, systemPrompt, userPrompt string) (*ChatResult, error)
	Transcribe(ctx context.Context, filename string, audio []byte) (string, error)
}

type OpenAIClient struct {
	baseURL         string
	apiKey          string
	models          map[Tier]string
	transcribeModel string
	httpClient      *http.Client
}

func NewClient(baseURL, apiKey, solModel, lunaModel, astraModel, transcribeModel string) *OpenAIClient {
	return &OpenAIClient{
		baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		apiKey:  strings.TrimSpace(apiKey),
		models: map[Tier]string{
			TierSol:   solModel,
			TierLuna:  lunaModel,
			TierAstra: astraModel,
		},
		transcribeModel: transcribeModel,
		httpClient:      &http.Client{Timeout: 120 * time.Second},
	}
}

func (c *OpenAIClient) IsConfigured() bool {
	return c.apiKey != "" && c.baseURL != ""
}

func (c *OpenAIClient) ModelForTier(tier Tier) string {
	return c.models[tier]
}

func (c *OpenAIClient) ChatJSON(ctx context.Context, tier Tier, systemPrompt, userPrompt string) (*ChatResult, error) {
	if !c.IsConfigured() {
		return nil, ErrNotConfigured
	}

	model := c.models[tier]
	payload := map[string]any{
		"model": model,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userPrompt},
		},
		"response_format": map[string]string{"type": "json_object"},
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	start := time.Now()
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("ai completion failed (%d): %s", resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}

	var parsed struct {
		Model   string `json:"model"`
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return nil, fmt.Errorf("decode ai response: %w", err)
	}
	if len(parsed.Choices) == 0 {
		return nil, errors.New("ai returned empty choices")
	}

	usedModel := parsed.Model
	if usedModel == "" {
		usedModel = model
	}

	return &ChatResult{
		Content:      strings.TrimSpace(parsed.Choices[0].Message.Content),
		Model:        usedModel,
		InputTokens:  parsed.Usage.PromptTokens,
		OutputTokens: parsed.Usage.CompletionTokens,
		LatencyMS:    int(time.Since(start).Milliseconds()),
	}, nil
}

func (c *OpenAIClient) Transcribe(ctx context.Context, filename string, audio []byte) (string, error) {
	if !c.IsConfigured() {
		return "", ErrNotConfigured
	}

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	if err := writer.WriteField("model", c.transcribeModel); err != nil {
		return "", err
	}
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return "", err
	}
	if _, err := part.Write(audio); err != nil {
		return "", err
	}
	if err := writer.Close(); err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/audio/transcriptions", &buf)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
	if err != nil {
		return "", err
	}
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("ai transcription failed (%d): %s", resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}

	var parsed struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return "", fmt.Errorf("decode transcription: %w", err)
	}
	return strings.TrimSpace(parsed.Text), nil
}
