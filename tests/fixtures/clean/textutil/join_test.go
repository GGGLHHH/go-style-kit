package textutil

import (
	"fmt"
	"testing"
)

func TestWrap(t *testing.T) {
	tests := []struct {
		text string
		opts Options
		want string
	}{
		{text: "", want: ""},
		{text: "a b", opts: Options{Width: 1}, want: "a\nb"},
		{text: "a b", opts: Options{Indent: "> "}, want: "> a b"},
	}
	for _, tt := range tests {
		if got := Wrap(tt.text, tt.opts); got != tt.want {
			t.Errorf("Wrap(%q, %+v) = %q, want %q", tt.text, tt.opts, got, tt.want)
		}
	}
}

func ExampleWrap() {
	fmt.Println(Wrap("hello world", Options{Width: 5}))
	// Output:
	// hello
	// world
}
