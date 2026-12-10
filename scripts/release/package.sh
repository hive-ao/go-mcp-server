#!/usr/bin/env bash
# MCP 서비스 하나의 릴리스 패키지를 만든다 — tar.gz(대상마다)·deb·rpm(linux 대상만)·Homebrew formula·SHA256SUMS.
# release.yml이 빌드·check-strings.sh 다음에 PACKAGE_SERVICES의 서비스마다 부른다.
# dist에 이미 있는 실행 파일(<서비스>-<os>-<arch>)에 패키지를 더한다. 실행 파일은 그대로 둔다(하이브 카탈로그가 그 이름으로 받는다).
#
# 사용: scripts/release/package.sh <서비스> <버전> <dist>
#   버전은 v를 떼도 붙여도 된다(0.16.0·v0.16.0·0.0.0-test). 서비스는 PACKAGE_SERVICES에 있어야 한다.
#   대상은 DARWIN_ONLY_SERVICES면 darwin 둘, 아니면 네 개(darwin·linux × arm64·amd64)다.
# 환경변수:
#   PACKAGE_SERVICES      패키지를 만들 서비스(공백으로 가른다). 기본 release.yml의 값
#   DARWIN_ONLY_SERVICES  맥 전용 서비스. 기본 release.yml의 값
#   RELEASE_BASE_URL      formula에 넣는 내려받기 주소 바탕(기본 https://github.com/<저장소>/releases/download/v<버전>).
#                         로컬 시험은 file://<dist 절대 경로>를 준다
#   BREW_TAP              짝 CLI formula의 탭(기본 <저장소 소유자>/tap)
#   SOURCE_DATE_EPOCH     패키지에 박는 시각(초). 없으면 HEAD 커밋 시각 — 같은 실행 파일이면 같은 바이트가 나온다
#
# 만드는 것(<ver>은 v를 뗀 버전, 이름 규칙은 lib.sh):
#   <svc>-v<ver>-<os>-<arch>.tar.gz       <svc>와 LICENSE 두 파일
#   <svc>_<ver>_<amd64|arm64>.deb         linux 대상만(nfpm). /usr/bin/<svc>, 의존성 없음
#   <svc>-<ver>-1.<x86_64|aarch64>.rpm    같음
#   <svc>.rb                              Homebrew formula(packaging/homebrew/formula.rb.tmpl). 짝 CLI formula를 depends_on한다.
#                                         linux 대상이 없으면 on_linux 대신 depends_on :macos
#   SHA256SUMS                            tar.gz·deb·rpm·실행 파일 줄. 한 Release에 서비스가 여럿이라 파일 하나에 모은다 —
#                                         이 서비스의 줄만 바꾸고 이미 있는 다른 서비스의 줄은 둔다
# 끝에 dist에 lib.sh가 말하는 자산이 다 있는지 본다 — 하나라도 없으면 실패한다.
set -euo pipefail

# nfpm 버전 — Makefile의 nfpm-install이 이 줄을 읽어 설치한다(release.yml도 그 대상을 쓴다). 올리면 이 줄만 고친다.
# v2.46.3은 go.mod가 Go 1.25면 되어 Actions의 1.26.x로 그대로 빌드된다. v2.47 이후는 더 높은 Go를 요구해
# go install이 toolchain을 따로 내려받는다(2026-12-10 확인: v2.47·v2.48 → 1.26.4, v2.49 → 1.27.4).
NFPM_VERSION="v2.46.3"

if [ "$#" -ne 3 ]; then
  echo "사용: $0 <서비스> <버전> <dist>" >&2
  exit 2
fi
svc="$1"; ver="${2#v}"; dist="$3"
root="$(cd "$(dirname "$0")/../.." && pwd)"
# shellcheck source=lib.sh
. "$root/scripts/release/lib.sh"

[[ "$ver" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]] || { echo "버전은 X.Y.Z(-접미) 모양이어야 한다: $2" >&2; exit 2; }
[ -d "$dist" ] || { echo "dist가 없다: $dist" >&2; exit 2; }
dist="$(cd "$dist" && pwd)"

in_list "$svc" "$(release_env PACKAGE_SERVICES)" || { echo "$svc는 PACKAGE_SERVICES에 없다 — release.yml의 목록에 더한다" >&2; exit 2; }
target_list="$(svc_targets "$svc")"

# 일을 시작하기 전에 빠진 것부터 본다 — 실행 파일·nfpm·LICENSE.
for a in $(exe_assets "$svc"); do
  [ -f "$dist/$a" ] || { echo "::error::$dist에 $a가 없다 — 빌드를 먼저 한다" >&2; exit 1; }
done
if command -v go >/dev/null 2>&1; then PATH="$(go env GOPATH)/bin:$PATH"; fi
if grep -q '^linux/' <<< "$target_list" && ! command -v nfpm >/dev/null 2>&1; then
  echo "::error::nfpm이 없다 — make nfpm-install ($NFPM_VERSION)" >&2
  exit 1
fi
[ -f "$root/LICENSE" ] || { echo "::error::$root/LICENSE가 없다" >&2; exit 1; }

repo="$(release_repo)"
base="${RELEASE_BASE_URL:-https://github.com/$repo/releases/download/v$ver}"
base="${base%/}"
brew_tap="${BREW_TAP:-${repo%%/*}/tap}"
desc="$(svc_desc "$svc")"

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

# fill <템플릿> — 템플릿의 @키@를 T_<키> 환경 변수로 바꿔 표준 출력으로 낸다(perl — 값에 &·줄바꿈이 있어도 그대로).
fill() {
  perl -pe 's/@([A-Z_]+)@/exists $ENV{"T_$1"} ? $ENV{"T_$1"} : "\@$1\@"/ge' "$1"
}

if tar --version 2>/dev/null | grep -q 'GNU tar'; then
  tar_owner=(--owner=0 --group=0 --numeric-owner)
else
  tar_owner=(--uid 0 --gid 0 --numeric-owner)   # bsdtar(맥)
fi
export COPYFILE_DISABLE=1                        # 맥 tar가 ._ 파일을 끼우지 않게

# 같은 실행 파일이면 같은 패키지가 나오게 시각을 고정한다 — 덜 끝난 릴리스를 다시 올릴 때 formula 체크섬과
# tar.gz가 어긋나지 않는다. 기준은 SOURCE_DATE_EPOCH, 없으면 HEAD 커밋 시각(nfpm도 이 값을 따른다).
epoch="${SOURCE_DATE_EPOCH:-$(git -C "$root" log -1 --format=%ct 2>/dev/null || true)}"
export SOURCE_DATE_EPOCH="${epoch:-946684800}"

# 1) tar.gz(대상마다)와 deb·rpm(linux 대상만)
while read -r t; do
  os="${t%/*}"; arch="${t#*/}"
  stage="$work/stage-$os-$arch"
  mkdir -p "$stage"
  install -m 0755 "$dist/$svc-$os-$arch" "$stage/$svc"
  install -m 0644 "$root/LICENSE" "$stage/LICENSE"
  perl -e 'utime $ARGV[0], $ARGV[0], @ARGV[1 .. $#ARGV]' "$SOURCE_DATE_EPOCH" "$stage/$svc" "$stage/LICENSE"
  tar "${tar_owner[@]}" -cf - -C "$stage" "$svc" LICENSE | gzip -n > "$dist/$(tgz_name "$svc" "$ver" "$os" "$arch")"
  echo "tar.gz: $(tgz_name "$svc" "$ver" "$os" "$arch")"

  [ "$os" = linux ] || continue
  cfg="$work/nfpm-$arch.yaml"
  T_BIN="$svc" T_ARCH="$arch" T_VERSION="$ver" T_MAINTAINER="${repo%%/*}" \
    T_DESC="$(jq -Rn --arg d "$desc" '$d')" T_HOMEPAGE="https://github.com/$repo" \
    T_BIN_FILE="$stage/$svc" T_LICENSE_FILE="$stage/LICENSE" \
    fill "$root/packaging/nfpm/nfpm.yaml.tmpl" > "$cfg"
  nfpm package --config "$cfg" --packager deb --target "$dist/$(deb_name "$svc" "$ver" "$arch")" >/dev/null
  nfpm package --config "$cfg" --packager rpm --target "$dist/$(rpm_name "$svc" "$ver" "$arch")" >/dev/null
  echo "deb·rpm: $(deb_name "$svc" "$ver" "$arch") $(rpm_name "$svc" "$ver" "$arch")"
done <<< "$target_list"

# 2) SHA256SUMS — tar.gz·deb·rpm·실행 파일. 이 서비스의 줄만 바꾸고 다른 서비스의 줄은 둔다(dist의 다른 파일은 넣지 않는다).
mine="$( { exe_assets "$svc"; package_assets "$svc" "$ver" | grep -vxF -e "$svc.rb" -e SHA256SUMS; } | LC_ALL=C sort)"
printf '%s\n' "$mine" > "$work/mine"
if [ -f "$dist/SHA256SUMS" ]; then
  awk 'NR == FNR { skip[$0] = 1; next } !($2 in skip)' "$work/mine" "$dist/SHA256SUMS" > "$work/others"
else
  : > "$work/others"
fi
# shellcheck disable=SC2046,SC2086 # 파일 이름에 공백이 없다
(cd "$dist" && sha256_of $mine) > "$work/new"
LC_ALL=C sort -k2,2 "$work/others" "$work/new" > "$dist/SHA256SUMS"

# 3) Homebrew formula — 대상별 tar.gz 주소·체크섬. SHA256SUMS에서 체크섬을 읽는다.
sum_of() { awk -v f="$1" '$2 == f {print $1}' "$dist/SHA256SUMS"; }
# os_block <darwin|linux> <on_macos|on_linux> — 그 os의 대상이 없으면 아무것도 내지 않는다. 대상은 늘 arm64·amd64 둘이다.
os_block() {
  local os="$1" fn="$2" a file
  grep -q "^$os/" <<< "$target_list" || return 0
  echo "  $fn do"
  for a in arm64 amd64; do
    file="$(tgz_name "$svc" "$ver" "$os" "$a")"
    echo "    $([ "$a" = arm64 ] && echo on_arm || echo on_intel) do"
    echo "      url \"$base/$file\""
    echo "      sha256 \"$(sum_of "$file")\""
    echo "    end"
  done
  echo "  end"
}
blocks=""
for pair in darwin:on_macos linux:on_linux; do
  b="$(os_block "${pair%%:*}" "${pair##*:}")"
  [ -z "$b" ] || blocks+=$'\n\n'"$b"
done
# linux 대상이 없으면(맥 전용) 설치를 맥으로 막는다. darwin·linux 둘 다 있으면 막지 않는다.
depends=""
grep -q '^linux/' <<< "$target_list" || depends=$'\n'"  depends_on :macos"
class="$(perl -e 'my $s = shift; $s =~ s/(^|[-_.])([a-zA-Z0-9])/uc($2)/ge; print $s' "$svc")"
T_BIN="$svc" T_CLASS="$class" T_DESC="$desc" T_HOMEPAGE="https://github.com/$repo" T_VERSION="$ver" \
  T_CLI_FORMULA="$brew_tap/$(cli_formula "$svc")" T_BLOCKS="$blocks" T_DEPENDS="$depends" \
  fill "$root/packaging/homebrew/formula.rb.tmpl" > "$dist/$svc.rb"
if grep -qE '@[A-Z_]+@' "$dist/$svc.rb"; then echo "::error::formula에 채우지 못한 자리가 남았다: $dist/$svc.rb" >&2; exit 1; fi

# 4) 기대하는 자산이 다 만들어졌는지 — 이름 규칙이 어긋나면 여기서 멈춘다.
missing=0
for a in $(exe_assets "$svc") $(package_assets "$svc" "$ver"); do
  [ -f "$dist/$a" ] || { echo "::error::$a가 만들어지지 않았다" >&2; missing=1; }
done
[ "$missing" -eq 0 ] || exit 1
echo "$svc: 패키지 통과 ($dist)"
