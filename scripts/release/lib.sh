#!/usr/bin/env bash
# 릴리스 스크립트가 같이 쓰는 함수 — source해서 쓴다(직접 실행하지 않는다).
# package.sh(만드는 자산)·tap-sync.sh(탭에 넣는 formula)가 같은 규칙을 봐야 하므로
# 패키지 대상 서비스·빌드 대상·자산 이름은 여기 한 곳에 둔다.
#
# 서비스 목록의 원본은 .github/workflows/release.yml의 env(PACKAGE_SERVICES·DARWIN_ONLY_SERVICES)다.
# 같은 이름의 환경 변수가 있으면 그것이 앞선다 — Actions는 env를 그대로 내보내고, 시험은 다른 값을 준다.

RELEASE_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
RELEASE_ROOT="$(cd "$RELEASE_DIR/../.." && pwd)"
RELEASE_WORKFLOW="$RELEASE_ROOT/.github/workflows/release.yml"

# 빌드할 수 있는 대상 전부(release.yml의 빌드 단계와 같다) — 맥 전용 서비스는 darwin 둘만 만든다.
ALL_TARGETS="darwin/arm64 darwin/amd64 linux/arm64 linux/amd64"
DARWIN_TARGETS="darwin/arm64 darwin/amd64"

# release_env <KEY> — 환경 변수 KEY가 있으면 그 값(빈 값 포함), 없으면 release.yml의 `  KEY: 값` 줄의 값.
release_env() {
  if [ -n "${!1+x}" ]; then printf '%s' "${!1}"; return 0; fi
  sed -n "s/^  $1: *//p" "$RELEASE_WORKFLOW" | head -n 1 | sed -E 's/ +$//'
}

# in_list <이름> <공백으로 가른 목록> — 목록에 이름이 있으면 0
in_list() { case " $2 " in *" $1 "*) return 0 ;; *) return 1 ;; esac; }

# svc_targets <서비스> — 한 줄에 os/arch 하나. 맥 전용(DARWIN_ONLY_SERVICES) 서비스는 darwin 둘, 나머지는 네 개.
svc_targets() {
  if in_list "$1" "$(release_env DARWIN_ONLY_SERVICES)"; then printf '%s\n' $DARWIN_TARGETS; else printf '%s\n' $ALL_TARGETS; fi
}

# rpm_arch <amd64|arm64> — rpm 파일 이름의 아키텍처
rpm_arch() { case "$1" in amd64) echo x86_64 ;; arm64) echo aarch64 ;; *) return 1 ;; esac; }

# 패키지 자산 이름 한 개 — package_assets와 package.sh가 같은 식을 쓴다. <ver>은 v를 뗀 버전.
tgz_name() { echo "$1-v$2-$3-$4.tar.gz"; }              # <svc> <ver> <os> <arch>
deb_name() { echo "$1_$2_$3.deb"; }                      # <svc> <ver> <amd64|arm64>
rpm_name() { echo "$1-$2-1.$(rpm_arch "$3").rpm"; }      # <svc> <ver> <amd64|arm64>

# exe_assets <서비스> — 실행 파일 자산 이름(<svc>-<os>-<arch>)
exe_assets() {
  local t
  while read -r t; do echo "$1-${t%/*}-${t#*/}"; done <<< "$(svc_targets "$1")"
}

# package_assets <서비스> <버전(v 없이)> — 패키지 자산 이름.
# tar.gz는 대상마다, deb·rpm은 linux 대상만, formula와 SHA256SUMS는 하나씩.
package_assets() {
  local svc="$1" ver="$2" t os arch
  while read -r t; do
    os="${t%/*}"; arch="${t#*/}"
    tgz_name "$svc" "$ver" "$os" "$arch"
    if [ "$os" = linux ]; then
      deb_name "$svc" "$ver" "$arch"
      rpm_name "$svc" "$ver" "$arch"
    fi
  done <<< "$(svc_targets "$svc")"
  echo "$svc.rb"
  echo SHA256SUMS
}

# release_repo — 이 저장소 owner/name. Actions는 GITHUB_REPOSITORY, 로컬은 origin URL에서.
release_repo() {
  printf '%s' "${GITHUB_REPOSITORY:-$(git -C "$RELEASE_ROOT" remote get-url origin 2>/dev/null | sed -E 's#^.*github\.com[:/]##; s#\.git$##')}"
}

# cli_formula <서비스> — 짝 CLI의 formula 이름(<이름>-mcp → <이름>-cli). MCP는 CLI 없이는 툴을 못 부른다.
cli_formula() { echo "${1%-mcp}-cli"; }

# svc_desc <서비스> — 패키지 설명 한 줄. 루트 README.md 서비스 표(`| [`services/<svc>`](…) | CLI | 설명 |`)의
# 설명 칸에서 첫 마디만 쓴다(" — [" 앞, 첫 문장 ". " 앞, 첫 " (" 앞). 표에 행이 없으면(새 서비스) 이름으로 대신한다.
# 따옴표·역따옴표·역슬래시는 뺀다(formula·yaml에 그대로 넣는다).
svc_desc() {
  local d
  d="$(awk -F'|' -v k="| [\`services/$1\`](./services/$1) |" 'index($0, k) == 1 {print $4; exit}' "$RELEASE_ROOT/README.md" 2>/dev/null \
    | sed -E 's/^ +//; s/ — \[.*$//; s/\. .*$//; s/ \(.*$//; s/ +$//' | tr -d '`"\\')"
  if [ -n "$d" ]; then printf '%s' "$d"; else printf '%s — go-mcp-server의 MCP 서버' "$1"; fi
}

# sha256_of <파일…> — "<해시>  <파일>" 줄(sha256sum이 없는 맥은 shasum)
sha256_of() {
  if command -v sha256sum >/dev/null 2>&1; then sha256sum "$@"; else shasum -a 256 "$@"; fi
}
