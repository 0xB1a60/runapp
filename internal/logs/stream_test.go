package logs

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/0xB1a60/runapp/internal/apps"
)

func testApp(t *testing.T) apps.App {
	dir := t.TempDir()
	return apps.App{
		Name:       "test-app",
		StdoutPath: filepath.Join(dir, "stdout.log"),
		StderrPath: filepath.Join(dir, "stderr.log"),
	}
}

func appendTo(t *testing.T, name string, data string) {
	t.Helper()
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	require.NoError(t, err)
	_, err = f.WriteString(data)
	require.NoError(t, err)
	require.NoError(t, f.Close())
}

// collect reads the stream until it is closed
func collect(t *testing.T, s *LogStream) (stdout []string, stderr []string) {
	t.Helper()
	timeout := time.After(10 * time.Second)
	for {
		select {
		case log, ok := <-s.Logs:
			if !ok {
				return stdout, stderr
			}
			if log.IsErr {
				stderr = append(stderr, log.Value)
			} else {
				stdout = append(stdout, log.Value)
			}
		case <-timeout:
			t.Fatal("stream was not closed")
		}
	}
}

func TestStream_FinishDeliversEverything(t *testing.T) {
	app := testApp(t)
	appendTo(t, app.StdoutPath, "")
	appendTo(t, app.StderrPath, "")

	s := Stream(t.Context(), app, AllLogs)

	// a burst written right before the app exits, ending with a line without newline
	var want []string
	var content strings.Builder
	for i := range 50000 {
		line := "line" + strconv.Itoa(i)
		want = append(want, line)
		content.WriteString(line + "\n")
	}
	appendTo(t, app.StdoutPath, content.String()+"partial")
	appendTo(t, app.StderrPath, "err1\nerr-partial")
	want = append(want, "partial")

	s.Finish()
	stdout, stderr := collect(t, s)

	require.Equal(t, want, stdout)
	require.Equal(t, []string{"err1", "err-partial"}, stderr)
}

func TestStream_OnlyRequestedType(t *testing.T) {
	app := testApp(t)
	appendTo(t, app.StdoutPath, "out\n")
	appendTo(t, app.StderrPath, "err\n")

	s := Stream(t.Context(), app, ErrLogs)
	s.Finish()
	stdout, stderr := collect(t, s)

	require.Empty(t, stdout)
	require.Equal(t, []string{"err"}, stderr)
}

func TestStream_FollowsFileCreatedAndReplacedLater(t *testing.T) {
	app := testApp(t)

	s := Stream(t.Context(), app, OutLogs)

	// the file does not exist yet when streaming starts (restart removes the logs)
	time.Sleep(2 * pollInterval)
	appendTo(t, app.StdoutPath, "first\n")
	time.Sleep(3 * pollInterval)

	// the file is replaced by a new one
	require.NoError(t, os.Remove(app.StdoutPath))
	appendTo(t, app.StdoutPath, "second\n")
	time.Sleep(3 * pollInterval)

	s.Finish()
	stdout, _ := collect(t, s)
	require.Equal(t, []string{"first", "second"}, stdout)
}

func TestStream_CancelClosesTheStream(t *testing.T) {
	app := testApp(t)
	ctx, cancel := context.WithCancel(t.Context())

	s := Stream(ctx, app, AllLogs)
	cancel()

	_, _ = collect(t, s)
}
