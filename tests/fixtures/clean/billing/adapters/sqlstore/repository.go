// Package sqlstore 用 database/sql 存发票。
package sqlstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"example.com/clean/billing"
)

// Repository 用 SQL 数据库存发票。
type Repository struct {
	db *sql.DB
}

// New 返回用 db 存取的 Repository。
func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// Invoice 实现 billing.Repository。
func (r *Repository) Invoice(ctx context.Context, id string) (*billing.Invoice, error) {
	const query = "SELECT id, customer, cents, status, paid_at FROM invoices WHERE id = $1"
	var (
		inv    billing.Invoice
		status int
		paidAt sql.NullTime
	)
	err := r.db.QueryRowContext(ctx, query, id).Scan(&inv.ID, &inv.Customer, &inv.Cents, &status, &paidAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, billing.ErrNotFound
	}
	if err != nil {
		// 用 %v：调用方不该认识 database/sql 的错误。
		return nil, fmt.Errorf("query invoice %q: %v", id, err)
	}
	inv.Status = billing.Status(status)
	inv.PaidAt = paidAt.Time
	return &inv, nil
}

// Save 实现 billing.Repository。
func (r *Repository) Save(ctx context.Context, inv *billing.Invoice) error {
	const query = `INSERT INTO invoices (id, customer, cents, status, paid_at) VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (id) DO UPDATE SET customer = $2, cents = $3, status = $4, paid_at = $5`
	paidAt := sql.NullTime{Time: inv.PaidAt, Valid: !inv.PaidAt.IsZero()}
	if _, err := r.db.ExecContext(ctx, query, inv.ID, inv.Customer, inv.Cents, int(inv.Status), paidAt); err != nil {
		return fmt.Errorf("save invoice %q: %v", inv.ID, err)
	}
	return nil
}

// Paid 返回 since 之后付清的发票 ID。
func (r *Repository) Paid(ctx context.Context, since time.Time) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id FROM invoices WHERE paid_at >= $1 ORDER BY id", since)
	if err != nil {
		return nil, fmt.Errorf("query paid invoices: %v", err)
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan paid invoice: %v", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("query paid invoices: %v", err)
	}
	return ids, nil
}
