package tools

import (
	"encoding/json"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// fakeTerraform stands in for terraform (via TERRAFORM_CLI_BIN, read by
// terraform-cli): it records its argv and answers validate -json with a valid
// result.
const fakeTerraform = `#!/bin/sh
echo "$*" >> "$FAKE_TF_LOG"
for a in "$@"; do
  case "$a" in
    validate) echo '{"format_version":"1.0","valid":true,"error_count":0,"warning_count":0,"diagnostics":[]}'; exit 0 ;;
    version) echo '{"terraform_version":"1.9.8","platform":"linux_amd64","provider_selections":{},"terraform_outdated":false}'; exit 0 ;;
  esac
done
exit 0
`

// TestIntegration runs the tools against a real terraform-cli binary with a
// fake terraform. It is skipped unless TERRAFORM_MCP_CLI_BIN points at one.
func TestIntegration(t *testing.T) {
	bin := os.Getenv("TERRAFORM_MCP_CLI_BIN")
	if bin == "" {
		t.Skip("TERRAFORM_MCP_CLI_BIN가 없어 건너뜀")
	}
	dir := t.TempDir()
	tf := filepath.Join(dir, "terraform")
	if err := os.WriteFile(tf, []byte(fakeTerraform), 0o755); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(dir, "argv.log")
	t.Setenv("TERRAFORM_CLI_BIN", tf)
	t.Setenv("FAKE_TF_LOG", log)
	skipIfAllowFileExists(t)
	work := filepath.Join(dir, "infra")
	if err := os.Mkdir(work, 0o755); err != nil {
		t.Fatal(err)
	}
	s := connect(t, bin)

	text, isErr := callText(t, s, "validate", map[string]any{"dir": work})
	if isErr {
		t.Fatalf("validate: %s", text)
	}
	var v struct {
		Valid      bool `json:"valid"`
		ErrorCount int  `json:"error_count"`
	}
	if err := json.Unmarshal([]byte(text), &v); err != nil || !v.Valid || v.ErrorCount != 0 {
		t.Fatalf("validate data = %s (err %v)", text, err)
	}

	text, isErr = callText(t, s, "apply", map[string]any{"dir": work, "plan_file": "tfplan"})
	if !isErr || !strings.HasPrefix(text, "not_allowed: ") {
		t.Fatalf("apply: want not_allowed, got isErr=%v %q", isErr, text)
	}

	text, isErr = callText(t, s, "output", map[string]any{"name": "--show-sensitive"})
	if !isErr || !strings.Contains(text, "-로 시작") {
		t.Fatalf("output: want input error, got isErr=%v %q", isErr, text)
	}

	calls, _ := os.ReadFile(log)
	if got := strings.TrimSpace(string(calls)); got != "-chdir="+work+" validate -no-color -json" {
		t.Errorf("terraform calls = %q (apply must not reach terraform)", got)
	}
}

// skipIfAllowFileExists skips when the person running the tests has a real
// allow list: the CLI's allow file can't be moved by an environment variable
// (go-platform-cli pkg/guard), so these "closed by default" checks would
// depend on it.
func skipIfAllowFileExists(t *testing.T) {
	t.Helper()
	u, err := user.LookupId(strconv.Itoa(os.Getuid()))
	if err != nil {
		return
	}
	p := filepath.Join(u.HomeDir, ".config", "hive-cli", "allow.yaml")
	if _, err := os.Stat(p); err == nil {
		t.Skipf("%s가 있어 기본으로 막힘을 시험할 수 없어 건너뜁니다", p)
	}
}
