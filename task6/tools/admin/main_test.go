package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProvisionRejectsMalformedEmail(t *testing.T) {
	t.Setenv("REP_EMAIL", "missing-domain")
	t.Setenv("REP_PASSWORD", "only-for-test-operator")
	require.Error(t, provision(nil))
}
