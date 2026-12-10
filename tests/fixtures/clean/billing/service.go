package billing

import (
	"context"
	"fmt"
	"time"
)

// Service 是发票的用例。
type Service struct {
	repo Repository
	now  func() time.Time
}

// NewService 返回用 repo 存发票的 Service。
func NewService(repo Repository) *Service {
	return &Service{repo: repo, now: time.Now}
}

// Pay 付清 id 对应的发票。
func (s *Service) Pay(ctx context.Context, id string) error {
	inv, err := s.repo.Invoice(ctx, id)
	if err != nil {
		return fmt.Errorf("pay %q: %w", id, err)
	}
	if err := inv.Pay(s.now()); err != nil {
		return err
	}
	if err := s.repo.Save(ctx, inv); err != nil {
		return fmt.Errorf("pay %q: %w", id, err)
	}
	return nil
}

// Total 返回 ids 对应发票的金额合计（分）。
func (s *Service) Total(ctx context.Context, ids []string) (total int64, err error) {
	for _, id := range ids {
		inv, err := s.repo.Invoice(ctx, id)
		if err != nil {
			return 0, fmt.Errorf("total: %w", err)
		}
		total += inv.Cents
	}
	return total, nil
}
