//go:build testlogin

package tools

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// mcpAdd puts a tool on an MCP server: staging's build only, as /mcp itself.
type mcpAdd func(*mcp.Server, *Session)

func forMCP[In, Out any](t Tool, fn func(context.Context, *Session, In) (Out, error)) mcpAdd {
	return func(server *mcp.Server, s *Session) {
		mcp.AddTool(server, &mcp.Tool{
			Name:        t.Name,
			Description: t.Description,
			Annotations: &mcp.ToolAnnotations{ReadOnlyHint: !t.Write, IdempotentHint: !t.Write},
		}, func(ctx context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, Out, error) {
			out, err := fn(ctx, s, in)
			return nil, out, err
		})
	}
}

// Register adds to server the tools the person may use (item 37: the rest are not even listed).
func Register(server *mcp.Server, s *Session) {
	for _, t := range All() {
		if t.Allowed(s) {
			t.add(server, s)
		}
	}
}
