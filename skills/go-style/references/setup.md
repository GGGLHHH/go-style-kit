# 给项目装上这套配置

要 Go 1.26 以上(golangci-lint v2.16.0 自己要用它编译;项目 `go.mod` 里的版本可以更低)和 bash(Windows 上用 Git Bash)。
脚本在本 skill 目录的 `scripts/apply.sh`。

## 新项目

```bash
bash <skill 目录>/scripts/apply.sh .
```

它生成整个 `.golangci.yml`:先全开 golangci-lint 的所有 linter,再关掉和 Google 风格指南冲突的,每条写了出处。
文件里标着「>>> 项目自己的」的四段归项目,更新时原样保留,别处由脚本管:

| 段 | 写什么 |
|---|---|
| `depguard` | 项目自己禁用的包(规则名别叫 `style`) |
| `settings` | 规范没配的 linter 的设置,比如 `importas` 的别名、`goheader` 的模板 |
| `paths` | 整个不查的目录:第三方代码等(带 `Code generated … DO NOT EDIT.` 的生成代码已经自动跳过) |
| `rules` | 某个目录整体例外,带上理由 |

然后把这几样接上:

1. **命令**(用 Makefile 就放进去;justfile 同理)。golangci-lint 用 `go run` 跑,版本从 `.golangci.yml` 第一行读,升级规范时不用改这里:

   ```make
   GOLANGCI_LINT_VERSION := $(shell sed -n '1s/.*golangci-lint \(v[0-9.]*\).*/\1/p' .golangci.yml)
   GOLANGCI_LINT := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

   lint:
   	$(GOLANGCI_LINT) run ./...
   	go test -race ./...

   fmt:
   	$(GOLANGCI_LINT) fmt ./...
   ```

   第一次 `go run` 要编译一分钟左右,之后走缓存。格式化(gofumpt、gci)也在 `run` 里查,`fmt` 负责改。

2. **CI**:跑同样的命令,加上官方的漏洞扫描 `go run golang.org/x/vuln/cmd/govulncheck@latest ./...`。
   想在 CI 里确认没人手改配置:检出本仓库后跑 `bash <本仓库>/skills/go-style/scripts/apply.sh --check .`。

3. **`AGENTS.md`**(没有就建;也叫 `CLAUDE.md` 的两份保持一致)加一节:

   ```markdown
   ## 代码风格

   遵循 Google Go 风格指南,写法和判断标准见 go-style skill。
   每个改动过 `make lint`;`.golangci.yml` 由 go-style-kit 生成,只改「项目自己的」几段。

   ### 例外

   - (哪里、什么例外、依据)
   ```

## 已有的项目

1. 跑 `apply.sh`。已经有 `.golangci.yml`(或 `.yaml` / `.toml` / `.json`)时它什么都不写:备份旧文件、删掉,再跑;
   旧配置里还要的设置挪进「项目自己的」几段。
2. 先让工具改掉能自动改的:`$(GOLANGCI_LINT) fmt ./...`,再 `$(GOLANGCI_LINT) run --fix ./...`。
3. 按 linter 统计剩下的:
   `$(GOLANGCI_LINT) run ./... --output.text.print-issued-lines=false | grep -oE '\([a-z0-9_]+\)$' | sort | uniq -c | sort -rn`
4. 一次清不完时二选一:
   - **只管新代码**:CI 里加 `--new-from-rev=origin/main`,改到哪个文件清哪个文件。
   - **某条 linter 分批清**:在「项目自己的 rules」里先放行它,写上「存量 N 处,分批改」,清完删掉:
     ```yaml
           - path: .*
             linters: [wrapcheck]   # 存量 120 处,分批改
     ```
5. lint 干净之后,再按 `SKILL.md` 的表过命名、接口、错误。这部分改动大,和 lint 分开提交。

## 例外怎么写

- **一处**:`//nolint:名字 // 理由`,写在那一行末尾或上一行。没写名字、没写理由、压了却没东西可压,nolintlint 都会报。
- **一个文件**:同样的注释写在 `package` 那一行的上面。
- **一个目录**:「项目自己的 rules」里加一条,带 `path` 和理由。
- 都要记进 `AGENTS.md` 的例外清单。「改起来麻烦」「现在能跑」不是理由。

## 升级

更新本仓库(或插件),在项目里重跑 `apply.sh .`,看 `git diff`,再 `make lint`。
golangci-lint 升级后新加的 linter 会自动启用(`default: all`),可能多出一批报告:按上面「已有的项目」的办法处理。
`apply.sh --check .` 只检查不改,手改过或落后了退出码是 1。
