package main

import (
	"cmp"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestVersionEndpoint(t *testing.T) {
	image := cmp.Or(os.Getenv("TEST_IMAGE"), "esphome:local")
	c, err := testcontainers.Run(t.Context(), image,
		testcontainers.WithExposedPorts("6052/tcp"),
		testcontainers.WithWaitStrategy(wait.ForHTTP("/version").WithPort("6052/tcp")),
	)
	testcontainers.CleanupContainer(t, c)
	require.NoError(t, err)
}
