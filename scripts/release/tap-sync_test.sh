#!/usr/bin/env bash
# tap-sync.sh 테스트 — 가짜 gh(Release 태그 목록)와 file:// 내려받기 바탕, 임시 탭 클론으로 본다.
# 사용: scripts/release/tap-sync_test.sh
set -uo pipefail

root="$(cd "$(dirname "$0")/../.." && pwd)"
t="$(mktemp -d)"
trap 'rm -rf "$t"' EXIT

pass=0; failn=0
judge() { # <이름> <얻은 값> <기대 값>
  if [ "$2" = "$3" ]; then echo "ok   $1"; pass=$((pass + 1)); else echo "FAIL $1: $2 (기대 $3)"; failn=$((failn + 1)); fi
}

# 가짜 gh — `gh api repos/<r>/releases --paginate --jq …`에 $FAKE_TAGS 파일의 태그 이름을 낸다.
mkdir -p "$t/bin"
cat > "$t/bin/gh" <<'GH'
#!/usr/bin/env bash
[ "$1" = api ] && [ "$2" = "repos/me/repo/releases" ] || { echo "가짜 gh: 모르는 호출 $*" >&2; exit 1; }
cat "$FAKE_TAGS"
GH
chmod +x "$t/bin/gh"

export PACKAGE_SERVICES="a-mcp b-mcp c-mcp" GITHUB_REPOSITORY=me/repo FAKE_TAGS="$t/tags" RELEASE_DOWNLOAD_BASE="file://$t/dl"
export PATH="$t/bin:$PATH"

# formula(<서비스>, <버전>)를 릴리스 내려받기 자리에 둔다
release() {
  local svc="$1" ver="$2"
  mkdir -p "$t/dl/v$ver"
  printf 'class X < Formula\n  version "%s"\nend\n' "$ver" > "$t/dl/v$ver/$svc.rb"
}
tags() { printf '%s\n' "$@" > "$t/tags"; }

# 탭 — 원격(bare)을 달아 push가 안 되는지도 본다
git init -q --bare "$t/remote.git"
git init -q "$t/tap"
git -C "$t/tap" config user.email test@example.com; git -C "$t/tap" config user.name test
git -C "$t/tap" remote add origin "$t/remote.git"
echo "tap" > "$t/tap/README.md"; git -C "$t/tap" add README.md; git -C "$t/tap" commit -qm init
git -C "$t/tap" push -q origin HEAD:refs/heads/main
sync() { "$root/scripts/release/tap-sync.sh" --tap "$t/tap" "$@" >/dev/null 2>&1; }
count() { git -C "$t/tap" rev-list --count HEAD; }
subjects() { git -C "$t/tap" log --format=%s -n "$1" | tr '\n' '|'; }
remote_head() { git -C "$t/remote.git" rev-parse refs/heads/main; }
remote0="$(remote_head)"

# 1) 최신 정식 태그(semver 최대, 접미 태그·초안은 제외)의 formula를 서비스마다 커밋한다
release a-mcp 0.9.0; release a-mcp 0.10.0; release b-mcp 0.10.0; release a-mcp 0.11.0-rc.1
tags v0.9.0 v0.10.0 v0.11.0-rc.1
sync a-mcp b-mcp; judge "정상 종료" "$?" 0
judge "a는 0.10.0(0.9.0·접미 태그 아님)" "$(grep -c 'version "0.10.0"' "$t/tap/Formula/a-mcp.rb")" 1
judge "b도 같은 Release에서 들어간다" "$(grep -c 'version "0.10.0"' "$t/tap/Formula/b-mcp.rb")" 1
judge "서비스마다 커밋 하나(메시지 <서비스> <버전>)" "$(count)/$(subjects 2)" "3/b-mcp 0.10.0|a-mcp 0.10.0|"
judge "push는 하지 않는다" "$(remote_head)" "$remote0"

# 2) 다시 돌려도 새 커밋이 없다
sync a-mcp b-mcp; judge "다시 돌려도 정상 종료" "$?" 0
judge "내용이 같으면 커밋하지 않는다" "$(count)" 3

# 3) 새 Release가 나오면 그 formula만 새 커밋 — 탭에 스테이징해 둔 남의 파일은 섞이지 않는다
release a-mcp 0.10.1; release b-mcp 0.10.1; tags v0.9.0 v0.10.0 v0.10.1
echo x > "$t/tap/other.txt"; git -C "$t/tap" add other.txt
sync a-mcp; judge "새 버전 정상 종료" "$?" 0
judge "새 버전 커밋 하나" "$(count)/$(subjects 1)" "4/a-mcp 0.10.1|"
judge "그 커밋에는 formula만 담긴다" "$(git -C "$t/tap" show --name-only --format= HEAD | tr '\n' ' ')" "Formula/a-mcp.rb "
judge "남의 스테이징은 그대로 남는다" "$(git -C "$t/tap" diff --cached --name-only | tr '\n' ' ')" "other.txt "
git -C "$t/tap" reset -q other.txt; rm "$t/tap/other.txt"

# 4) 최신 Release에 그 서비스의 formula가 없으면 그 서비스만 실패하고 나머지는 계속한다
release a-mcp 0.10.2; tags v0.10.2
sync c-mcp a-mcp; judge "formula 없는 서비스가 있으면 실패 코드" "$([ $? -ne 0 ] && echo fail)" fail
judge "나머지(a)는 계속 처리한다" "$(subjects 1)" "a-mcp 0.10.2|"
judge "formula 없는 서비스(c)는 탭에 없다" "$([ -e "$t/tap/Formula/c-mcp.rb" ] && echo 있다 || echo 없다)" 없다

# 5) 잘못된 입력
sync nope-mcp; judge "PACKAGE_SERVICES에 없는 서비스면 실패" "$([ $? -ne 0 ] && echo fail)" fail
"$root/scripts/release/tap-sync.sh" --tap "$t/없는곳" a-mcp >/dev/null 2>&1; judge "탭 클론이 아니면 실패" "$([ $? -ne 0 ] && echo fail)" fail
"$root/scripts/release/tap-sync.sh" --tap "$t/tap" >/dev/null 2>&1; judge "서비스 이름이 없으면 실패" "$([ $? -ne 0 ] && echo fail)" fail
# 받은 파일의 버전이 태그와 다르면 탭에 넣지 않는다
mkdir -p "$t/dl/v0.10.3"; printf 'class X < Formula\n  version "9.9.9"\nend\n' > "$t/dl/v0.10.3/b-mcp.rb"
tags v0.10.3; before="$(count)"
sync b-mcp; judge "버전이 어긋난 formula는 거절" "$([ $? -ne 0 ] && echo fail)/$(count)" "fail/$before"
# 정식 태그가 하나도 없으면(접미 태그뿐) 실패
tags v0.11.0-rc.1
sync a-mcp; judge "정식 Release 태그가 없으면 실패" "$([ $? -ne 0 ] && echo fail)/$(count)" "fail/$before"

echo "통과 $pass, 실패 $failn"
[ "$failn" -eq 0 ]
