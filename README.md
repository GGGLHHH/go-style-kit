# go-style-kit

Go 项目共用的代码规范:代码风格依据 [Google Go 风格指南](https://google.github.io/styleguide/go/),架构用六边形(端口与适配器)。给人用,也给编码代理用。

| 部分 | 管什么 | 在哪 |
|---|---|---|
| lint 配置 | 工具能守的:golangci-lint 全开,只关和指南冲突的,关的每一条写了出处;格式用 gofumpt + gci | `skills/go-style/template/`,用 `apply.sh` 装进项目 |
| `go-style` skill | 工具守不了的:错误信息和包装、空切片、接口放哪、名字的重复、测试的失败信息、什么算合理的例外 | `skills/go-style/SKILL.md` |
| `go-hexagonal` skill | 连数据库、外部接口的服务和库怎么分层:领域类型、端口、用例、内存实现、适配器、组合根、契约测试 | `skills/go-hexagonal/SKILL.md` |
| 架构测试 | 核心里导入 `database/sql`、pgx、gin 之类,或者导入本模块的适配器,或者领域类型带 `json` / `db` 标签,就红。复制进项目就能跑 | `skills/go-hexagonal/template/architecture_test.go` |

指南的条目有一大半工具能守,剩下的要靠判断,所以配置和 skill 分开。

## 为什么是「全开再关」

golangci-lint v2.16.0 有一百来个 linter。配置用 `default: all`,然后只关三类:

- **和指南冲突的**:`nonamedreturns`(指南允许命名返回值)、`noinlineerr`(`if err := f(); err != nil` 正是指南的写法)、`exhaustruct`(指南要求零值字段不写)、`testpackage`、`lll`(指南没有行宽)、`prealloc`、`varnamelen`、`err113`、`wrapcheck`、`wsl`……
- **和用途冲突的**:`gosmopolitan`(会报中文字符串)、`tagliatelle`(JSON 字段名由接口的使用方定)、`mnd`、`godox`。
- **已废弃的**。

开着的也按指南调过:`errorlint` 不强制处处 `%w`(指南要求系统边界用 `%v`);`depguard` 禁断言库(testify、gomega)和 `math/rand`;`ireturn` 连标准库接口也不许返回;`nolintlint` 要求每个 `//nolint` 写明是哪条、为什么。

golangci-lint 的版本钉死在 `golangci-lint.version`:`default: all` 下启用哪些 linter 取决于版本,升级时测试会列出新加的,逐个看过再放行。

## 用在一个项目里

要 Go 1.26 以上(golangci-lint 自己要;项目 `go.mod` 里的版本可以更低)、bash(Windows 上用 Git Bash)。

**1. 装配置**

```bash
git clone https://github.com/GGGLHHH/go-style-kit
bash go-style-kit/skills/go-style/scripts/apply.sh <项目目录>
```

生成整个 `.golangci.yml`。里面标着「项目自己的」四段(禁用的包、额外的 linter 设置、不查的目录、目录级例外)归项目,更新时原样保留;
已经有别的 golangci-lint 配置时什么都不写,只说明怎么处理。
Makefile、CI、`AGENTS.md` 怎么接,老项目怎么分步接入,见 [references/setup.md](skills/go-style/references/setup.md)。

**2. 装 skill**

Claude Code:

```bash
claude plugin marketplace add GGGLHHH/go-style-kit
claude plugin install go-style-kit@go-style-kit
```

别的代理(Codex、Cursor、Gemini CLI …):`npx skills add GGGLHHH/go-style-kit`。
想让项目里的人都用同一版:把 `skills/go-style/`、`skills/go-hexagonal/` 整个复制进项目的 `.claude/skills/`(或 `.agents/skills/`)。

装好后可以直接跟代理说「按 go-style 给这个项目装上配置」「按 go-style 整改这个包」「按 go-hexagonal 给订单模块加退款」。

**3. 守住分层**(连数据库、外部接口的项目)

```bash
mkdir -p <项目目录>/internal/architecture
cp go-style-kit/skills/go-hexagonal/template/architecture_test.go <项目目录>/internal/architecture/
```

按项目的布局改文件里的 `rules()`(缺省:`internal/` 下除了各模块的 `adapters/` 都算核心;库没有 `internal/` 时改成 `root: "."`),
之后 `go test ./...` 就会跑它。`rules()` 没改对、核心目录下没有代码时它会红,不会空跑通过。

**4. 升级**

更新本仓库(或插件),在项目里重跑 `apply.sh .`,看 `git diff`。`apply.sh --check .` 只检查不改,可以放进 CI。

## 效果

同样的任务交给同一个模型,项目里都装了这套 lint 配置、`AGENTS.md` 里都写了「遵循 Google Go 风格指南,`golangci-lint` 全绿」,
一边没有 skill,另一边把两个 skill 放进项目并在 `AGENTS.md` 里指向它们。12 份代码最后都是 lint 0 问题、测试全过。

风格这边差别小:linter 全开之后,剩下能挑的已经不多。

| 三个小任务(写限流包、写给别人用的库、整改旧代码) | 没有 skill | 有 skill |
|---|---|---|
| 错误信息带 `failed to` 之类的空话 | 1 | 0 |
| API 区分 nil 和空切片(文档写「返回空切片而不是 nil」、测试断言非 nil) | 1 | 0 |
| 调用方要区分的「不存在」只是一段错误文字,没有哨兵错误 | 1 | 0 |

架构那边差别大。三个任务都要连外部存储,开发机上没有 PostgreSQL / Redis:

| 三个任务(新建订单服务、往 handler 里直接写 SQL 的老代码加退款、写短链接库) | 没有 | 有 |
|---|---|---|
| 领域类型带 `json` / `db` 标签,同时当响应体和数据库行 | 1 个任务 | 0 |
| 状态规则(只有 placed 能取消、只有 paid 能退款)写进 SQL 的 `WHERE status = …`,内存实现再抄一遍 | 2 个 | 0 |
| 适配器用 `%w` 把 pgx / go-redis 的错误交给上层 | 2 个 | 0 |
| 内存实现只是测试替身或干脆没有,没数据库就起不了服务 | 2 个 | 0 |
| 内存实现和真实存储不跑同一套契约测试 | 2 个 | 0 |
| 有守分层的测试 | 0 个 | 3 个 |

没有 skill 时,代理大多已经会定义接口、分包,差在上面这些细处;最常见的是为了并发安全把业务规则挪进 SQL。

样本很小,只说明它对准了真实的失误,不是通用的评分。

## 维护

- **改规则**:能用 linter 或架构测试守的放模板,不写进 skill。开着的 linter 改了设置,要在 `tests/fixtures/violations/` 里违反一次,行尾写 `// want: 名字`。
- **改 skill**:先找到代理真的会犯的错再写,写完拿同样的任务重跑;不为「可能会」加内容。
- **测试**:`bash tests/run.sh`(查启用的 linter 和清单一致、每个 `want` 都报了、干净代码不误报、`apply.sh` 的各种情况、架构测试模板两个方向都对)。
  要装和 `golangci-lint.version` 同版本的 golangci-lint。
- **上游**:`bash tests/check-upstream.sh` 打印指南的差异、golangci-lint 的新版本,每月自动跑一次。指南改完把新版本写进 `GUIDE_VERSION` 和 `SKILL.md` 开头;
  golangci-lint 升级的步骤写在脚本开头。

## 许可

[MIT](LICENSE)。规则出自 Google 的指南(CC BY 3.0),见 [NOTICE](NOTICE)。和 Google 没有关系。
