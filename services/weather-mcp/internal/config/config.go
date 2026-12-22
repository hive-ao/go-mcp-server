// @author Seok Kyun. Choi.
// @since 2026-12-10
// Package config implements the Hive `config` command contract for weather-mcp
// on top of weather-cli's own config file (.weather-cli/config.yaml in the home
// directory). No field is required: weather-cli works without any setting.
package config

import (
	"context"
	"strings"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// seoul is the place `config verify` uses when no default location is set.
var seoul = []string{"--lat=37.5665", "--lon=126.978"}

// Config is the `config` adapter. It is a climcp.YAMLConfig whose Verify picks
// its location at call time.
type Config struct {
	*climcp.YAMLConfig
}

// New returns the `config` adapter. bin is the weather-cli executable used by
// `config verify`; path is the config file (empty means the CLI's default).
//
// weather-cli has no profiles and keeps its keys at the root of the file, so
// the configuration is one profile "default" (climcp.LayoutRoot). The default
// location lives in the file's `location:` mapping. `apikey` is the optional
// commercial key: empty means the free, key-less address.
func New(bin, path string) *Config {
	return &Config{&climcp.YAMLConfig{
		HomeRel:      ".weather-cli/config.yaml",
		Layout:       climcp.LayoutRoot,
		Bin:          bin,
		DetailKeys:   []string{},
		Path:         path,
		ExplicitPath: path != "",
		Auth:         []climcp.ConfigAuth{climcp.KeyAuth("apikey")},
		Fields: []climcp.YAMLField{
			{ConfigField: climcp.ConfigField{Key: "apikey", Label: "상업용 키(선택)", Kind: "secret", Help: "Open-Meteo 상업용 키. 비우면 키 없는 무료 주소(비상업 조건)를 쓴다 — 설치만 하면 바로 쓸 수 있다"}},
			{ConfigField: climcp.ConfigField{Key: "location_name", Label: "기본 위치 이름", Kind: "text", Help: "표시용 이름(예: 집). 위치를 안 주고 부를 때 쓰는 기본 위치의 일부"}, YAMLKey: "name", Section: "location"},
			{ConfigField: climcp.ConfigField{Key: "latitude", Label: "기본 위치 위도", Kind: "text", Help: "예: 37.5665. 경도와 함께 넣는다. 비우면 위치를 매번 주어야 한다"}, YAMLKey: "latitude", Section: "location", Float: true},
			{ConfigField: climcp.ConfigField{Key: "longitude", Label: "기본 위치 경도", Kind: "text", Help: "예: 126.9780. 위도와 함께 넣는다"}, YAMLKey: "longitude", Section: "location", Float: true},
			{ConfigField: climcp.ConfigField{Key: "temperature_unit", Label: "기온 단위", Kind: "choice", Choices: []string{"celsius", "fahrenheit"}, Help: "비우면 celsius"}},
			{ConfigField: climcp.ConfigField{Key: "wind_speed_unit", Label: "풍속 단위", Kind: "choice", Choices: []string{"kmh", "ms", "mph", "kn"}, Help: "비우면 kmh"}},
			{ConfigField: climcp.ConfigField{Key: "precipitation_unit", Label: "강수 단위", Kind: "choice", Choices: []string{"mm", "inch"}, Help: "비우면 mm"}},
			{ConfigField: climcp.ConfigField{Key: "language", Label: "지명 언어", Kind: "text", Help: "ko·en …. 비우면 ko"}},
			{ConfigField: climcp.ConfigField{Key: "timeout", Label: "요청 제한(초)", Kind: "text", Help: "비우면 30초"}, Int: true},
		},
	}}
}

// Verify runs one forecast for the default location (Seoul when none is set),
// without a key. The result carries ok and message only — no detail.
func (c *Config) Verify(ctx context.Context, profile string) (climcp.ConfigVerifyResult, error) {
	args := []string{"forecast", "--days", "1"}
	if st, err := c.Read(false); err != nil || !hasLocation(st) {
		args = append(args, seoul...)
	}
	c.VerifyArgs = args
	return c.YAMLConfig.Verify(ctx, profile)
}

func hasLocation(st climcp.ConfigState) bool {
	for _, p := range st.Profiles {
		if strings.TrimSpace(p.Values["latitude"]) != "" && strings.TrimSpace(p.Values["longitude"]) != "" {
			return true
		}
	}
	return false
}
