//go:build linux
// +build linux

package runcexecutor

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/moby/buildkit/executor"
	"github.com/stretchr/testify/require"
)

func TestRuncRunInvalidContainerID(t *testing.T) {
	t.Parallel()

	tmpdir := t.TempDir()
	w := &runcExecutor{
		root:    filepath.Join(tmpdir, "executor"),
		running: make(map[string]chan error),
	}

	for _, id := range []string{"..", "../escape", "foo/../../escape", "foo-bar"} {
		_, err := w.Run(context.TODO(), id, executor.Mount{}, nil, executor.ProcessInfo{}, nil)
		require.ErrorContains(t, err, "invalid container id")
	}
	require.NoDirExists(t, filepath.Join(tmpdir, "escape"))
}
