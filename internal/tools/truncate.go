package tools

import "fmt"

// truncate caps content to maxBytes, appending a marker noting how many
// bytes were cut so the LLM knows the output is incomplete rather than
// mistaking the cut point for EOF. maxBytes <= 0 disables truncation.
func truncate(content string, maxBytes int) string {
	if maxBytes <= 0 || len(content) <= maxBytes {
		return content
	}
	cut := len(content) - maxBytes
	return content[:maxBytes] + fmt.Sprintf("\n... [truncated %d bytes]", cut)
}
