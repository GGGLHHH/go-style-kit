// Package bad 每条规则至少违反一次。行尾的「want:」列出这一行必须报的 linter,tests/run.sh 逐条核对。
package bad

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand" // want: depguard
	"net/http"
	"os"
	"time"

	"example.com/violations/sub"
)

var counter = 0 // want: gochecknoglobals

func init() { counter = sub.Answer } // want: gochecknoinits

// Shape 是形状
type Shape int // 上一行 want: godot

// 形状。
const (
	Circle Shape = iota
	Square
)

// Area 返回面积。
func Area(s Shape) int {
	switch s { // want: exhaustive
	case Circle:
		return counter
	case 3:
		return 0
	}
	return 0
}

func Undocumented() {} // want: godoclint revive

// 这个函数做点事。
func helper() {} // 上一行 want: godoclint

// Roll 掷骰子。
func Roll() int { return rand.Intn(6) } // want: gosec

// Assert 断言。
func Assert(v any) int { return v.(int) } // want: errcheck forcetypeassert revive

// IsEOF 判断是不是读完了。
func IsEOF(err error) bool { return err == io.EOF } // want: errorlint

// Render 画出来。
func Render(dark bool) string { // want: revive
	if dark {
		return "dark"
	}
	return "light"
}

// Server 是服务。
type Server struct {
	ctx context.Context // want: containedctx
	Url string          // want: staticcheck revive
}

// Name 返回名字。
func (this *Server) Name() string { _ = this.ctx; return this.Url } // want: staticcheck revive

// Log 打日志。
func Log(ctx context.Context, user string) {
	slog.Info("user "+user, "userID", user) // want: sloglint
	_ = ctx
}

// Stamp 格式化时间。
func Stamp(t time.Time) string { return t.Format("2006-01-02T15:04:05Z07:00") } // want: usestdlibvars

// Shadow 变量遮蔽。
func Shadow() error {
	err := errors.New("a")
	if counter > 0 {
		err := errors.New("b") // want: govet
		_ = err
	}
	return err
}

// Reader 返回一个读取器。
func Reader() io.Reader { return os.Stdin } // want: ireturn

// Print 打印。
func Print() { fmt.Println("x") } // want: forbidigo

// Fetch 发请求。
func Fetch() { _, _ = http.Get("http://x") } //nolint // want: nolintlint

// Remove 删除文件。
func Remove() { os.Remove("x") } // want: errcheck revive
