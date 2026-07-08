// @author Seok Kyun. Choi.
// @since 2026-07-08
package climcp

import (
	"fmt"
	"os"
	"os/exec"
)

// ResolveBinary returns the path to a CLI binary, preferring the value of
// envVar when set, and falling back to a PATH lookup for name.
func ResolveBinary(name, envVar string) (string, error) {
	if override := os.Getenv(envVar); override != "" {
		return override, nil
	}

	path, err := exec.LookPath(name)
	if err != nil {
		return "", fmt.Errorf("%s가 설치되어 있지 않습니다: PATH에서 찾을 수 없고 %s 환경변수도 설정되지 않았습니다", name, envVar)
	}

	return path, nil
}
