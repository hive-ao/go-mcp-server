#!/usr/bin/env bash
# 최신 Release에 올라간 서비스별 Homebrew formula(<서비스>.rb)를 탭 저장소 클론에 넣고 서비스마다 커밋한다.
# push는 하지 않는다 — 부른 쪽이 정한다(탭 push는 Actions가 아니라 사람·배포 할일이 한다).
#
# 사용: scripts/release/tap-sync.sh [--tap <탭 클론 경로>] <서비스…>
# 환경변수:
#   TAP_DIR                탭 클론 경로(기본 <이 저장소>/../homebrew-tap). --tap이 앞선다
#   RELEASE_DOWNLOAD_BASE  formula를 내려받는 주소 바탕(기본 https://github.com/<저장소>/releases/download).
#                          <바탕>/<태그>/<서비스>.rb를 받는다. 로컬 시험은 file://를 준다
#   PACKAGE_SERVICES       패키지를 만드는 서비스(기본 release.yml의 값) — 서비스는 여기 있어야 한다
#
# 최신 Release = 이 저장소의 정식(접미 없는) 태그 vX.Y.Z 중 semver 최대. 목록은 gh api(GH_TOKEN)로 읽는다.
# 탭에는 Formula/<서비스>.rb로 쓰고 커밋 메시지는 "<서비스> <버전>"이다. 내용이 같으면 커밋하지 않는다.
# 최신 Release에 formula가 없으면(패키징이 생기기 전의 옛 릴리스·패키지를 안 만드는 서비스) 그 서비스는 건너뛰고
# 끝에 실패로 알린다.
set -euo pipefail

root="$(cd "$(dirname "$0")/../.." && pwd)"
# shellcheck source=lib.sh
. "$root/scripts/release/lib.sh"

tap="${TAP_DIR:-$root/../homebrew-tap}"
svcs=()
while [ "$#" -gt 0 ]; do
  case "$1" in
    --tap) [ "$#" -ge 2 ] || { echo "--tap에 경로가 필요하다" >&2; exit 2; }; tap="$2"; shift 2 ;;
    -h|--help) sed -n '2,/^set -/p' "$0" | sed '$d; s/^# \{0,1\}//'; exit 0 ;;
    -*) echo "알 수 없는 옵션: $1" >&2; exit 2 ;;
    *) svcs+=("$1"); shift ;;
  esac
done
[ "${#svcs[@]}" -gt 0 ] || { echo "사용: $0 [--tap <탭 클론>] <서비스…>" >&2; exit 2; }

[ -d "$tap/.git" ] || { echo "::error::탭 클론이 아니다: $tap (git clone <탭 저장소> 한 곳을 --tap이나 TAP_DIR로 준다)" >&2; exit 1; }
tap="$(cd "$tap" && pwd)"
repo="$(release_repo)"
base="${RELEASE_DOWNLOAD_BASE:-https://github.com/$repo/releases/download}"
base="${base%/}"
packaged="$(release_env PACKAGE_SERVICES)"

# 정식 Release 태그 전체 — 한 번만 읽는다(초안은 뺀다).
tags="$(gh api "repos/$repo/releases" --paginate --jq '.[] | select(.draft | not) | .tag_name')"
tag="$(grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' <<< "$tags" | sort -V | tail -1 || true)"
[ -n "$tag" ] || { echo "::error::정식 Release 태그가 없다($repo)" >&2; exit 1; }
ver="${tag#v}"

failed=()
for svc in "${svcs[@]}"; do
  if ! in_list "$svc" "$packaged"; then echo "::error::$svc는 패키지를 만드는 서비스가 아니다(PACKAGE_SERVICES: $packaged)" >&2; failed+=("$svc"); continue; fi

  tmp="$(mktemp)"
  if ! curl -fsSL "$base/$tag/$svc.rb" -o "$tmp" 2>/dev/null; then
    rm -f "$tmp"
    echo "::error::$svc: $tag Release에 $svc.rb가 없다(패키징 이전 릴리스 — 다음 릴리스를 기다린다)" >&2
    failed+=("$svc"); continue
  fi
  # 받은 파일이 그 버전의 formula인지 — 엉뚱한 파일을 탭에 넣지 않는다.
  if ! grep -q "^  version \"$ver\"$" "$tmp" || ! grep -q '^class .* < Formula$' "$tmp"; then
    rm -f "$tmp"
    echo "::error::$svc: 받은 $svc.rb가 $ver의 formula가 아니다" >&2
    failed+=("$svc"); continue
  fi

  mkdir -p "$tap/Formula"
  dest="$tap/Formula/$svc.rb"
  if [ -f "$dest" ] && cmp -s "$tmp" "$dest"; then
    echo "$svc $ver — 탭에 이미 있다"; rm -f "$tmp"; continue
  fi
  mv "$tmp" "$dest"; chmod 0644 "$dest"
  git -C "$tap" add "Formula/$svc.rb"
  git -C "$tap" commit -q -m "$svc $ver" -- "Formula/$svc.rb"
  echo "$svc $ver — 탭에 커밋했다(push는 하지 않았다)"
done

[ "${#failed[@]}" -eq 0 ] || { echo "::error::탭에 넣지 못한 서비스: ${failed[*]}" >&2; exit 1; }
