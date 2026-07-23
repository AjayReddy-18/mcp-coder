# coding-agent

A local coding agent that exposes itself as an MCP server, so that Cursor
(or any MCP client) can delegate software implementation tasks to it.

```
Cursor -> MCP server (internal/mcp) -> Agent Runtime (internal/runtime)
       -> Ollama/Qwen (internal/ollama, internal/llm) -> Tools (internal/tools)
       -> Filesystem / Terminal / Git
```

The MCP server is a thin transport: it exposes exactly one tool,
`implement(prompt, repository)`. Everything else - reading/writing files,
running shell commands, running tests, inspecting git diffs - is an
internal tool the agent runtime dispatches to on the model's behalf. The
model (Qwen, via Ollama) never touches the filesystem or a shell directly.

## Building and running

```
go build -o bin/coding-agent-server ./cmd/server
./bin/coding-agent-server
```

The server speaks MCP over stdio, so it's meant to be spawned by an MCP
client (Cursor), not run interactively. Logs go to stderr (stdout carries
the MCP protocol stream); shutdown is graceful on `SIGINT`/`SIGTERM` or when
the client closes the connection.

To point Cursor at it, configure a local MCP server whose command is the
built binary. Cursor will then have one tool available, `implement`, which
takes `prompt` and `repository` (an absolute path to a git repository).

## Configuration

All configuration is via environment variables; every one has a
production-sane default (see `internal/config/config.go`):

| Variable | Default | Meaning |
|---|---|---|
| `AGENT_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, or `error` |
| `AGENT_OLLAMA_HOST` | `http://localhost:11434` | Ollama server base URL |
| `AGENT_OLLAMA_MODEL` | `qwen2.5-coder:32b-instruct` | Model tag requested for every chat completion |
| `AGENT_MAX_ITERATIONS` | `40` | LLM turns before a session is aborted as incomplete |
| `AGENT_TOOL_TIMEOUT` | `5m` | Max duration of a single tool execution (`run_terminal`, `run_tests`, `git_diff`) |
| `AGENT_MAX_TOOL_OUTPUT_BYTES` | `200000` | Cap on a single tool result's size, to protect the model's context window |
| `AGENT_TERMINAL_DENYLIST` | (empty) | Comma-separated command substrings `run_terminal`/`run_tests` will refuse to execute |

`AGENT_TERMINAL_DENYLIST` is empty by default: this is a local dev tool
running on your own machine with the same trust model as Aider/Cline, not a
hardened sandbox. Every filesystem/terminal tool is still confined to the
target repository's directory tree (`internal/tools/sandbox.go` rejects
`../` traversal and symlinks that point outside it).

## Tools available to the model

`read_file`, `write_file`, `list_directory`, `search_files`, `run_terminal`,
`run_tests`, `git_diff`, `finish` - see `internal/tools` for each one's
exact behavior. `run_tests` auto-detects a test command from common project
marker files (`go.mod`, `package.json`, `pyproject.toml`,
`requirements.txt`, `Makefile`) unless the model passes an explicit
command.

## Development

```
go build ./...
go test ./... -race
```

Every package has unit tests; `internal/runtime` and `internal/mcp` are
tested against fake/scripted LLM clients rather than a real Ollama server,
so the full agent loop and MCP transport are covered without any external
dependency.
