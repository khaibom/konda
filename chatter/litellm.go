package chatter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// LiteLLMClient sends chat and embedding requests to a LiteLLM gateway.
type LiteLLMClient struct {
	baseURL *url.URL
	apiKey  string
	http    *http.Client
}

// NewLiteLLMClient connects to a LiteLLM gateway's OpenAI-compatible API.
func NewLiteLLMClient(baseURL, apiKey string) (*LiteLLMClient, error) {
	endpoint, err := url.Parse(baseURL)
	if err != nil || endpoint.Hostname() == "" || (endpoint.Scheme != "http" && endpoint.Scheme != "https") ||
		endpoint.User != nil || endpoint.ForceQuery || endpoint.RawQuery != "" || endpoint.Fragment != "" {
		return nil, fmt.Errorf("LITELLM_BASE_URL must be an HTTP(S) base URL without credentials, query, or fragment")
	}
	if strings.TrimSpace(apiKey) == "" {
		return nil, fmt.Errorf("LITELLM_MASTER_KEY is required")
	}
	return &LiteLLMClient{
		baseURL: endpoint,
		apiKey:  apiKey,
		http:    &http.Client{Timeout: 5 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	}, nil
}

func (c *LiteLLMClient) Chat(messages []string, options *ChatOptions) (string, int, error) {
	type message struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	if len(messages) == 0 || options == nil || options.Model == "" {
		return "", 0, fmt.Errorf("LiteLLM requires a prompt and model")
	}
	request := struct {
		Model    string    `json:"model"`
		Messages []message `json:"messages"`
	}{Model: options.Model}
	if options.SystemMessage != "" {
		request.Messages = append(request.Messages, message{"system", options.SystemMessage})
	}
	request.Messages = append(request.Messages, message{"user", messages[len(messages)-1]})

	var reply struct {
		Choices []struct {
			Message message `json:"message"`
		} `json:"choices"`
		Usage struct {
			TotalTokens int `json:"total_tokens"`
		} `json:"usage"`
	}
	if err := c.post(context.Background(), "chat/completions", options.Model, request, &reply); err != nil {
		return "", 0, err
	}
	if len(reply.Choices) == 0 || strings.TrimSpace(reply.Choices[0].Message.Content) == "" {
		return "", 0, fmt.Errorf("LiteLLM returned no text for model %q", options.Model)
	}
	return reply.Choices[0].Message.Content, reply.Usage.TotalTokens, nil
}

// Embed returns one vector per input, in the same order as the inputs.
func (c *LiteLLMClient) Embed(ctx context.Context, model string, inputs []string) ([][]float64, error) {
	request := struct {
		Model string   `json:"model"`
		Input []string `json:"input"`
	}{Model: model, Input: inputs}
	var reply struct {
		Data []struct {
			Index     *int      `json:"index"`
			Embedding []float64 `json:"embedding"`
		} `json:"data"`
	}
	if err := c.post(ctx, "embeddings", model, request, &reply); err != nil {
		return nil, err
	}
	if len(reply.Data) != len(inputs) {
		return nil, fmt.Errorf("LiteLLM model %q returned %d embeddings for %d inputs", model, len(reply.Data), len(inputs))
	}
	vectors := make([][]float64, len(inputs))
	for _, entry := range reply.Data {
		if entry.Index == nil || *entry.Index < 0 || *entry.Index >= len(vectors) ||
			vectors[*entry.Index] != nil || len(entry.Embedding) == 0 {
			return nil, fmt.Errorf("LiteLLM model %q returned an invalid embedding or index", model)
		}
		vectors[*entry.Index] = entry.Embedding
	}
	return vectors, nil
}

func (c *LiteLLMClient) post(ctx context.Context, path, model string, request, reply any) error {
	body, err := json.Marshal(request)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL.JoinPath(path).String(), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("LiteLLM returned HTTP %d for model %q (see proxy logs)", resp.StatusCode, model)
	}
	if err := json.NewDecoder(resp.Body).Decode(reply); err != nil {
		return fmt.Errorf("decode LiteLLM response: %w", err)
	}
	return nil
}

func (c *LiteLLMClient) Upload(string) (string, error) {
	// shortcut: KONDA sends extracted text, add file support if a workflow needs provider uploads.
	return "", fmt.Errorf("LiteLLM file uploads are unsupported by KONDA")
}
