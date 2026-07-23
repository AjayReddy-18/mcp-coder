package runtime

import (
	"coding-agent/internal/config"
	"coding-agent/internal/llm"
	"coding-agent/internal/tools"
)

// buildRegistry constructs the set of tools available to a session,
// scoped to repoRoot. This is the one place that decides which tools ship
// by default - adding a tool later (e.g. run_terminal, git_diff) means
// adding one line here, not touching the loop or dispatcher.
func buildRegistry(repoRoot string, cfg config.Config) *tools.Registry {
	r := tools.NewRegistry()
	r.Register(tools.NewReadFileTool(repoRoot, cfg.MaxToolOutputBytes))
	r.Register(tools.NewWriteFileTool(repoRoot))
	r.Register(tools.NewListDirectoryTool(repoRoot))
	r.Register(tools.NewSearchFilesTool(repoRoot, cfg.MaxToolOutputBytes))
	r.Register(tools.NewRunTerminalTool(repoRoot, cfg.ToolTimeout, cfg.MaxToolOutputBytes, cfg.TerminalDenylist))
	r.Register(tools.NewGitDiffTool(repoRoot, cfg.ToolTimeout, cfg.MaxToolOutputBytes))
	r.Register(tools.NewRunTestsTool(repoRoot, cfg.ToolTimeout, cfg.MaxToolOutputBytes))
	r.Register(tools.NewFinishTool())
	return r
}

// toolDefinitions renders a registry's tools into the provider-agnostic
// shape the LLM client advertises to the model.
func toolDefinitions(registry *tools.Registry) []llm.ToolDefinition {
	list := registry.List()
	out := make([]llm.ToolDefinition, len(list))
	for i, t := range list {
		out[i] = llm.ToolDefinition{Name: t.Name(), Description: t.Description(), Parameters: t.Parameters()}
	}
	return out
}
