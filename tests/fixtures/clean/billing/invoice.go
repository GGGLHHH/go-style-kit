// Package billing 管发票：开票、付款、作废。
package billing

import (
	"errors"
	"fmt"
	"time"
)

// Status 是发票的状态。
type Status int

// 发票的状态。
const (
	StatusOpen Status = iota + 1
	StatusPaid
	StatusVoid
)

// String 返回状态的名字。
func (s Status) String() string {
	switch s {
	case StatusOpen:
		return "open"
	case StatusPaid:
		return "paid"
	case StatusVoid:
		return "void"
	default:
		return fmt.Sprintf("Status(%d)", int(s))
	}
}

// ErrNotOpen 表示发票已经付过或作废了，不能再改。
var ErrNotOpen = errors.New("invoice is not open")

// Invoice 是一张发票。
type Invoice struct {
	ID       string
	Customer string
	Cents    int64
	Status   Status
	PaidAt   time.Time
}

// Pay 把发票标为已付。
func (inv *Invoice) Pay(now time.Time) error {
	if inv.Status != StatusOpen {
		return fmt.Errorf("pay invoice %q: %w", inv.ID, ErrNotOpen)
	}
	inv.Status = StatusPaid
	inv.PaidAt = now
	return nil
}
