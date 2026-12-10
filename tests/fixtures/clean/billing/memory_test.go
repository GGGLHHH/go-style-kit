package billing_test

import (
	"testing"

	"example.com/clean/billing"
	"example.com/clean/billing/billingtest"
)

func TestMemoryRepository(t *testing.T) {
	billingtest.RunRepositoryContract(t, func(*testing.T) billing.Repository {
		return &billing.MemoryRepository{}
	})
}
