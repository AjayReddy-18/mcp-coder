package tools

import "context"

// FinishTool signals that the LLM considers the implementation task
// complete. It performs no filesystem/terminal work; it only produces a
// terminal Result, which is what actually stops the agent loop.
type FinishTool struct{}

// NewFinishTool returns the finish tool.
func NewFinishTool() *FinishTool {
	return &FinishTool{}
}

func (t *FinishTool) Name() string { return "finish" }

func (t *FinishTool) Description() string {
	return "Call this when the implementation task is complete, with a summary of what was " +
		"done. This ends the session."
}

func (t *FinishTool) Parameters() ParamSchema {
	return ObjectSchema([]string{"summary"}, map[string]PropertySchema{
		"summary": {Type: "string", Description: "A summary of the work completed"},
	})
}

func (t *FinishTool) Execute(ctx context.Context, args map[string]any) (Result, error) {
	summary, err := requiredString(args, "summary")
	if err != nil {
		return Result{Content: err.Error(), IsError: true}, nil
	}
	return Result{Content: summary, Terminal: true}, nil
}
