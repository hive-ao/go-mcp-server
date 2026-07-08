// @author Seok Kyun. Choi.
// @since 2026-07-08
package climcp

import (
	"context"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// RegisterCLITool registers an MCP tool on server that shells out to bin.
// toArgs maps the tool's typed input to CLI arguments; the CLI's agent-mode
// JSON payload becomes the tool result's text content, and a failed
// invocation is reported as an MCP tool error rather than a protocol error.
func RegisterCLITool[In any](server *mcp.Server, tool *mcp.Tool, bin string, toArgs func(In) []string) {
	mcp.AddTool(server, tool, func(ctx context.Context, req *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		data, err := Run(ctx, bin, toArgs(in))
		if err != nil {
			result := &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}},
			}
			result.SetError(err)
			return result, nil, nil
		}

		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: string(data)}},
		}, nil, nil
	})
}

// RegisterRefusedTool registers an MCP tool on server that never touches bin
// or the underlying API — it always returns message as a tool error. It
// exists so a delete-shaped operation is still discoverable and callable by
// an AI caller, but always resolves to a clear "a human must do this
// directly" message instead of silently having no such tool at all.
func RegisterRefusedTool[In any](server *mcp.Server, tool *mcp.Tool, message string) {
	mcp.AddTool(server, tool, func(ctx context.Context, req *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		result := &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: message}},
		}
		result.SetError(errors.New(message))
		return result, nil, nil
	})
}

// RegisterCLIToolWithTempFile is like RegisterCLITool, but toContent renders
// the tool input into a markdown file body that is written to a temp file
// and passed as the CLI's final positional argument (see RunWithTempFile).
func RegisterCLIToolWithTempFile[In any](server *mcp.Server, tool *mcp.Tool, bin string, toArgs func(In) []string, toContent func(In) string) {
	mcp.AddTool(server, tool, func(ctx context.Context, req *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		data, err := RunWithTempFile(ctx, bin, toArgs(in), toContent(in))
		if err != nil {
			result := &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}},
			}
			result.SetError(err)
			return result, nil, nil
		}

		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: string(data)}},
		}, nil, nil
	})
}
