// @author Seok Kyun. Choi.
// @since 2026-12-10
package config

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp/configtest"
)

func run(t *testing.T, a climcp.ConfigAdapter, stdin string, args ...string) (int, string) {
	t.Helper()
	var out bytes.Buffer
	code := climcp.RunConfig(context.Background(), a, args, strings.NewReader(stdin), &out)
	return code, out.String()
}

func TestSchemaApikeyIsAnOptionalSecret(t *testing.T) {
	code, out := run(t, New("", ""), "", "schema")
	var s climcp.ConfigSchema
	if code != 0 || json.Unmarshal([]byte(out), &s) != nil {
		t.Fatalf("code=%d %s", code, out)
	}
	if s.Profiles {
		t.Error("weather-cli에는 프로필이 없다")
	}
	secrets := 0
	for _, f := range s.Fields {
		if f.Required {
			t.Errorf("필수 칸이 있으면 안 된다(설치만 하면 바로 쓴다): %s", f.Key)
		}
		if f.Kind == "secret" {
			secrets++
			if f.Key != "apikey" {
				t.Errorf("secret 칸 = %s, want apikey", f.Key)
			}
		}
	}
	if secrets != 1 {
		t.Errorf("secret 칸은 apikey 하나여야 한다: %+v", s.Fields)
	}
}

func TestApplyWritesLocationSectionWithNumbers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	a := New("", path)
	in := `{"profiles":[{"name":"default","default":true,"values":{"location_name":"집","latitude":"37.5665","longitude":"126.978","temperature_unit":"celsius","timeout":"20"},"secrets":{}}]}`
	if code, out := run(t, a, in, "apply"); code != 0 {
		t.Fatalf("apply: code=%d %s", code, out)
	}
	raw, _ := os.ReadFile(path)
	text := string(raw)
	for _, want := range []string{"location:", "name: 집", "latitude: 37.5665", "longitude: 126.978", "temperature_unit: celsius", "timeout: 20"} {
		if !strings.Contains(text, want) {
			t.Errorf("%q가 없다:\n%s", want, text)
		}
	}
	if strings.Contains(text, `"37.5665"`) || strings.Contains(text, "default:") || strings.Contains(text, "apikey") {
		t.Errorf("좌표는 숫자로, 키는 최상위에, 빈 키는 쓰지 않는다:\n%s", text)
	}

	code, out := run(t, a, "", "get")
	var st climcp.ConfigState
	if code != 0 || json.Unmarshal([]byte(out), &st) != nil || len(st.Profiles) != 1 {
		t.Fatalf("get: %d %s", code, out)
	}
	v := st.Profiles[0].Values
	if v["latitude"] != "37.5665" || v["location_name"] != "집" || len(st.Profiles[0].SecretsSet) != 0 {
		t.Errorf("values=%v secrets=%v", v, st.Profiles[0].SecretsSet)
	}
}

func TestApikeyIsNeverShown(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	a := New("", path)
	in := `{"profiles":[{"name":"default","default":true,"values":{},"secrets":{"apikey":"SECRET-KEY-1"}}]}`
	if code, out := run(t, a, in, "apply"); code != 0 {
		t.Fatalf("apply: %d %s", code, out)
	}
	_, out := run(t, a, "", "get")
	if strings.Contains(out, "SECRET-KEY-1") || !strings.Contains(out, `"apikey"`) {
		t.Errorf("get: %s", out)
	}
	raw, _ := os.ReadFile(path)
	if !strings.Contains(string(raw), "apikey: SECRET-KEY-1") {
		t.Errorf("파일: %s", raw)
	}
}

func TestInvalidValuesAreRefused(t *testing.T) {
	for name, vals := range map[string]string{
		"좌표가 숫자 아님":     `{"latitude":"north"}`,
		"단위 목록 밖":       `{"temperature_unit":"kelvin"}`,
		"timeout 정수 아님": `{"timeout":"soon"}`,
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.yaml")
			in := `{"profiles":[{"name":"default","default":true,"values":` + vals + `,"secrets":{}}]}`
			if code, out := run(t, New("", path), in, "apply"); code == 0 {
				t.Fatalf("받아들여졌다: %s", out)
			}
		})
	}
}

// verifyCLI records its arguments and answers with a forecast-shaped object
// that has plenty of keys, so a leaking detail would show.
func verifyCLI(t *testing.T) (bin, argv string) {
	t.Helper()
	dir := t.TempDir()
	bin, argv = filepath.Join(dir, "weather-cli"), filepath.Join(dir, "argv")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > " + argv + "\n" +
		`echo '{"status":"success","data":{"latitude":37.5,"longitude":126.9,"current":{"temperature_2m":3}}}'` + "\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin, argv
}

func verify(t *testing.T, a climcp.ConfigAdapter) climcp.ConfigVerifyResult {
	t.Helper()
	code, out := run(t, a, "", "verify")
	var res climcp.ConfigVerifyResult
	if code != 0 || json.Unmarshal([]byte(out), &res) != nil {
		t.Fatalf("code=%d %s", code, out)
	}
	if strings.Contains(out, `"detail"`) {
		t.Errorf("detail이 출력에 있다: %s", out)
	}
	return res
}

func TestVerifyUsesSeoulWithoutDefaultLocationAndNoKey(t *testing.T) {
	bin, argvFile := verifyCLI(t)
	path := filepath.Join(t.TempDir(), "config.yaml")
	if res := verify(t, New(bin, path)); !res.OK {
		t.Fatalf("키 없이 통과해야 한다: %+v", res)
	}
	b, _ := os.ReadFile(argvFile)
	got := strings.Fields(string(b))
	for _, want := range []string{"forecast", "--lat=37.5665", "--lon=126.978", "--config", path} {
		if !strings.Contains(strings.Join(got, " "), want) {
			t.Errorf("argv에 %q가 없다: %v", want, got)
		}
	}
}

func TestVerifyKeepsTheConfiguredLocation(t *testing.T) {
	bin, argvFile := verifyCLI(t)
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("location:\n  latitude: 35.1\n  longitude: 129.0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if res := verify(t, New(bin, path)); !res.OK {
		t.Fatalf("%+v", res)
	}
	b, _ := os.ReadFile(argvFile)
	if strings.Contains(string(b), "--lat") {
		t.Errorf("기본 위치가 있는데 서울 좌표를 넘겼다: %s", b)
	}
}

func TestRuntimeConfigRendersAtRoot(t *testing.T) {
	st := climcp.ConfigState{Profiles: []climcp.ConfigProfile{{
		Name: "default", Default: true,
		Values:  map[string]string{"latitude": "37.5", "longitude": "127.0", "language": "en"},
		Secrets: map[string]string{"apikey": "SECRET-KEY-ENV"},
	}}}
	out, err := New("", "").Render(st)
	if err != nil {
		t.Fatal(err)
	}
	text := string(out)
	if !strings.Contains(text, "apikey: SECRET-KEY-ENV") || !strings.Contains(text, "latitude: 37.5") || !strings.Contains(text, "language: en") || strings.Contains(text, "default:") {
		t.Errorf("WEATHER_CLI_CONFIG_DATA 내용이 weather-cli 모양이 아니다:\n%s", text)
	}
}

func TestSchemaAuth(t *testing.T) {
	configtest.Auth(t, New("", ""), climcp.KeyAuth("apikey"))
}
