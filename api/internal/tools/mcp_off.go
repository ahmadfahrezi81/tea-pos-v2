//go:build !testlogin

package tools

import "context"

// mcpAdd is empty without -tags testlogin: production's programs carry no MCP code.
type mcpAdd struct{}

func forMCP[In, Out any](Tool, func(context.Context, *Session, In) (Out, error)) mcpAdd {
	return mcpAdd{}
}
