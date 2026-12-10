// Package assert 是假的断言库:只为让 depguard 有东西可拦,不联网。
package assert

// Equal 什么都不做。
func Equal(_ any, _, _ any) {}
