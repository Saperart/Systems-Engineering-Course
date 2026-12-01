package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	t.Setenv("DATABASE_URL", "test DSN")
	t.Setenv("RPC_LISTEN", "")
	require.Equal(t, Config{
		DatabaseURL: "test DSN",
		RPCListen:   "127.0.0.1:50051",
	}, Load())
	t.Setenv("RPC_LISTEN", "127.0.0.1:0")
	require.Equal(t, "127.0.0.1:0", Load().RPCListen)
}
