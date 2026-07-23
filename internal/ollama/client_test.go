package ollama

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"coding-agent/internal/llm"
	"coding-agent/internal/tools"
)

func TestChat_SendsToolsAndParsesTextReply(t *testing.T) {
	var gotReq chatRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&gotReq); err != nil {
			t.Fatalf("decoding request body: %v", err)
		}
		json.NewEncoder(w).Encode(chatResponse{
			Message: wireMessage{Role: "assistant", Content: "hello there"},
			Done:    true,
		})
	}))
	defer server.Close()

	c := NewWithHTTPClient(server.URL, "qwen2.5-coder:32b-instruct", server.Client())
	reply, err := c.Chat(context.Background(),
		[]llm.Message{{Role: llm.RoleUser, Content: "hi"}},
		[]llm.ToolDefinition{{
			Name:        "read_file",
			Description: "reads a file",
			Parameters:  tools.ObjectSchema([]string{"path"}, map[string]tools.PropertySchema{"path": {Type: "string"}}),
		}},
	)
	if err != nil {
		t.Fatalf("Chat: unexpected error: %v", err)
	}

	if reply.Role != llm.RoleAssistant || reply.Content != "hello there" {
		t.Errorf("reply = %+v, want assistant/\"hello there\"", reply)
	}

	if gotReq.Model != "qwen2.5-coder:32b-instruct" {
		t.Errorf("request model = %q, want qwen2.5-coder:32b-instruct", gotReq.Model)
	}
	if gotReq.Stream {
		t.Error("request Stream = true, want false")
	}
	if len(gotReq.Tools) != 1 || gotReq.Tools[0].Function.Name != "read_file" {
		t.Errorf("request tools = %+v, want one read_file tool", gotReq.Tools)
	}
	if gotReq.Tools[0].Type != "function" {
		t.Errorf("tool type = %q, want %q", gotReq.Tools[0].Type, "function")
	}
}

func TestChat_ParsesToolCallWithObjectArguments(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(chatResponse{
			Message: wireMessage{
				Role: "assistant",
				ToolCalls: []wireToolCall{
					{Function: wireToolCallFunction{
						Name:      "read_file",
						Arguments: map[string]any{"path": "main.go"},
					}},
				},
			},
			Done: true,
		})
	}))
	defer server.Close()

	c := NewWithHTTPClient(server.URL, "qwen2.5-coder:32b-instruct", server.Client())
	reply, err := c.Chat(context.Background(), nil, nil)
	if err != nil {
		t.Fatalf("Chat: unexpected error: %v", err)
	}

	if len(reply.ToolCalls) != 1 {
		t.Fatalf("ToolCalls = %v, want 1 entry", reply.ToolCalls)
	}
	call := reply.ToolCalls[0]
	if call.Name != "read_file" {
		t.Errorf("call.Name = %q, want read_file", call.Name)
	}
	// Arguments must already be a decoded map, not a JSON string to
	// unmarshal again.
	if path, _ := call.Arguments["path"].(string); path != "main.go" {
		t.Errorf("call.Arguments[\"path\"] = %v, want \"main.go\"", call.Arguments["path"])
	}
}

func TestChat_FeedsToolResultsBackInOrder(t *testing.T) {
	var gotReq chatRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&gotReq)
		json.NewEncoder(w).Encode(chatResponse{
			Message: wireMessage{Role: "assistant", Content: "done"},
			Done:    true,
		})
	}))
	defer server.Close()

	c := NewWithHTTPClient(server.URL, "m", server.Client())
	messages := []llm.Message{
		{Role: llm.RoleUser, Content: "read two files"},
		{Role: llm.RoleAssistant, ToolCalls: []llm.ToolCall{
			{Name: "read_file", Arguments: map[string]any{"path": "a.go"}},
			{Name: "read_file", Arguments: map[string]any{"path": "b.go"}},
		}},
		{Role: llm.RoleTool, ToolName: "read_file", Content: "contents of a.go"},
		{Role: llm.RoleTool, ToolName: "read_file", Content: "contents of b.go"},
	}
	if _, err := c.Chat(context.Background(), messages, nil); err != nil {
		t.Fatalf("Chat: unexpected error: %v", err)
	}

	if len(gotReq.Messages) != 4 {
		t.Fatalf("sent %d messages, want 4", len(gotReq.Messages))
	}
	if gotReq.Messages[2].Content != "contents of a.go" || gotReq.Messages[3].Content != "contents of b.go" {
		t.Errorf("tool results out of order: %+v", gotReq.Messages[2:4])
	}
}

func TestChat_NonOKStatusIsError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"model not found"}`))
	}))
	defer server.Close()

	c := NewWithHTTPClient(server.URL, "missing-model", server.Client())
	if _, err := c.Chat(context.Background(), nil, nil); err == nil {
		t.Error("Chat: want error for non-200 status, got nil")
	}
}

func TestChat_ContextCancellationPropagates(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	c := NewWithHTTPClient(server.URL, "m", server.Client())
	if _, err := c.Chat(ctx, nil, nil); err == nil {
		t.Error("Chat: want error for cancelled context, got nil")
	}
}
