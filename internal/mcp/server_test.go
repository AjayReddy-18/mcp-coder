package mcp

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"testing"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"coding-agent/internal/config"
	"coding-agent/internal/llm"
	"coding-agent/internal/runtime"
)

// scriptedClient is a minimal deterministic fake llm.Client, mirroring
// internal/runtime's test double, so this package can exercise a full
// implement() call without a real Ollama server.
type scriptedClient struct {
	responses []llm.Message
	calls     int
}

func (s *scriptedClient) Chat(ctx context.Context, messages []llm.Message, toolDefs []llm.ToolDefinition) (llm.Message, error) {
	if s.calls >= len(s.responses) {
		return llm.Message{}, fmt.Errorf("scriptedClient: no scripted response for call %d", s.calls+1)
	}
	reply := s.responses[s.calls]
	s.calls++
	return reply, nil
}

func toolCallMessage(name string, args map[string]any) llm.Message {
	return llm.Message{Role: llm.RoleAssistant, ToolCalls: []llm.ToolCall{{Name: name, Arguments: args}}}
}

// connectInMemory wires a server and client together over an in-memory
// transport pair and returns a connected ClientSession, cleaned up via
// t.Cleanup. clientOpts may be nil.
func connectInMemory(t *testing.T, server *sdkmcp.Server, clientOpts *sdkmcp.ClientOptions) *sdkmcp.ClientSession {
	t.Helper()
	ctx := context.Background()

	serverTransport, clientTransport := sdkmcp.NewInMemoryTransports()

	serverDone := make(chan error, 1)
	go func() { serverDone <- server.Run(ctx, serverTransport) }()

	client := sdkmcp.NewClient(&sdkmcp.Implementation{Name: "test-client", Version: "v0.0.0"}, clientOpts)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("client.Connect: %v", err)
	}
	t.Cleanup(func() {
		session.Close()
		<-serverDone
	})
	return session
}

func TestImplementTool_SuccessReturnsSummaryAsText(t *testing.T) {
	repo := t.TempDir()
	client := &scriptedClient{responses: []llm.Message{
		toolCallMessage("write_file", map[string]any{"path": "out.txt", "content": "hi"}),
		toolCallMessage("finish", map[string]any{"summary": "wrote out.txt"}),
	}}
	agent := runtime.New(client, testConfig(), testLogger())
	server := NewServer(agent, &sdkmcp.Implementation{Name: "coding-agent-test", Version: "v0.0.0"})

	session := connectInMemory(t, server, nil)
	res, err := session.CallTool(context.Background(), &sdkmcp.CallToolParams{
		Name:      "implement",
		Arguments: map[string]any{"prompt": "write a file", "repository": repo},
	})
	if err != nil {
		t.Fatalf("CallTool: unexpected error: %v", err)
	}
	if res.IsError {
		t.Fatalf("CallTool: unexpected IsError result: %+v", res.Content)
	}

	text := firstText(t, res)
	if text != "wrote out.txt" {
		t.Errorf("result text = %q, want %q", text, "wrote out.txt")
	}
	if _, statErr := os.Stat(filepath.Join(repo, "out.txt")); statErr != nil {
		t.Errorf("expected out.txt to exist: %v", statErr)
	}
}

func TestImplementTool_StalledSessionReturnsIsError(t *testing.T) {
	repo := t.TempDir()
	client := &scriptedClient{responses: []llm.Message{
		{Role: llm.RoleAssistant, Content: "thinking"},
		{Role: llm.RoleAssistant, Content: "still thinking"},
	}}
	agent := runtime.New(client, testConfig(), testLogger())
	server := NewServer(agent, &sdkmcp.Implementation{Name: "coding-agent-test", Version: "v0.0.0"})

	session := connectInMemory(t, server, nil)
	res, err := session.CallTool(context.Background(), &sdkmcp.CallToolParams{
		Name:      "implement",
		Arguments: map[string]any{"prompt": "do something", "repository": repo},
	})
	if err != nil {
		t.Fatalf("CallTool: unexpected error: %v", err)
	}
	if !res.IsError {
		t.Error("CallTool: want IsError=true for a stalled session")
	}
}

func TestImplementTool_OnlyExposesImplement(t *testing.T) {
	repo := t.TempDir()
	agent := runtime.New(&scriptedClient{}, testConfig(), testLogger())
	server := NewServer(agent, &sdkmcp.Implementation{Name: "coding-agent-test", Version: "v0.0.0"})

	session := connectInMemory(t, server, nil)
	tools, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools: unexpected error: %v", err)
	}
	if len(tools.Tools) != 1 || tools.Tools[0].Name != "implement" {
		t.Errorf("exposed tools = %v, want exactly [implement]", toolNames(tools.Tools))
	}

	_, err = session.CallTool(context.Background(), &sdkmcp.CallToolParams{
		Name:      "read_file",
		Arguments: map[string]any{"path": "x", "repository": repo},
	})
	if err == nil {
		t.Error("CallTool(\"read_file\"): want error, internal tools must not be exposed over MCP")
	}
}

func TestImplementTool_SendsProgressNotificationsWhenTokenGiven(t *testing.T) {
	repo := t.TempDir()
	client := &scriptedClient{responses: []llm.Message{
		toolCallMessage("write_file", map[string]any{"path": "out.txt", "content": "hi"}),
		toolCallMessage("finish", map[string]any{"summary": "done"}),
	}}
	agent := runtime.New(client, testConfig(), testLogger())
	server := NewServer(agent, &sdkmcp.Implementation{Name: "coding-agent-test", Version: "v0.0.0"})

	var mu sync.Mutex
	var notifications []string
	clientOpts := &sdkmcp.ClientOptions{
		ProgressNotificationHandler: func(ctx context.Context, req *sdkmcp.ProgressNotificationClientRequest) {
			mu.Lock()
			notifications = append(notifications, req.Params.Message)
			mu.Unlock()
		},
	}

	session := connectInMemory(t, server, clientOpts)
	params := &sdkmcp.CallToolParams{
		Name:      "implement",
		Arguments: map[string]any{"prompt": "write a file", "repository": repo},
	}
	params.SetProgressToken("progress-token-1")

	if _, err := session.CallTool(context.Background(), params); err != nil {
		t.Fatalf("CallTool: unexpected error: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	want := []string{"iteration 1: calling write_file", "iteration 2: calling finish"}
	if len(notifications) != len(want) {
		t.Fatalf("notifications = %v, want %v", notifications, want)
	}
	for i, w := range want {
		if notifications[i] != w {
			t.Errorf("notifications[%d] = %q, want %q", i, notifications[i], w)
		}
	}
}

func TestImplementTool_NoProgressNotificationsWithoutToken(t *testing.T) {
	repo := t.TempDir()
	client := &scriptedClient{responses: []llm.Message{
		toolCallMessage("finish", map[string]any{"summary": "done"}),
	}}
	agent := runtime.New(client, testConfig(), testLogger())
	server := NewServer(agent, &sdkmcp.Implementation{Name: "coding-agent-test", Version: "v0.0.0"})

	var mu sync.Mutex
	var notifications []string
	clientOpts := &sdkmcp.ClientOptions{
		ProgressNotificationHandler: func(ctx context.Context, req *sdkmcp.ProgressNotificationClientRequest) {
			mu.Lock()
			notifications = append(notifications, req.Params.Message)
			mu.Unlock()
		},
	}

	session := connectInMemory(t, server, clientOpts)
	if _, err := session.CallTool(context.Background(), &sdkmcp.CallToolParams{
		Name:      "implement",
		Arguments: map[string]any{"prompt": "do something", "repository": repo},
	}); err != nil {
		t.Fatalf("CallTool: unexpected error: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(notifications) != 0 {
		t.Errorf("notifications = %v, want none when the client supplied no progress token", notifications)
	}
}

func firstText(t *testing.T, res *sdkmcp.CallToolResult) string {
	t.Helper()
	if len(res.Content) == 0 {
		t.Fatal("result has no content")
	}
	tc, ok := res.Content[0].(*sdkmcp.TextContent)
	if !ok {
		t.Fatalf("result content[0] = %T, want *sdkmcp.TextContent", res.Content[0])
	}
	return tc.Text
}

func toolNames(tools []*sdkmcp.Tool) []string {
	names := make([]string, len(tools))
	for i, tl := range tools {
		names[i] = tl.Name
	}
	return names
}

func testConfig() config.Config {
	return config.Config{MaxIterations: 10, MaxToolOutputBytes: 10_000}
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}
