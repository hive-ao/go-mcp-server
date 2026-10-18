// @author Seok Kyun. Choi.
// @since 2026-08-23
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// AlertRuleViewInput is the input for the alert_rule_view tool.
type AlertRuleViewInput struct {
	climcp.ProfileInput
	UID string `json:"uid" jsonschema:"alert rule UID"`
}

// AlertRuleListInput is the input for the alert_rule_list tool.
type AlertRuleListInput struct {
	climcp.ProfileInput
}

// AlertContactPointListInput is the input for the alert_contact_point_list tool.
type AlertContactPointListInput struct {
	climcp.ProfileInput
}

// AlertPolicyViewInput is the input for the alert_policy_view tool.
type AlertPolicyViewInput struct {
	climcp.ProfileInput
}

// AlertFiringInput is the input for the alert_firing tool.
type AlertFiringInput struct {
	climcp.ProfileInput
}

func registerAlert(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "alert_rule_list",
		Description: "List every Grafana-managed alert rule",
	}, bin, func(in AlertRuleListInput) []string {
		return []string{"alert", "rule", "list"}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "alert_rule_view",
		Description: "Show a Grafana alert rule's details by UID",
	}, bin, func(in AlertRuleViewInput) []string {
		return []string{"alert", "rule", "view", in.UID}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "alert_contact_point_list",
		Description: "List notification contact points. Sensitive settings (URLs, tokens) are masked",
	}, bin, func(in AlertContactPointListInput) []string {
		return []string{"alert", "contact-point", "list"}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "alert_policy_view",
		Description: "Show the notification routing policy tree",
	}, bin, func(in AlertPolicyViewInput) []string {
		return []string{"alert", "policy", "view"}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "alert_firing",
		Description: "List alerts currently firing (or recently resolved) in Grafana's embedded Alertmanager",
	}, bin, func(in AlertFiringInput) []string {
		return []string{"alert", "firing"}
	})
}
