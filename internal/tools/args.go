package tools

import "fmt"

// requiredString extracts a required string argument, returning an error
// suitable for surfacing back to the LLM as a tool-level failure.
func requiredString(args map[string]any, name string) (string, error) {
	v, ok := args[name]
	if !ok {
		return "", fmt.Errorf("missing required argument %q", name)
	}
	s, ok := v.(string)
	if !ok || s == "" {
		return "", fmt.Errorf("argument %q must be a non-empty string", name)
	}
	return s, nil
}

// optionalString extracts an optional string argument, returning def if
// it's absent.
func optionalString(args map[string]any, name, def string) string {
	v, ok := args[name]
	if !ok {
		return def
	}
	s, ok := v.(string)
	if !ok {
		return def
	}
	return s
}

// optionalInt extracts an optional integer argument. JSON numbers decode
// as float64 in a map[string]any, so both float64 and int are accepted.
func optionalInt(args map[string]any, name string, def int) (int, error) {
	v, ok := args[name]
	if !ok {
		return def, nil
	}
	switch n := v.(type) {
	case float64:
		return int(n), nil
	case int:
		return n, nil
	default:
		return 0, fmt.Errorf("argument %q must be a number", name)
	}
}
