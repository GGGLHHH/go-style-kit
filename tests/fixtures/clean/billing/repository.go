package billing

import (
	"context"
	"errors"
)

// ErrNotFound 表示没有这张发票。
var ErrNotFound = errors.New("invoice not found")

// Repository 存取发票。
type Repository interface {
	// Invoice 按 ID 取发票，没有时返回 ErrNotFound。
	Invoice(ctx context.Context, id string) (*Invoice, error)
	// Save 保存发票，已有的覆盖。
	Save(ctx context.Context, inv *Invoice) error
}
