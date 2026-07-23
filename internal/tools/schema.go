package tools

// ParamSchema is a minimal, provider-agnostic JSON Schema "object" node
// describing a tool's parameters. It carries enough structure to be
// rendered into whatever shape a specific LLM client or MCP transport
// requires, without this package depending on either.
type ParamSchema struct {
	Type       string                    `json:"type"`
	Properties map[string]PropertySchema `json:"properties,omitempty"`
	Required   []string                  `json:"required,omitempty"`
}

// PropertySchema describes a single parameter.
type PropertySchema struct {
	Type        string          `json:"type"`
	Description string          `json:"description,omitempty"`
	Items       *PropertySchema `json:"items,omitempty"`
}

// ObjectSchema is a small builder for the common case of an object schema
// with a fixed set of named properties and required fields.
func ObjectSchema(required []string, properties map[string]PropertySchema) ParamSchema {
	return ParamSchema{
		Type:       "object",
		Properties: properties,
		Required:   required,
	}
}
