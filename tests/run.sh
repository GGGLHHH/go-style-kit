#!/usr/bin/env bash
# 测试配置模板、apply.sh 和架构测试模板。要 go 和 golangci-lint(版本和 skills/go-style/template/golangci-lint.version 一致);不联网。
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
APPLY="$ROOT/skills/go-style/scripts/apply.sh"
VERSION="$(tr -d '\r\n' <"$ROOT/skills/go-style/template/golangci-lint.version")"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
export GOFLAGS=-mod=mod GOPROXY=off GOTOOLCHAIN=local

fails=0
check() { # $1=说明 $2=期望 $3=实际
  if [ "$2" = "$3" ]; then echo "  ok   $1"; else echo "  FAIL $1:期望 [$2],实际 [$3]"; fails=$((fails + 1)); fi
}
code() { local rc=0; "$@" >"$work/out" 2>&1 || rc=$?; echo "$rc"; }
lint() { (cd "$1" && golangci-lint run ./... --output.text.print-issued-lines=false --output.text.colors=false 2>&1 || true); }
fixture() { cp -r "$ROOT/tests/fixtures/$1" "$work/$2"; bash "$APPLY" "$work/$2" >/dev/null; }

echo "▶ golangci-lint 的版本"
have="$(golangci-lint version 2>&1 | grep -oE 'version v?[0-9]+\.[0-9]+\.[0-9]+' | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' || true)"
check "和 golangci-lint.version 一致(不一致时下面的结果不算数)" "${VERSION#v}" "$have"

echo "▶ 启用的 linter 和清单一致"
# 升级 golangci-lint 多出来的 linter 会自动启用:这里先红,看过它和指南冲不冲突再更新清单。
fixture clean listed
(cd "$work/listed" && golangci-lint linters) | tr -d '\r' | awk '/^Enabled/ { on = 1; next } /^$/ { on = 0 } on && /^[a-z]/ { sub(/:.*/, ""); sub(/ .*/, ""); print }' | sort >"$work/enabled"
check "和 tests/enabled-linters.txt 一样" 0 "$(code diff <(tr -d '\r' <"$ROOT/tests/enabled-linters.txt") "$work/enabled")"
[ ! -s "$work/out" ] || sed 's/^/       /' "$work/out"

echo "▶ fixtures/violations 里每个 want 都报了"
fixture violations bad
lint "$work/bad" | tr '\\' '/' | sed -nE 's#^([^:]+):([0-9]+):([0-9]+:)? .*\(([a-z0-9_]+)\)$#\1:\2:\4#p' | sort -u >"$work/reported"
(cd "$ROOT/tests/fixtures/violations" && grep -rnE --include='*.go' --include=go.mod 'want: ' . || true) | tr -d '\r' | sed 's#^\./##' |
  awk -F: '{ file = $1; line = $2; rest = $0; prev = (rest ~ /上一行 want: /); sub(/.*want: /, "", rest); n = split(rest, linters, " "); for (i = 1; i <= n; i++) print file ":" (line - prev) ":" linters[i] }' >"$work/wanted"
check "want 注释读到了" yes "$([ "$(wc -l <"$work/wanted")" -gt 30 ] && echo yes || echo no)"
while read -r want; do
  check "$want" yes "$(grep -qxF "$want" "$work/reported" && echo yes || echo no)"
done <"$work/wanted"

echo "▶ fixtures/clean:照规范写的代码不报"
fixture clean good
check "golangci-lint 没有问题" 0 "$(cd "$work/good" && code golangci-lint run ./...)"
[ ! -s "$work/out" ] || grep -v '^0 issues' "$work/out" | sed 's/^/       /' || true
check "go vet" 0 "$(cd "$work/good" && code go vet ./...)"
check "go test" 0 "$(cd "$work/good" && code go test ./...)"

echo "▶ 更新、检查"
p="$work/good"
check "刚装完 --check 通过" 0 "$(code bash "$APPLY" --check "$p")"
awk '{ print } /# >>> 项目自己的 rules/ { print "      - path: fetch/\n        linters: [noctx]" }' "$p/.golangci.yml" >"$work/edited" && cp "$work/edited" "$p/.golangci.yml"
check "「项目自己的」段里加的不算改动" 0 "$(code bash "$APPLY" --check "$p")"
check "  而且生效" 0 "$(cd "$p" && code golangci-lint run ./...)"
sed -i.bak 's/check-type-assertions: true/check-type-assertions: false/' "$p/.golangci.yml"
check "手改了别处,--check 报错" 1 "$(code bash "$APPLY" --check "$p")"
bash "$APPLY" "$p" >/dev/null
check "重跑就改回来" 0 "$(code bash "$APPLY" --check "$p")"
check "  自己加的还在" 1 "$(grep -c '^      - path: fetch/$' "$p/.golangci.yml")"
check "  手改的没了" 0 "$(grep -c 'check-type-assertions: false' "$p/.golangci.yml" || true)"
sed -i.bak 's/$/\r/' "$p/.golangci.yml"
check "CRLF 检出的文件不算改动" 0 "$(code bash "$APPLY" --check "$p")"
sed -i.bak 's/^\(# >>> go-style-kit:由 apply.sh 生成,用 golangci-lint\) [^ ]* /\1 v0.0.0 /' "$p/.golangci.yml"
check "落后于本仓库,--check 报错" 1 "$(code bash "$APPLY" --check "$p")"
bash "$APPLY" "$p" >/dev/null
awk '{ print } /# >>> 项目自己的 settings/ { print "    errcheck:\n      check-blank: true" }' "$p/.golangci.yml" >"$work/edited" && cp "$work/edited" "$p/.golangci.yml"
check "「项目自己的」段里和规范重名的键,--check 报错" 1 "$(code bash "$APPLY" --check "$p")"
check "  更新时也什么都不写" 1 "$(code bash "$APPLY" "$p")"
check "  文件原样" 1 "$(grep -c '^      check-blank: true$' "$p/.golangci.yml")"

echo "▶ 冲突和误用:什么都不写"
c="$work/conflict"
cp -r "$ROOT/tests/fixtures/clean" "$c"
printf 'version: "2"\nlinters:\n  default: standard\n' >"$c/.golangci.yml"
cp "$c/.golangci.yml" "$work/before"
check "已有别的 .golangci.yml" 1 "$(code bash "$APPLY" "$c")"
check "  没动它" 0 "$(code cmp "$c/.golangci.yml" "$work/before")"
rm "$c/.golangci.yml"; touch "$c/.golangci.yaml"
check "已有 .golangci.yaml" 1 "$(code bash "$APPLY" "$c")"
check "  没建 .golangci.yml" no "$([ -e "$c/.golangci.yml" ] && echo yes || echo no)"
rm "$c/.golangci.yaml"
check "没装过就 --check" 1 "$(code bash "$APPLY" --check "$c")"
mkdir "$work/empty"
check "不是 Go 项目" 1 "$(code bash "$APPLY" "$work/empty")"

echo "▶ 架构测试模板(go-hexagonal)"
a="$work/arch"
mkdir -p "$a/cmd/billingd" "$a/internal/billing/adapters/sqlstore" "$a/internal/architecture"
printf 'module example.com/arch\n\ngo 1.25\n' >"$a/go.mod"
printf '// Package billing 管发票。\npackage billing\n\n// Invoice 是一张发票。\ntype Invoice struct {\n\tID string\n}\n' >"$a/internal/billing/invoice.go"
printf '// Package sqlstore 用 SQL 存发票。\npackage sqlstore\n\nimport (\n\t"database/sql"\n\n\t"example.com/arch/internal/billing"\n)\n\n// Row 是发票表的一行。\ntype Row struct {\n\tID string %s\n}\n\n// Invoice 把 db 里的一行转成发票。\nfunc Invoice(_ *sql.DB, row Row) billing.Invoice { return billing.Invoice{ID: row.ID} }\n' '`db:"id"`' >"$a/internal/billing/adapters/sqlstore/row.go"
printf '// Billingd 是发票服务。\npackage main\n\nimport "example.com/arch/internal/billing/adapters/sqlstore"\n\nfunc main() { _ = sqlstore.Invoice(nil, sqlstore.Row{}) }\n' >"$a/cmd/billingd/main.go"
cp "$ROOT/skills/go-hexagonal/template/architecture_test.go" "$a/internal/architecture/"
bash "$APPLY" "$a" >/dev/null
check "照布局写的通过" 0 "$(cd "$a" && code go test ./...)"
check "  模板本身过得了规范" 0 "$(cd "$a" && code golangci-lint run ./...)"
[ ! -s "$work/out" ] || grep -v '^0 issues' "$work/out" | sed 's/^/       /' || true
printf 'package billing\n\nimport "database/sql"\n\n// Open 打开数据库。\nfunc Open() (*sql.DB, error) { return sql.Open("x", "y") }\n' >"$a/internal/billing/open.go"
check "核心里导入 database/sql 就红" 1 "$(cd "$a" && code go test ./internal/architecture/)"
check "  指出是哪个文件哪一行" 1 "$(grep -c 'internal/billing/open.go:3:导入了 database/sql' "$work/out")"
rm "$a/internal/billing/open.go"
printf 'package billing\n\nimport "example.com/arch/internal/billing/adapters/sqlstore"\n\n// Last 返回最后一行。\nvar Last sqlstore.Row\n' >"$a/internal/billing/last.go"
check "核心导入适配器就红" 1 "$(cd "$a" && code go test ./internal/architecture/)"
check "  说明是适配器" 1 "$(grep -c 'last.go:3:导入了适配器' "$work/out")"
rm "$a/internal/billing/last.go"
printf 'package billing\n\n// Line 是发票的一行。\ntype Line struct {\n\tCents int64 %s\n}\n' '`json:"cents"`' >"$a/internal/billing/line.go"
check "领域类型带 json 标签就红" 1 "$(cd "$a" && code go test ./internal/architecture/)"
check "  指出是哪一行" 1 "$(grep -c 'line.go:5:结构体标签 json' "$work/out")"
l="$work/lib"
mkdir -p "$l/internal/architecture"
printf 'module example.com/lib\n\ngo 1.25\n' >"$l/go.mod"
printf '// Package lib 是一个库。\npackage lib\n' >"$l/lib.go"
cp "$ROOT/skills/go-hexagonal/template/architecture_test.go" "$l/internal/architecture/"
check "没按布局改 rules(库没有 internal/ 核心)就红,不空跑" 1 "$(cd "$l" && code go test ./internal/architecture/)"
check "  说明 root 写错了" 1 "$(grep -c '除了本测试没有 .go 文件' "$work/out")"

echo
[ "$fails" -eq 0 ] || { echo "❌ $fails 项失败"; exit 1; }
echo "✅ 全部通过"
