// @author Seok Kyun. Choi.
// @since 2026-07-08
package climcp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// RegisterCLITool registers an MCP tool on server that shells out to bin.
// toArgs maps the tool's typed input to CLI arguments; the CLI's agent-mode
// JSON payload becomes the tool result's text content, and a failed
// invocation is reported as an MCP tool error rather than a protocol error.
func RegisterCLITool[In any](server *mcp.Server, tool *mcp.Tool, bin string, toArgs func(In) []string) {
	mcp.AddTool(server, tool, func(ctx context.Context, req *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		data, err := Run(ctx, bin, withProfile(in, toArgs(in)))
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
		data, err := RunWithTempFile(ctx, bin, withProfile(in, toArgs(in)), toContent(in))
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

// RegisterCLIToolWithNamedFile is like RegisterCLIToolWithTempFile, but for
// binary content whose file name matters to the wrapped CLI (see
// RunWithNamedFile). toFilename supplies the exact file name, and
// toContentBase64 supplies the file's content base64-encoded — MCP tool
// input/output is text, so binary content travels as base64 in both
// directions (see RegisterCLIToolWithOutputFile for the reverse case).
func RegisterCLIToolWithNamedFile[In any](server *mcp.Server, tool *mcp.Tool, bin string, toArgs func(In) []string, toFilename func(In) string, toContentBase64 func(In) string) {
	mcp.AddTool(server, tool, func(ctx context.Context, req *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		content, decodeErr := base64.StdEncoding.DecodeString(toContentBase64(in))
		if decodeErr != nil {
			err := fmt.Errorf("content_base64을 디코딩할 수 없습니다: %w", decodeErr)
			result := &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}},
			}
			result.SetError(err)
			return result, nil, nil
		}

		data, err := RunWithNamedFile(ctx, bin, withProfile(in, toArgs(in)), toFilename(in), content)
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

// downloadResult is the JSON text content RegisterCLIToolWithOutputFile
// returns: the CLI's own --agent metadata plus the downloaded file's
// content, base64-encoded (MCP tool results carry text, not raw binary).
type downloadResult struct {
	Meta          json.RawMessage `json:"meta"`
	ContentBase64 string          `json:"content_base64"`
}

// RegisterCLIToolWithOutputFile is like RegisterCLITool, but for CLI commands
// that write their result to a local file (via an --output-style flag) that
// toArgs does not itself append — RunWithOutputFile supplies the temp path
// and reads the file back. The MCP result combines the CLI's metadata and
// the file's base64-encoded content into one JSON text payload.
func RegisterCLIToolWithOutputFile[In any](server *mcp.Server, tool *mcp.Tool, bin string, toArgs func(In) []string) {
	mcp.AddTool(server, tool, func(ctx context.Context, req *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		meta, content, err := RunWithOutputFile(ctx, bin, withProfile(in, toArgs(in)))
		if err != nil {
			result := &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}},
			}
			result.SetError(err)
			return result, nil, nil
		}

		data, marshalErr := json.Marshal(downloadResult{Meta: meta, ContentBase64: base64.StdEncoding.EncodeToString(content)})
		if marshalErr != nil {
			result := &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: marshalErr.Error()}},
			}
			result.SetError(marshalErr)
			return result, nil, nil
		}

		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: string(data)}},
		}, nil, nil
	})
}
