// @author Seok Kyun. Choi.
// @since 2026-11-22
package climcp

import (
	"bytes"
	"context"
	"fmt"
	"os"
)

// RuntimeConfigEnv is the environment variable that carries a whole
// configuration (the JSON of `config apply`) into a wrapper process.
const RuntimeConfigEnv = "HIVE_CLI_CONFIG"

const envConfigCode = "env_config"

// ConfigRenderer is implemented by adapters that can turn a ConfigState into
// the original CLI's configuration text without touching any file.
type ConfigRenderer interface {
	Render(st ConfigState) ([]byte, error)
}

// RuntimeConfig is the result of ApplyRuntimeConfig. Wrap gives the adapter
// to hand to RunConfig.
type RuntimeConfig struct {
	dataEnv string
	active  bool
}

// ApplyRuntimeConfig reads HIVE_CLI_CONFIG once at process start. When it is
// set, the JSON is parsed and validated like `config apply` input, rendered by
// r, exported to the original CLI as dataEnv (for example
// GITLAB_CLI_CONFIG_DATA) and removed from the environment. Nothing is written
// to disk. The error never contains configuration values.
func ApplyRuntimeConfig(r ConfigRenderer, dataEnv string) (*RuntimeConfig, error) {
	rc := &RuntimeConfig{dataEnv: dataEnv}
	raw := os.Getenv(RuntimeConfigEnv)
	if raw == "" {
		return rc, nil
	}
	_ = os.Unsetenv(RuntimeConfigEnv)
	st, err := readConfigState(bytes.NewReader([]byte(raw)))
	if err != nil {
		return nil, fmt.Errorf("%s를 해석할 수 없습니다: %s", RuntimeConfigEnv, errCode(err))
	}
	out, err := r.Render(st)
	if err != nil {
		return nil, fmt.Errorf("%s가 설정 검증에 실패했습니다: %s", RuntimeConfigEnv, errCode(err))
	}
	if err := os.Setenv(dataEnv, string(out)); err != nil {
		return nil, fmt.Errorf("%s를 설정할 수 없습니다", dataEnv)
	}
	rc.active = true
	return rc, nil
}

// errCode names an error without echoing input: a ConfigError keeps its
// message (written without values), anything else is reduced to a JSON-safe
// generic word.
func errCode(err error) string {
	if ce, ok := err.(*ConfigError); ok {
		if ce.Code == "usage" {
			return "JSON 형식이 맞지 않습니다"
		}
		return ce.Message
	}
	return "오류"
}

// Active reports whether the configuration came from HIVE_CLI_CONFIG.
func (rc *RuntimeConfig) Active() bool { return rc.active }

// Wrap returns a with env_config reported in its schema. While the
// configuration comes from the environment, get, export, apply and verify are
// refused with code env_config (exit code 2).
func (rc *RuntimeConfig) Wrap(a ConfigAdapter) ConfigAdapter {
	return &envConfigAdapter{ConfigAdapter: a, active: rc.active}
}

type envConfigAdapter struct {
	ConfigAdapter
	active bool
}

func (e *envConfigAdapter) refuse() error {
	return &ConfigError{Code: envConfigCode, Message: RuntimeConfigEnv + "로 설정을 받은 프로세스는 schema 외의 config 명령을 쓰지 않습니다"}
}

func (e *envConfigAdapter) Schema() ConfigSchema {
	s := e.ConfigAdapter.Schema()
	s.EnvConfig = true
	return s
}

func (e *envConfigAdapter) Read(includeSecrets bool) (ConfigState, error) {
	if e.active {
		return ConfigState{}, e.refuse()
	}
	return e.ConfigAdapter.Read(includeSecrets)
}

func (e *envConfigAdapter) Apply(st ConfigState) (ConfigApplyResult, error) {
	if e.active {
		return ConfigApplyResult{}, e.refuse()
	}
	return e.ConfigAdapter.Apply(st)
}

func (e *envConfigAdapter) Verify(ctx context.Context, profile string) (ConfigVerifyResult, error) {
	if e.active {
		return ConfigVerifyResult{}, e.refuse()
	}
	return e.ConfigAdapter.Verify(ctx, profile)
}
