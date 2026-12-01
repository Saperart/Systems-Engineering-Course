package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEnv(t *testing.T) {
	t.Setenv("KEYS_CONFIG_TEST", "")
	require.Equal(t, "default", Env("KEYS_CONFIG_TEST", "default"))
	t.Setenv("KEYS_CONFIG_TEST", "custom")
	require.Equal(t, "custom", Env("KEYS_CONFIG_TEST", "default"))
}
