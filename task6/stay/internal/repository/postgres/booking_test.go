package postgres

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMoneyFormatting(t *testing.T) {
	require.Equal(t, "100.01", rub(10001))
	require.Equal(t, "0.09", rub(9))
}
