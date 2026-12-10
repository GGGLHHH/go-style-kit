#!/usr/bin/env bash
# 上游有没有更新:Google 的 Go 风格指南(go/ 目录下的四个文件)、golangci-lint 的新版本。
# 有就打印出来、退出码 1。
#   指南:对着差异改 SKILL.md 和模板,再把新版本写进 GUIDE_VERSION。
#   golangci-lint:改 skills/go-style/template/golangci-lint.version,装上新版跑 tests/run.sh。
#     新加的 linter 会因为 default: all 自动启用,「启用的 linter 和清单一致」那一项会红:
#     逐个看它和指南冲不冲突,冲突的在模板里关掉并写明出处,再更新 tests/enabled-linters.txt。
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
api=https://api.github.com/repos
auth=()
[ -z "${GITHUB_TOKEN:-}" ] || auth=(-H "Authorization: Bearer $GITHUB_TOKEN")
get() { curl -fsSL ${auth[@]+"${auth[@]}"} "$1"; }
changed=0

read -r known date <GUIDE_VERSION
latest="$(grep -m 1 -oE '"sha": *"[0-9a-f]{40}"' <<<"$(get "$api/google/styleguide/commits?path=go&per_page=1")" | grep -oE '[0-9a-f]{40}')"
if [ "$latest" = "$known" ]; then
  echo "✅ 指南没有更新($date)"
else
  echo "指南更新了:$known → $latest"
  raw=https://raw.githubusercontent.com/google/styleguide
  for doc in index guide decisions best-practices; do
    diff -u --label "$doc.md@$known" --label "$doc.md@$latest" \
      <(curl -fsSL "$raw/$known/go/$doc.md") <(curl -fsSL "$raw/$latest/go/$doc.md") || true
  done
  changed=1
fi

pinned="$(tr -d '\r\n' <skills/go-style/template/golangci-lint.version)"
newest="$(grep -m 1 -oE '"tag_name": *"v[0-9.]+"' <<<"$(get "$api/golangci/golangci-lint/releases/latest")" | grep -oE 'v[0-9.]+')"
if [ "$newest" = "$pinned" ]; then
  echo "✅ golangci-lint 没有新版本($pinned)"
else
  echo "golangci-lint 有新版本:$pinned → $newest(https://github.com/golangci/golangci-lint/releases/tag/$newest)"
  changed=1
fi
exit "$changed"
