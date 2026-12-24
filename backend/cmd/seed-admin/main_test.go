package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidEmail(t *testing.T) {
	require.True(t, validEmail("admin@example.org"))
	for _, email := range []string{"", "Admin <admin@example.org>", "admin@example.org ", "bad"} {
		require.False(t, validEmail(email), email)
	}
}
