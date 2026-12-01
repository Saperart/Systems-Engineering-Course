package database

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMissingDSN(t *testing.T) {
	db, err := Open(context.Background(), "")
	require.Error(t, err)
	require.Nil(t, db)
}
