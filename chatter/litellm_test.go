package chatter

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type liteLLMTransport func(*http.Request) (*http.Response, error)

func (f liteLLMTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestLiteLLMChat(t *testing.T) {
	client, err := NewLiteLLMClient("http://litellm:4000/v1/", "sk-test")
	if err != nil {
		t.Fatal(err)
	}
	client.http.Transport = liteLLMTransport(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodPost || req.URL.Path != "/v1/chat/completions" || req.Header.Get("Authorization") != "Bearer sk-test" {
			t.Errorf("unexpected request: %s %s", req.Method, req.URL)
		}
		body, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}
		const want = `{"model":"ki-connect","messages":[{"role":"system","content":"Extract entities"},{"role":"user","content":"Hello"}]}`
		if string(body) != want {
			t.Errorf("request body = %s, want %s", body, want)
		}
		const reply = `{"choices":[{"message":{"content":"Hi"}}],"usage":{"total_tokens":8}}`
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(reply))}, nil
	})
	reply, tokens, err := client.Chat([]string{"Hello"}, &ChatOptions{Model: "ki-connect", SystemMessage: "Extract entities"})
	if err != nil || reply != "Hi" || tokens != 8 {
		t.Fatalf("Chat = (%q, %d, %v), want (%q, 8, nil)", reply, tokens, err, "Hi")
	}
}

func TestLiteLLMEmbedPreservesInputOrder(t *testing.T) {
	client, err := NewLiteLLMClient("http://litellm:4000/v1", "sk-test")
	if err != nil {
		t.Fatal(err)
	}
	client.http.Transport = liteLLMTransport(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodPost || req.URL.Path != "/v1/embeddings" || req.Header.Get("Authorization") != "Bearer sk-test" {
			t.Errorf("unexpected request: %s %s", req.Method, req.URL)
		}
		body, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}
		const want = `{"model":"ontology-embeddings","input":["first","second"]}`
		if string(body) != want {
			t.Errorf("request body = %s, want %s", body, want)
		}
		const reply = `{"data":[{"index":1,"embedding":[2]},{"index":0,"embedding":[1]}]}`
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(reply))}, nil
	})
	vectors, err := client.Embed(context.Background(), "ontology-embeddings", []string{"first", "second"})
	if err != nil || len(vectors) != 2 || vectors[0][0] != 1 || vectors[1][0] != 2 {
		t.Fatalf("Embed = (%v, %v), want ([[1] [2]], nil)", vectors, err)
	}
}
