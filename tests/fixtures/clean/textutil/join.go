// Package textutil 是文本小工具。
package textutil

import (
	"fmt"
	"strings"
	"sync"
	"unicode"
)

// Options 是 Wrap 的选项。零值表示用默认值。
type Options struct {
	// Width 是每行最多的字符数，0 表示 80。
	Width int
	// Indent 加在每行开头。
	Indent string
}

const defaultWidth = 80

// Wrap 按 opts 折行。
func Wrap(text string, opts Options) string {
	width := opts.Width
	if width == 0 {
		width = defaultWidth
	}
	var b strings.Builder
	line := 0
	for word := range strings.FieldsSeq(text) {
		if line > 0 && line+len(word)+1 > width {
			b.WriteString("\n")
			line = 0
		}
		if line == 0 {
			b.WriteString(opts.Indent)
		} else {
			b.WriteString(" ")
			line++
		}
		b.WriteString(word)
		line += len(word)
	}
	return b.String()
}

// Map 对 items 的每个元素调用 fn。
func Map[T, U any](items []T, fn func(T) U) []U {
	out := make([]U, 0, len(items))
	for _, item := range items {
		out = append(out, fn(item))
	}
	return out
}

// CountUpper 并发数出每个字符串里的大写字母数。
func CountUpper(texts []string) []int {
	counts := make([]int, len(texts))
	var wg sync.WaitGroup
	for i, text := range texts {
		wg.Go(func() {
			for _, r := range text {
				if unicode.IsUpper(r) {
					counts[i]++
				}
			}
		})
	}
	wg.Wait()
	return counts
}

// Describe 描述 v 的类型。
func Describe(v any) string {
	switch v := v.(type) {
	case nil:
		return "nil"
	case string:
		return fmt.Sprintf("string %q", v)
	case fmt.Stringer:
		return "stringer " + v.String()
	default:
		return fmt.Sprintf("%T", v)
	}
}
