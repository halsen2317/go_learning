package ai

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type openAIProvider struct {
	name    string
	apiKey  string
	baseURL string
	model   string
	client  *http.Client
}

func NewOpenAIProvider(name, apiKey, baseURL, model string) Provider {
	return &openAIProvider{
		name:    name,
		apiKey:  apiKey,
		baseURL: strings.TrimRight(baseURL, "/"),
		model:   model,
		client:  &http.Client{Timeout: 30 * time.Second},
	}
}

type chatRequest struct {
	Model     string    `json:"model"`
	Messages  []message `json:"messages"`
	MaxTokens int       `json:"max_tokens"`
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func (p *openAIProvider) Name() string {
	return p.name
}

func (p *openAIProvider) QueryWord(word string) (*WordResult, error) {
	systemPrompt := `You are an English vocabulary learning assistant. The user will give you an English word. You must respond with ONLY valid JSON (no markdown code blocks, no extra text) in exactly this format:
{"word":"<the word>","meaning":"<Chinese definition>","examples":["<English sentence 1>","<English sentence 2>","<English sentence 3>"]}`

	reqBody := chatRequest{
		Model:     p.model,
		MaxTokens: 512,
		Messages: []message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: word},
		},
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	url := p.baseURL + "/chat/completions"
	req, err := http.NewRequest("POST", url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.apiKey)

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("api call: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("api error [%d]: %s", resp.StatusCode, string(respBytes))
	}

	var chatResp chatResponse
	if err := json.Unmarshal(respBytes, &chatResp); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	if len(chatResp.Choices) == 0 {
		return nil, errors.New("empty response from AI")
	}

	content := cleanJSON(chatResp.Choices[0].Message.Content)

	result, err := parseWithRepair(content)
	if err != nil {
		return nil, fmt.Errorf("parse AI output: %w, content: %s", err, content)
	}

	return result, nil
}

func parseWithRepair(content string) (*WordResult, error) {
	var result WordResult
	if err := json.Unmarshal([]byte(content), &result); err == nil {
		return &result, nil
	}

	repairs := []string{
		content + "}",
		content + "]",
		content + "}]",
		content + `"]}`,
		content + `"}]}`,
	}
	for _, r := range repairs {
		var res WordResult
		if json.Unmarshal([]byte(r), &res) == nil {
			return &res, nil
		}
	}

	return nil, fmt.Errorf("unable to parse or repair JSON")
}

func cleanJSON(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	return strings.TrimSpace(s)
}
