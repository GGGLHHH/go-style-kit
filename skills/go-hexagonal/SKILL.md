---
name: go-hexagonal
description: Use when writing or changing a Go service or library that talks to a database, message queue, HTTP API or other outside system - adding a feature, endpoint, repository or storage backend, making code testable without PostgreSQL or Redis, or when ports and adapters, hexagonal architecture or layering come up.
---

# Go 六边形架构(端口与适配器)

核心 = 领域类型、端口接口、用例。框架、数据库驱动、外部服务的客户端只出现在适配器里,标准库的 `net/http`、`database/sql` 也算。
`main` 是组合根,把两边接起来。依赖只向内指:适配器导入核心,核心不导入适配器。

没有外部系统的代码(解析器、算法、命令行小工具)不套这个架构。

## 布局

服务(默认):

```
cmd/billingd/main.go              组合根:读配置、选实现、接线、起服务
internal/billing/                 核心,package billing
  invoice.go                      领域类型和它的规则(Invoice、Status、Pay、ErrNotOpen)
  repository.go                   端口:Repository 接口 + 它返回的哨兵错误(ErrNotFound)
  service.go                      用例:Service
  memory.go                       内存实现 MemoryRepository
  billingtest/contract.go         契约测试 RunRepositoryContract,所有实现共用
  adapters/
    httpapi/handler.go            路由、请求体 / 响应体、错误 → 状态码
    postgres/repository.go        PG 实现、行结构体
internal/architecture/architecture_test.go   守分层(见表的最后一行)
```

库:没有 `cmd/` 和 `httpapi`。核心放模块根的包;每个适配器一个子包(`shortlink/redisstore`),只用内存实现的人就不会被迫依赖 go-redis。

## 交付前逐条过

| 看什么 | 要的样子 | 不要 |
|---|---|---|
| 领域类型 | 数据加规则方法,不带 `json`、`db` 标签 | ``type Order struct { ID string `json:"id" db:"id"` }`` 同时当响应体和数据库行 |
| 请求体、响应体、数据库行 | 适配器里各自的未导出结构体,和领域类型互相转换 | handler 里 `json.NewEncoder(w).Encode(order)` |
| 业务规则 | 在领域类型的方法或用例里:`func (o *Order) Refund(now time.Time) error`;handler 只解析请求、调用例、把错误映射成状态码 | handler 里 `if status != "paid"`;规则写进 SQL 的 `WHERE status = 'paid'`,内存实现里再抄一遍 |
| 状态变更要防并发 | 端口给原子的「读-改-写」:`Update(ctx, id, func(*Order) error) error`。PG 实现在事务里 `SELECT … FOR UPDATE`、调函数、写回;内存实现在锁里做同样的事。规则仍在领域方法里。没有规则的纯计数(访问次数)直接用存储的原子操作 | 为了原子性把规则挪进存储层:`Cancel(ctx, id)` 的文档写「只有 placed 能取消」,PG 用条件 `UPDATE`、内存实现各写一份 |
| 往老代码里加功能 | 你碰到的实体,它已有的规则一起挪进核心:加「退款」时,「取消」的状态检查也挪过去,对应的 handler 改成调用例 | 新规则在用例,老规则留在 handler 里写 SQL,同一个实体两套写法 |
| 端口的错误 | 核心定义哨兵错误;适配器把 `pgx.ErrNoRows`、`redis.Nil` 译成 `ErrNotFound`,其余错误用 `%v` 加上下文(best-practices:系统边界用 `%v`) | `fmt.Errorf("select order: %w", err)` 包着驱动的错误往上抛:调用方能 `errors.As` 出驱动的类型,换库就是破坏性变更 |
| 端口放哪、多大 | 定义在核心(用它的包),只放用例真的调用的方法,方法第一个参数是 `ctx` | 定义在 postgres 包里;单独的 `ports` 包;把 PG 实现的所有方法抄进接口 |
| 适配器的构造函数 | 返回具体类型:`postgres.NewRepository(pool) *Repository` | 返回 `billing.Repository` 接口 |
| 内存实现 | 正式实现,放核心,零值可用:没配数据库时用它起服务,测试也用它 | 只放在 `_test.go` 或 `xxxtest` 包里当测试替身;本地开发必须先起 Docker |
| 契约测试 | `billingtest.RunRepositoryContract(t, newRepo)` 一套用例;内存实现和 PG 实现的测试各调一次。PG 那边没配 `TEST_DATABASE_URL` 时 `t.Skip("要 TEST_DATABASE_URL")` | 两个实现各写各的测试;没配环境变量就 `return`(显示 PASS);并发、「不存在」之类的边界只在一个实现上测 |
| 组合根 | `main` 按配置选实现(有 `DATABASE_URL` 用 PG,没有用内存)、接线、起服务 | 用例里 `pgxpool.New`、`os.Getenv`;全局 `var db *sql.DB` |
| 守住分层 | 每个这类项目都装,布局简单的也装:把本 skill 目录下的 `template/architecture_test.go` 复制到 `internal/architecture/`,按布局改 `rules()`,`go test ./...` 就会跑 | 「结构简单 / 只有一层」就不装:下一次改动在用例里导入 pgx,没人拦 |

## 例外

只有和上表「要的样子」不一样的做法才是例外:写进 `AGENTS.md` 的例外清单,说明理由。照表做的不用记。
