#!/usr/bin/env bash
# 把规范的 golangci-lint 配置装进一个 Go 项目,或更新已经装过的。
#
#   bash apply.sh [项目目录]           装上,或更新已经装过的
#   bash apply.sh --check [项目目录]   只检查:装过、没被手改、不落后于本仓库。有出入退出码 1,给 CI 用
#
# 项目目录缺省是当前目录,要有 go.mod 或 go.work。整个 .golangci.yml 由本脚本生成,
# 只有「>>> 项目自己的」到「<<< 项目自己的」之间的几段是项目自己的,更新时原样保留。
# 已经有别的 golangci-lint 配置时一个字都不写,列出来退出。
set -euo pipefail

KIT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TEMPLATE="$KIT/template/golangci.yml"
VERSION="$(tr -d '\r\n' <"$KIT/template/golangci-lint.version")"
HEADER='# >>> go-style-kit'
CONFIG=.golangci.yml
die() { echo "❌ $*" >&2; exit 1; }

CHECK=; DIR=.
while [ $# -gt 0 ]; do
  case "$1" in
    --check) CHECK=1 ;;
    -h|--help) awk 'NR > 1 && !/^#/ { exit } NR > 1 { sub(/^# ?/, ""); print }' "$0"; exit 0 ;;
    -*) die "不认识的参数 $1(用 --help 看用法)" ;;
    *) DIR="$1" ;;
  esac
  shift
done
cd "$DIR"
[ -f go.mod ] || [ -f go.work ] || die "$PWD 没有 go.mod 或 go.work"

installed=
if [ -f "$CONFIG" ] && head -n 1 "$CONFIG" | grep -q "^$HEADER"; then installed=1; fi
[ -n "$CHECK" ] && [ -z "$installed" ] && die "$PWD 还没装过"

# ── 冲突:golangci-lint 只读一个配置文件 ──
conflicts=()
if [ -f "$CONFIG" ] && [ -z "$installed" ]; then
  conflicts+=("$CONFIG 不是 go-style-kit 生成的:先备份,删掉它再跑;要保留的设置装好后写进「项目自己的」几段")
fi
for f in .golangci.yaml .golangci.toml .golangci.json; do
  [ ! -f "$f" ] || conflicts+=("有 $f:golangci-lint 只读一个配置文件。删掉它,要保留的设置装好后写进 $CONFIG 里「项目自己的」几段")
done
if [ "${#conflicts[@]}" -gt 0 ]; then printf '❌ %s\n' "${conflicts[@]}" >&2; die "有冲突,什么都没改"; fi

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

# ── 生成:模板 + 现有文件里「项目自己的」几段 ──
{
  echo "$HEADER:由 apply.sh 生成,用 golangci-lint $VERSION 跑。只改「>>> 项目自己的」几段,别的改了会被覆盖。"
  tr -d '\r' <"$TEMPLATE"
} >"$work/template"
[ -f "$CONFIG" ] && tr -d '\r' <"$CONFIG" >"$work/current" || : >"$work/current"
# 第一遍读现有文件,收集每一段;第二遍照模板输出,有现成的段就换上。段名是「项目自己的」后面的英文单词。
awk -v unknown="$work/unknown" '
  function slot(line,   s) { s = line; sub(/.*项目自己的 /, "", s); match(s, /^[a-z]+/); return substr(s, 1, RLENGTH) }
  FILENAME == ARGV[1] {
    if ($0 ~ /# >>> 项目自己的 /) { name = slot($0); inside = 1; found[name] = 1; next }
    if ($0 ~ /# <<< 项目自己的 /) { inside = 0; next }
    if (inside) saved[name] = saved[name] $0 "\n"
    next
  }
  $0 ~ /# >>> 项目自己的 / { print; name = slot($0); known[name] = 1; if (name in found) { printf "%s", saved[name]; skip = 1 }; next }
  $0 ~ /# <<< 项目自己的 / { skip = 0; print; next }
  !skip { print }
  END { for (n in found) if (!(n in known)) print n > unknown }
' "$work/current" "$work/template" >"$work/$CONFIG"
if [ -s "$work/unknown" ]; then
  die "现有 $CONFIG 里的这几段新模板没有了:$(tr '\n' ' ' <"$work/unknown")。把里面的内容挪到别的段再跑"
fi

# 有 golangci-lint 就顺便验证一遍:「项目自己的」几段写错了,这里就报。
verify() {
  command -v golangci-lint >/dev/null || return 0
  golangci-lint config verify --config "$1" >"$work/err" 2>&1 || { cat "$work/err" >&2; die "生成的配置通不过 golangci-lint config verify(多半是「项目自己的」几段写错了)"; }
}

if [ -n "$CHECK" ]; then
  cmp -s "$work/current" "$work/$CONFIG" || die "$CONFIG 和规范不一致(手改过「项目自己的」以外的内容,或者规范更新了):运行 apply.sh 更新"
  verify "$CONFIG"
  echo "✅ 和规范一致(golangci-lint $VERSION)"
  exit 0
fi
verify "$work/$CONFIG"
if [ -f "$CONFIG" ] && cmp -s "$work/current" "$work/$CONFIG"; then
  echo "  没有要改的"
else
  cat "$work/$CONFIG" >"$CONFIG"
  echo "  写入 $CONFIG"
fi
echo "✅ 完成。接着跑:go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$VERSION run ./..."
