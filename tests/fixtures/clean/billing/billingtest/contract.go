// Package billingtest 提供 billing.Repository 的契约测试。
package billingtest

import (
	"errors"
	"testing"

	"example.com/clean/billing"
)

// RunRepositoryContract 对 newRepo 造出来的实现跑同一套测试。
func RunRepositoryContract(t *testing.T, newRepo func(t *testing.T) billing.Repository) {
	t.Helper()
	t.Run("missing", func(t *testing.T) {
		repo := newRepo(t)
		if _, err := repo.Invoice(t.Context(), "missing"); !errors.Is(err, billing.ErrNotFound) {
			t.Errorf("Invoice(%q) error = %v, want %v", "missing", err, billing.ErrNotFound)
		}
	})
	t.Run("save then load", func(t *testing.T) {
		repo := newRepo(t)
		want := billing.Invoice{ID: "a", Customer: "c", Cents: 100, Status: billing.StatusOpen}
		if err := repo.Save(t.Context(), &want); err != nil {
			t.Fatalf("Save() error = %v", err)
		}
		got, err := repo.Invoice(t.Context(), "a")
		if err != nil {
			t.Fatalf("Invoice(%q) error = %v", "a", err)
		}
		if *got != want {
			t.Errorf("Invoice(%q) = %+v, want %+v", "a", *got, want)
		}
	})
}
