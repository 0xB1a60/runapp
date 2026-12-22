package util

import (
	"bytes"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWriteFile_ReadersNeverSeePartialContent(t *testing.T) {
	name := filepath.Join(t.TempDir(), "config.json")

	a := bytes.Repeat([]byte("a"), 256*1024)
	b := bytes.Repeat([]byte("b"), 256*1024)
	require.NoError(t, WriteFile(name, a))

	var stop atomic.Bool
	var wg sync.WaitGroup
	wg.Go(func() {
		defer stop.Store(true)
		for i := range 200 {
			data := a
			if i%2 == 0 {
				data = b
			}
			if err := WriteFile(name, data); err != nil {
				t.Error(err)
				return
			}
		}
	})

	for !stop.Load() {
		got, err := os.ReadFile(name)
		require.NoError(t, err)
		if !bytes.Equal(got, a) && !bytes.Equal(got, b) {
			t.Fatalf("read partial content of %d bytes", len(got))
		}
	}
	wg.Wait()

	entries, err := os.ReadDir(filepath.Dir(name))
	require.NoError(t, err)
	require.Len(t, entries, 1, "temporary files must not be left behind")
}

func TestResolvePath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	tests := map[string]string{
		"~":            home,
		"~/":           home,
		"~/a/b":        filepath.Join(home, "a", "b"),
		"~other/a":     "~other/a",
		"/abs/./path/": "/abs/path",
		"rel/../file":  "file",
		"/tmp/~/file":  "/tmp/~/file",
	}
	for in, want := range tests {
		got, err := ResolvePath(in)
		require.NoError(t, err)
		require.Equal(t, want, got, in)
	}
}
