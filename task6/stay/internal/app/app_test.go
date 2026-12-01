package app

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMissingDatabaseStopsBeforeListening(t *testing.T) {
	err := Run(context.Background(), Config{})
	require.EqualError(t, err, "DATABASE_URL is required")
}

func TestDefaultLoopbackAddresses(t *testing.T) {
	t.Setenv("HTTP_LISTEN", "")
	t.Setenv("IDENTITY_ADDR", "")
	require.Equal(t, "127.0.0.1:8080", FromEnv().HTTPListen)
	require.Equal(t, "127.0.0.1:50051", FromEnv().IdentityAddr)
}
