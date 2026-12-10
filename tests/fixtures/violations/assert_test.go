package bad

import (
	"testing"

	"github.com/stretchr/testify/assert" // want: depguard
)

func TestSum(t *testing.T) {
	assert.Equal(t, "42", Sum(0, 0))
}
