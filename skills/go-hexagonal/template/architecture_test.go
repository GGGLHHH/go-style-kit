// Package architecture_test 守六边形架构的依赖规则:核心(领域类型、端口、用例)不认识
// Web 框架、数据库驱动、消息队列,也不导入本模块的适配器;依赖只向内指。
//
// 由 go-style-kit 的 go-hexagonal skill 提供。复制到 internal/architecture/architecture_test.go
// (或模块里任意一个目录)后,只改 rules 和 outerPackages,别的不用动。go test ./... 就会跑它。
package architecture_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// rule 是一条依赖规则:root 下的 .go 文件(except 放行的除外)不许导入 deny 里的包。
type rule struct {
	// root 是要检查的目录,相对模块根,用 / 分隔,如 "internal"。
	root string
	// except 放行的路径:相对 root 的路径里某一段以它开头。"adapters/" 放行每个模块的 adapters 目录。
	except []string
	// deny 是不许导入的包:导入路径等于它,或以「它 + /」开头。
	deny []string
	// tags 是核心的结构体里不许出现的标签键:领域类型不兼做请求体、响应体、数据库行。
	tags []string
	// reason 在失败时告诉人为什么。
	reason string
}

// outerPackages 返回框架、数据库、消息队列、外部服务的包:核心一个都不该认识。按项目实际用到的增减。
func outerPackages() []string {
	return []string{
		"net/http", "net/rpc", "database/sql",
		"github.com/gin-gonic/gin", "github.com/labstack/echo", "github.com/go-chi/chi",
		"github.com/gofiber/fiber", "github.com/gorilla/mux", "github.com/danielgtaylor/huma",
		"google.golang.org/grpc", "connectrpc.com", "github.com/grpc-ecosystem",
		"github.com/jackc/pgx", "github.com/lib/pq", "github.com/go-sql-driver/mysql",
		"gorm.io", "github.com/jmoiron/sqlx", "entgo.io", "github.com/uptrace/bun",
		"github.com/Masterminds/squirrel", "go.mongodb.org/mongo-driver",
		"github.com/redis/go-redis", "github.com/go-redis/redis",
		"github.com/segmentio/kafka-go", "github.com/IBM/sarama", "github.com/nats-io",
		"github.com/rabbitmq/amqp091-go", "github.com/aws/aws-sdk-go-v2", "cloud.google.com/go",
		"github.com/spf13/viper", "github.com/spf13/cobra",
	}
}

// ↓↓↓ 按项目改这里 ↓↓↓

// rules 返回本项目的规则。缺省布局:internal/ 下除了各模块的 adapters/ 都是核心,cmd/ 是组合根(不查)。
// 库没有 internal/ 时改成 root: ".",except 加上 "cmd/"。
func rules() []rule {
	return []rule{{
		root:   "internal",
		except: []string{"adapters/"},
		deny:   outerPackages(),
		tags:   []string{"json", "xml", "yaml", "toml", "db", "gorm", "bson", "sql", "form", "query"},
		reason: "核心不依赖框架和数据库:这类代码放 adapters/",
	}}
}

// ↑↑↑ 按项目改这里 ↑↑↑

func TestDependencyRules(t *testing.T) {
	here, err := os.Getwd()
	if err != nil {
		t.Fatalf("取当前目录: %v", err)
	}
	root, module := moduleRoot(t, here)
	var problems []string
	for _, r := range rules() {
		files := goFiles(t, filepath.Join(root, filepath.FromSlash(r.root)), here)
		if len(files) == 0 {
			t.Fatalf("%s 下除了本测试没有 .go 文件:rules 里的 root 写错了?", r.root)
		}
		for _, file := range files {
			relative := filepath.ToSlash(strings.TrimPrefix(file, filepath.Join(root, filepath.FromSlash(r.root))+string(filepath.Separator)))
			if allowed(relative, r.except) {
				continue
			}
			problems = append(problems, check(t, file, r.root+"/"+relative, module, &r)...)
		}
	}
	if len(problems) > 0 {
		t.Errorf("违反依赖规则 %d 处:\n%s", len(problems), strings.Join(problems, "\n"))
	}
}

// check 返回一个核心文件里违反规则的地方。
func check(t *testing.T, file, name, module string, r *rule) []string {
	t.Helper()
	fset := token.NewFileSet()
	parsed, err := parser.ParseFile(fset, file, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("解析 %s: %v", name, err)
	}
	at := func(pos token.Pos) string { return name + ":" + strconv.Itoa(fset.Position(pos).Line) + ":" }
	var problems []string
	for _, spec := range parsed.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			t.Fatalf("%s: 导入路径 %s: %v", name, spec.Path.Value, err)
		}
		if denied(path, r.deny) {
			problems = append(problems, at(spec.Pos())+"导入了 "+path+"("+r.reason+")")
		}
		if local, ok := strings.CutPrefix(path, module+"/"); ok && allowed(local+"/", r.except) {
			problems = append(problems, at(spec.Pos())+"导入了适配器 "+path+"(依赖只向内指:适配器认识核心,核心不认识适配器)")
		}
	}
	for _, field := range taggedFields(parsed) {
		for _, key := range r.tags {
			if _, found := reflect.StructTag(field.tag).Lookup(key); found {
				problems = append(problems, at(field.pos)+"结构体标签 "+key+"(领域类型不兼做请求体、响应体、数据库行:在适配器里另定义结构体再转换)")
			}
		}
	}
	return problems
}

// taggedField 是一个带标签的结构体字段。
type taggedField struct {
	pos token.Pos
	tag string
}

// taggedFields 返回文件里所有带标签的结构体字段。
func taggedFields(file *ast.File) []taggedField {
	var fields []taggedField
	ast.Inspect(file, func(node ast.Node) bool {
		if field, ok := node.(*ast.Field); ok && field.Tag != nil {
			if tag, err := strconv.Unquote(field.Tag.Value); err == nil {
				fields = append(fields, taggedField{pos: field.Pos(), tag: tag})
			}
		}
		return true
	})
	return fields
}

// denied 报告 path 是否是 deny 里的某个包或它的子包。
func denied(path string, deny []string) bool {
	for _, prefix := range deny {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			return true
		}
	}
	return false
}

// allowed 报告 relative 里是否有某一段以 except 里的某一项开头。
func allowed(relative string, except []string) bool {
	for _, prefix := range except {
		if strings.HasPrefix(relative, prefix) || strings.Contains(relative, "/"+prefix) {
			return true
		}
	}
	return false
}

// moduleRoot 从 dir 往上找 go.mod,返回模块根目录和模块路径。
func moduleRoot(t *testing.T, dir string) (root, module string) {
	t.Helper()
	for {
		data, err := fs.ReadFile(os.DirFS(dir), "go.mod")
		if err == nil {
			for line := range strings.Lines(string(data)) {
				if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "module "); ok {
					return dir, strings.Trim(strings.TrimSpace(rest), "\"")
				}
			}
			t.Fatalf("%s 里没有 module 行", filepath.Join(dir, "go.mod"))
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("往上找不到 go.mod")
		}
		dir = parent
	}
}

// skipped 报告 go 命令是否跳过名为 name 的目录。
func skipped(name string) bool {
	return name == "testdata" || name == "vendor" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")
}

// goFiles 返回 dir 下所有的 .go 文件,跳过 go 命令也跳过的目录和本测试所在的目录 self。
func goFiles(t *testing.T, dir, self string) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		switch {
		case entry.IsDir() && path != dir && skipped(entry.Name()):
			return filepath.SkipDir
		case !entry.IsDir() && strings.HasSuffix(entry.Name(), ".go") && filepath.Dir(path) != self:
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("遍历 %s: %v", dir, err)
	}
	return files
}
