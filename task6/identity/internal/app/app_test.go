package app

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Saperart/Systems-Engineering-Course/task6/identity/internal/config"
)

func TestRunRequiresDatabaseBeforeServing(t *testing.T) {
	err := Run(context.Background(), config.Config{RPCListen: "127.0.0.1:0"})
	require.ErrorContains(t, err, "DATABASE_URL")
}
