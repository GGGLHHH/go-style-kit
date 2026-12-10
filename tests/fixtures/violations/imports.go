package bad

import (
	"example.com/violations/sub" // want: gci gofumpt
	"strconv"
)

// Answer 返回答案。
func Answer() string { return strconv.Itoa(sub.Answer) }
