package billing

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestServicePay(t *testing.T) {
	tests := []struct {
		name   string
		status Status
		want   error
	}{
		{name: "open", status: StatusOpen},
		{name: "paid", status: StatusPaid, want: ErrNotOpen},
		{name: "void", status: StatusVoid, want: ErrNotOpen},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			repo := &MemoryRepository{}
			if err := repo.Save(ctx, &Invoice{ID: "a", Status: tt.status}); err != nil {
				t.Fatalf("Save() = %v", err)
			}
			s := NewService(repo)
			s.now = func() time.Time { return time.Unix(1, 0) }
			if err := s.Pay(ctx, "a"); !errors.Is(err, tt.want) {
				t.Errorf("Pay() = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestServicePayMissing(t *testing.T) {
	s := NewService(&MemoryRepository{})
	if err := s.Pay(t.Context(), "nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Pay(%q) = %v, want %v", "nope", err, ErrNotFound)
	}
}
