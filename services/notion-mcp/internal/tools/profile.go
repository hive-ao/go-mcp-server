// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"gopkg.in/yaml.v3"
)

// configDataEnv carries the whole notion-cli configuration (the same YAML as
// the file); notion-cli reads it instead of the file when it is set.
const configDataEnv = "NOTION_CLI_CONFIG_DATA"

// ProfileListInput is the input for the profile_list tool.
type ProfileListInput struct{}

// profileEntry is one profile of profile_list. It never carries the token:
// TokenSet says only whether the configuration holds one.
type profileEntry struct {
	Name     string `json:"name"`
	Default  bool   `json:"default"`
	URL      string `json:"url,omitempty"`
	TokenSet bool   `json:"token_set"`
}

type profileShape struct {
	URL   string `yaml:"url"`
	Token string `yaml:"token"`
}

type configShape struct {
	Default  profileShape            `yaml:"default"`
	Profiles map[string]profileShape `yaml:"profiles"`
}

// listProfiles names the profiles of the notion-cli configuration in data: the
// profile "default" first, then profiles.<name> in name order.
func listProfiles(data []byte) ([]profileEntry, error) {
	var cfg configShape
	if len(data) > 0 {
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return nil, fmt.Errorf("설정을 해석할 수 없습니다: %w", err)
		}
	}
	list := []profileEntry{{Name: "default", Default: true, URL: cfg.Default.URL, TokenSet: cfg.Default.Token != ""}}
	names := make([]string, 0, len(cfg.Profiles))
	for name := range cfg.Profiles {
		if name != "default" {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		p := cfg.Profiles[name]
		list = append(list, profileEntry{Name: name, URL: p.URL, TokenSet: p.Token != ""})
	}
	return list, nil
}

// configData returns the configuration text notion-cli would read:
// NOTION_CLI_CONFIG_DATA when set, otherwise ~/.notion-cli/config.yaml (nil
// when the file does not exist).
func configData() ([]byte, error) {
	if v := os.Getenv(configDataEnv); v != "" {
		return []byte(v), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(filepath.Join(home, ".notion-cli", "config.yaml"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("설정 파일을 읽을 수 없습니다: %w", err)
	}
	return b, nil
}

// registerProfile adds profile_list. notion-cli has no command that lists its
// profiles, so the tool reads the configuration itself.
func registerProfile(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "profile_list",
		Description: "List the configured notion-cli profiles (name, which is the default, API URL, whether a token is set). A profile is one Notion workspace (one integration token). Every other tool takes an optional `profile` input; omit it for the default profile.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ ProfileListInput) (*mcp.CallToolResult, any, error) {
		data, err := configData()
		var list []profileEntry
		if err == nil {
			list, err = listProfiles(data)
		}
		if err != nil {
			res := &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}
			res.SetError(err)
			return res, nil, nil
		}
		out, _ := json.Marshal(map[string]any{"profiles": list})
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(out)}}}, nil, nil
	})
}
