#!/usr/bin/env bash
# package.sh·lib.sh 테스트 — 가짜 실행 파일(빌드 없이)로 dist를 만들어 자산 이름·내용·formula·SHA256SUMS를 본다.
# 사용: scripts/release/package_test.sh   (nfpm이 PATH나 $(go env GOPATH)/bin에 있어야 한다 — make nfpm-install)
set -uo pipefail

root="$(cd "$(dirname "$0")/../.." && pwd)"
t="$(mktemp -d)"
trap 'rm -rf "$t"' EXIT
if command -v go >/dev/null 2>&1; then PATH="$(go env GOPATH)/bin:$PATH"; fi
command -v nfpm >/dev/null 2>&1 || { echo "nfpm이 없다 — make nfpm-install" >&2; exit 2; }

pass=0; failn=0
judge() { # <이름> <얻은 값> <기대 값>
  if [ "$2" = "$3" ]; then echo "ok   $1"; pass=$((pass + 1)); else echo "FAIL $1: $2 (기대 $3)"; failn=$((failn + 1)); fi
}
ls_sorted() { (cd "$1" && ls | LC_ALL=C sort | tr '\n' ' ' | sed 's/ $//'); }

# 시험용 서비스 목록 — release.yml의 값 대신 쓴다. 저장소는 me/repo(탭은 me/tap)로 둔다.
export PACKAGE_SERVICES="plain-mcp mac-mcp ga4-mcp" DARWIN_ONLY_SERVICES="mac-mcp" GITHUB_REPOSITORY=me/repo

# fake_dist <dir> <서비스> <os/arch…> — 실행 파일 흉내(셸 스크립트)
fake_dist() {
  local d="$1" svc="$2" x; shift 2; mkdir -p "$d"
  for x in "$@"; do printf '#!/bin/sh\necho %s %s\n' "$svc" "$x" > "$d/$svc-${x%/*}-${x#*/}"; chmod +x "$d/$svc-${x%/*}-${x#*/}"; done
}
run() { # <서비스> <버전> <dist> — 표준 출력·오류는 버린다
  RELEASE_BASE_URL="https://example.test/dl" "$root/scripts/release/package.sh" "$@" >/dev/null 2>&1
}

# 1) 맥 전용이 아닌 서비스 → 4개 대상: 실행 파일 4·tar.gz 4·deb 2·rpm 2·formula·SHA256SUMS
d="$t/plain"; fake_dist "$d" plain-mcp darwin/arm64 darwin/amd64 linux/arm64 linux/amd64
run plain-mcp v1.2.3 "$d"; judge "plain: 종료 코드 0(v 접두 허용)" "$?" 0
judge "plain: 자산 이름" "$(ls_sorted "$d")" \
  "SHA256SUMS plain-mcp-1.2.3-1.aarch64.rpm plain-mcp-1.2.3-1.x86_64.rpm plain-mcp-darwin-amd64 plain-mcp-darwin-arm64 plain-mcp-linux-amd64 plain-mcp-linux-arm64 plain-mcp-v1.2.3-darwin-amd64.tar.gz plain-mcp-v1.2.3-darwin-arm64.tar.gz plain-mcp-v1.2.3-linux-amd64.tar.gz plain-mcp-v1.2.3-linux-arm64.tar.gz plain-mcp.rb plain-mcp_1.2.3_amd64.deb plain-mcp_1.2.3_arm64.deb"
(cd "$d" && shasum -a 256 -c SHA256SUMS >/dev/null 2>&1); judge "plain: shasum -c 통과" "$?" 0
judge "plain: SHA256SUMS에 formula·자기 자신은 없다" "$(grep -cE '\.rb$|SHA256SUMS' "$d/SHA256SUMS")" 0
judge "plain: SHA256SUMS 줄 수 = 실행 파일 4 + tar.gz 4 + deb 2 + rpm 2" "$(wc -l < "$d/SHA256SUMS" | tr -d ' ')" 12
judge "plain: tar.gz는 <svc>·LICENSE 두 파일" "$(tar -tzf "$d/plain-mcp-v1.2.3-linux-amd64.tar.gz" | LC_ALL=C sort | tr '\n' ' ')" "LICENSE plain-mcp "
judge "plain: tar.gz 안 실행 파일은 dist의 것" "$(tar -xzOf "$d/plain-mcp-v1.2.3-linux-amd64.tar.gz" plain-mcp | sed -n 2p)" "echo plain-mcp linux/amd64"
if command -v bsdtar >/dev/null 2>&1; then   # deb(ar)·rpm 안을 여는 데 bsdtar를 쓴다(우분투는 libarchive-tools). 목록의 앞은 libarchive 버전에 따라 ./ 또는 /다
  judge "plain: deb 안에 usr/bin/plain-mcp" "$(bsdtar -xOf "$d/plain-mcp_1.2.3_amd64.deb" data.tar.gz | bsdtar -tf - | grep -cE '^(\./|/)?usr/bin/plain-mcp$')" 1
  judge "plain: rpm 안에 usr/bin/plain-mcp" "$(bsdtar -tf "$d/plain-mcp-1.2.3-1.x86_64.rpm" | grep -cE '^(\./|/)?usr/bin/plain-mcp$')" 1
  judge "plain: deb 버전·아키텍처" "$(bsdtar -xOf "$d/plain-mcp_1.2.3_arm64.deb" control.tar.gz | bsdtar -xOf - ./control | grep -E '^(Version|Architecture):' | tr '\n' ' ')" "Version: 1.2.3 Architecture: arm64 "
  judge "plain: deb에 의존성(Depends)은 두지 않는다 — 짝 CLI는 따로 설치한다" "$(bsdtar -xOf "$d/plain-mcp_1.2.3_amd64.deb" control.tar.gz | bsdtar -xOf - ./control | grep -c '^Depends:')" 0
else
  echo "skip plain: deb·rpm 안 내용(bsdtar 없음)"
fi
f="$d/plain-mcp.rb"
judge "plain: formula 클래스 이름" "$(grep -m1 '^class' "$f")" "class PlainMcp < Formula"
judge "plain: formula는 darwin·linux 블록과 주소를 모두 가진다" "$(grep -cE '^  on_(macos|linux) do$' "$f")/$(grep -c '^      url "https://example.test/dl/plain-mcp-v1.2.3-' "$f")" "2/4"
judge "plain: formula sha256이 SHA256SUMS와 같다" \
  "$(grep -A1 'darwin-arm64.tar.gz' "$f" | sed -n 's/.*sha256 "\(.*\)"/\1/p')" "$(awk '$2 == "plain-mcp-v1.2.3-darwin-arm64.tar.gz" {print $1}' "$d/SHA256SUMS")"
judge "plain: formula는 짝 CLI formula(<탭>/plain-cli)에 의존한다" "$(grep -c '^  depends_on "me/tap/plain-cli"$' "$f")" 1
judge "plain: formula에 depends_on :macos 없음" "$(grep -c 'depends_on :' "$f")" 0
judge "plain: formula test는 config schema(--help가 없다)" "$(grep -c 'system "#{bin}/plain-mcp", "config", "schema"' "$f")" 1
judge "plain: formula 문법(ruby -c)" "$(ruby -c "$f" 2>&1)" "Syntax OK"

# 2) 맥 전용 → 실행 파일·tar.gz 2개씩, deb·rpm 없음, formula에 on_linux 없음·depends_on :macos
d="$t/mac"; fake_dist "$d" mac-mcp darwin/arm64 darwin/amd64
run mac-mcp 0.0.0-test "$d"; judge "mac: 종료 코드 0" "$?" 0
judge "mac: 자산 이름" "$(ls_sorted "$d")" "SHA256SUMS mac-mcp-darwin-amd64 mac-mcp-darwin-arm64 mac-mcp-v0.0.0-test-darwin-amd64.tar.gz mac-mcp-v0.0.0-test-darwin-arm64.tar.gz mac-mcp.rb"
f="$d/mac-mcp.rb"
judge "mac: formula에 on_linux 없음" "$(grep -c 'on_linux' "$f")" 0
judge "mac: formula에 depends_on :macos" "$(grep -c '^  depends_on :macos$' "$f")" 1
judge "mac: formula에 짝 CLI 의존" "$(grep -c '^  depends_on "me/tap/mac-cli"$' "$f")" 1
judge "mac: formula 문법(ruby -c)" "$(ruby -c "$f" 2>&1)" "Syntax OK"
(cd "$d" && shasum -a 256 -c SHA256SUMS >/dev/null 2>&1); judge "mac: shasum -c 통과" "$?" 0
judge "mac: SHA256SUMS 줄 수 = 실행 파일 2 + tar.gz 2" "$(wc -l < "$d/SHA256SUMS" | tr -d ' ')" 4

# 3) 한 dist에 서비스 둘 — SHA256SUMS는 파일 하나에 모이고, 한 서비스를 다시 돌려도 다른 서비스 줄은 남는다
d="$t/both"; fake_dist "$d" plain-mcp darwin/arm64 darwin/amd64 linux/arm64 linux/amd64; fake_dist "$d" mac-mcp darwin/arm64 darwin/amd64
fake_dist "$d" other-mcp darwin/arm64   # 패키지를 만들지 않는 서비스의 실행 파일은 SHA256SUMS에 들어가지 않는다
run plain-mcp 2.0.0 "$d"; run mac-mcp 2.0.0 "$d"
judge "both: SHA256SUMS 줄 수 = plain 12 + mac 4" "$(wc -l < "$d/SHA256SUMS" | tr -d ' ')" 16
(cd "$d" && shasum -a 256 -c SHA256SUMS >/dev/null 2>&1); judge "both: shasum -c 통과" "$?" 0
judge "both: 패키지를 안 만드는 서비스(other-mcp)는 줄이 없다" "$(grep -c 'other-mcp' "$d/SHA256SUMS")" 0
judge "both: 줄은 파일 이름 순" "$(awk '{print $2}' "$d/SHA256SUMS" | LC_ALL=C sort -c 2>&1 && echo sorted)" sorted
before="$(cat "$d/SHA256SUMS")"
run mac-mcp 2.0.0 "$d"; judge "both: mac을 다시 돌려도 SHA256SUMS가 같다" "$(cat "$d/SHA256SUMS")" "$before"
printf '#!/bin/sh\necho changed\n' > "$d/mac-mcp-darwin-arm64"
run mac-mcp 2.0.0 "$d"
judge "both: 바뀐 실행 파일은 mac 줄만 바뀐다" "$(diff <(echo "$before") "$d/SHA256SUMS" | grep -c '^>')/$(grep -c 'plain-mcp' "$d/SHA256SUMS")" "2/12"
(cd "$d" && shasum -a 256 -c SHA256SUMS >/dev/null 2>&1); judge "both: 바뀐 뒤에도 shasum -c 통과" "$?" 0

# 4) 숫자가 든 이름의 클래스 이름
d="$t/ga4"; fake_dist "$d" ga4-mcp darwin/arm64 darwin/amd64 linux/arm64 linux/amd64
run ga4-mcp 0.1.0 "$d"; judge "ga4: formula 클래스 이름" "$(grep -m1 '^class' "$d/ga4-mcp.rb")" "class Ga4Mcp < Formula"

# 5) 실패 — 실행 파일이 빠졌을 때·패키지 대상이 아닌 서비스·잘못된 버전
d="$t/missing"; fake_dist "$d" plain-mcp darwin/arm64
run plain-mcp 1.0.0 "$d"; judge "실행 파일이 빠지면 실패" "$([ $? -ne 0 ] && echo fail)" fail
fake_dist "$t/not" nope-mcp darwin/arm64 darwin/amd64 linux/arm64 linux/amd64
run nope-mcp 1.0.0 "$t/not"; judge "PACKAGE_SERVICES에 없는 서비스면 실패" "$([ $? -ne 0 ] && echo fail)" fail
run plain-mcp 1.0 "$t/plain"; judge "X.Y.Z가 아닌 버전이면 실패" "$([ $? -ne 0 ] && echo fail)" fail
run plain-mcp 1.0.0 "$t/없는곳"; judge "dist가 없으면 실패" "$([ $? -ne 0 ] && echo fail)" fail

# 6) 같은 dist에 다시 돌려도 같은 결과 — 덜 끝난 릴리스를 다시 올려도 formula 체크섬과 tar.gz가 어긋나지 않는다
d="$t/plain"; sums() { (cd "$d" && shasum -a 256 plain-mcp.rb *.tar.gz *.deb *.rpm | cut -d' ' -f1 | tr '\n' ' '); }
before="$(sums)"; sleep 2
run plain-mcp 1.2.3 "$d"; judge "다시 돌려도 formula·tar.gz·deb·rpm이 같다" "$(sums)" "$before"

# 7) release.yml의 실제 목록 — 패키지 대상은 모두 빌드 대상이고, README 서비스 표에 설명 행이 있다
(
  unset PACKAGE_SERVICES DARWIN_ONLY_SERVICES
  # shellcheck source=lib.sh
  . "$root/scripts/release/lib.sh"
  built="$(release_env SERVICES) $(release_env DARWIN_ONLY_SERVICES)"
  bad=""; nodesc=""; n=0
  for s in $(release_env PACKAGE_SERVICES); do
    n=$((n + 1))
    in_list "$s" "$built" || bad="$bad $s"
    case "$(svc_desc "$s")" in *"go-mcp-server의 MCP 서버") nodesc="$nodesc $s" ;; esac
    case "$(svc_desc "$s")" in *'`'*|*'"'*|*'\'*) nodesc="$nodesc $s(따옴표)" ;; esac
  done
  judge "release.yml: PACKAGE_SERVICES는 7개" "$n" 7
  judge "release.yml: 패키지 대상은 모두 SERVICES·DARWIN_ONLY_SERVICES에 있다" "${bad:-없음}" 없음
  judge "release.yml: 패키지 대상마다 README 표에 설명이 있고 따옴표가 없다" "${nodesc:-없음}" 없음
  judge "release.yml: apple-mcp는 맥 전용" "$(svc_targets apple-mcp | tr '\n' ' ')" "darwin/arm64 darwin/amd64 "
  judge "release.yml: weather-mcp는 네 대상" "$(svc_targets weather-mcp | wc -l | tr -d ' ')" 4
  judge "설명: weather-mcp" "$(svc_desc weather-mcp)" "Open-Meteo 날씨 예보·대기질·과거 관측·지명 찾기와 범용 api를 MCP 툴 5개로 노출"
  judge "설명: 표에 없는 서비스는 이름으로 대신한다" "$(svc_desc nope-mcp)" "nope-mcp — go-mcp-server의 MCP 서버"
  judge "짝 CLI formula 이름" "$(cli_formula m365-mcp)" "m365-cli"
) 2>&1 | tee "$t/part7.log"
pass=$((pass + $(grep -c '^ok ' "$t/part7.log"))); failn=$((failn + $(grep -c '^FAIL ' "$t/part7.log")))

echo "통과 $pass, 실패 $failn"
[ "$failn" -eq 0 ]
