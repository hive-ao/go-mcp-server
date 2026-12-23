// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// AuthStatusInput is the input for auth_status.
type AuthStatusInput struct{ climcp.ProfileInput }

// APIGetInput is the input for api_get.
type APIGetInput struct {
	climcp.ProfileInput
	API   string   `json:"api,omitempty" jsonschema:"gmail (default) | chat | calendar | drive | keep | docs | sheets | slides | tasks | contacts | forms | meet | searchconsole | ads"`
	Path  string   `json:"path" jsonschema:"path after the API base URL, e.g. users/me/labels (gmail), files (drive)"`
	Query []string `json:"query,omitempty" jsonschema:"query string entries as key=value, e.g. pageSize=5"`
}

// APIWriteInput is the input for api_write.
type APIWriteInput struct {
	climcp.ProfileInput
	API    string   `json:"api,omitempty" jsonschema:"gmail (default) | chat | calendar | drive | keep | docs | sheets | slides | tasks | contacts | forms | meet | searchconsole"`
	Method string   `json:"method" jsonschema:"POST | PUT | PATCH"`
	Path   string   `json:"path" jsonschema:"path after the API base URL"`
	Query  []string `json:"query,omitempty" jsonschema:"query string entries as key=value"`
	Body   string   `json:"body,omitempty" jsonschema:"request body (JSON text)"`
}

// apiArgs validates the caller-controlled parts of an api call so they cannot
// be read as google-cli flags.
func apiArgs(api, path string, query []string) ([]string, error) {
	switch api {
	case "", "gmail", "chat", "calendar", "drive", "keep", "docs", "sheets", "slides", "tasks", "contacts", "forms", "meet", "searchconsole", "ads":
	default:
		return nil, fmt.Errorf("api는 gmail, chat, calendar, drive, keep, docs, sheets, slides, tasks, contacts, forms, meet, searchconsole, ads 중 하나여야 합니다: %q", api)
	}
	if path == "" || strings.HasPrefix(path, "-") {
		return nil, fmt.Errorf("path는 비어 있거나 '-'로 시작할 수 없습니다")
	}
	args := []string{"api", path}
	if api != "" {
		args = append(args, "--api", api)
	}
	for _, q := range query {
		if strings.HasPrefix(q, "-") {
			return nil, fmt.Errorf("query 항목은 '-'로 시작할 수 없습니다: %q", q)
		}
		args = append(args, "-f", q)
	}
	return args, nil
}

func toolError(err error) *mcp.CallToolResult {
	res := &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}
	res.SetError(err)
	return res
}

func textResult(data []byte) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(data)}}}
}

func profileArgs(p climcp.ProfileInput, args []string) []string {
	if p.Profile == "" {
		return args
	}
	return append([]string{"--profile", p.Profile}, args...)
}

func registerAPI(s *mcp.Server, bin string) {
	reg(s, bin, "auth_status", "Show the sign-in state (OAuth client, whether a refresh token exists). No network call and no token values. Signing in (google-cli auth login) needs a browser, so a person does it", func(AuthStatusInput) []string { return []string{"auth", "status"} })

	mcp.AddTool(s, &mcp.Tool{Name: "api_get", Annotations: annotationsFor("api_get"), Description: "Call a Google REST API (Gmail, Chat, Calendar, Drive, Keep, Docs, Sheets, Slides, Tasks, People, Forms, Meet, Search Console, Ads) with GET — the escape hatch for what the other tools do not cover; returns the JSON response"},
		func(ctx context.Context, _ *mcp.CallToolRequest, in APIGetInput) (*mcp.CallToolResult, any, error) {
			args, err := apiArgs(in.API, in.Path, in.Query)
			if err != nil {
				return toolError(err), nil, nil
			}
			data, err := climcp.Run(ctx, bin, profileArgs(in.ProfileInput, args))
			if err != nil {
				return toolError(err), nil, nil
			}
			return textResult(data), nil, nil
		})

	mcp.AddTool(s, &mcp.Tool{Name: "api_write", Description: "Call a Google REST API with POST, PUT or PATCH. DELETE is never offered." + blocked + " The allow list entry is `api <METHOD>`."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in APIWriteInput) (*mcp.CallToolResult, any, error) {
			method := strings.ToUpper(strings.TrimSpace(in.Method))
			if method != "POST" && method != "PUT" && method != "PATCH" {
				return toolError(fmt.Errorf("method는 POST, PUT, PATCH 중 하나여야 합니다 (DELETE는 열지 않는다): %q", in.Method)), nil, nil
			}
			args, err := apiArgs(in.API, in.Path, in.Query)
			if err != nil {
				return toolError(err), nil, nil
			}
			args = append(args, "-X", method, "--input")
			data, err := climcp.RunWithTempFile(ctx, bin, profileArgs(in.ProfileInput, args), in.Body)
			if err != nil {
				return toolError(err), nil, nil
			}
			return textResult(data), nil, nil
		})
}
