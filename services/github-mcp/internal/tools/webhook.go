// @author Seok Kyun. Choi.
// @since 2026-07-13
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// WebhookApplyInput is the input for the webhook_apply tool.
type WebhookApplyInput struct {
	climcp.ProfileInput
	Repo        string   `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	URL         string   `json:"url,omitempty" jsonschema:"webhook URL; omit to apply config.yaml's repo.webhooks instead"`
	Secret      string   `json:"secret,omitempty" jsonschema:"webhook secret (used only with url)"`
	ContentType string   `json:"content_type,omitempty" jsonschema:"json or form (used only with url, default: json)"`
	Events      []string `json:"events,omitempty" jsonschema:"event names (used only with url, default: [push])"`
}

func registerWebhook(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "webhook_apply",
		Description: "Declaratively register a webhook on a GitHub repository (existing webhooks with the same URL are skipped). Applies config.yaml's repo.webhooks when url is omitted",
	}, bin, func(in WebhookApplyInput) []string {
		args := []string{"webhook", "apply"}
		args = appendStr(args, "--repo", in.Repo)
		args = appendStr(args, "--url", in.URL)
		args = appendStr(args, "--secret", in.Secret)
		args = appendStr(args, "--content-type", in.ContentType)
		args = appendStrSlice(args, "--events", in.Events)
		return args
	})
}
