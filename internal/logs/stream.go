package logs

import (
	"bufio"
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/0xB1a60/runapp/internal/apps"
	"github.com/0xB1a60/runapp/internal/util"
)

// pollInterval is how often the log files are checked for new content
const pollInterval = 100 * time.Millisecond

type Log struct {
	Value string
	IsErr bool
}

// LogStream follows the log files of an app
type LogStream struct {
	// Logs receives the log lines, it is closed once streaming ended
	Logs <-chan Log

	finish     chan struct{}
	finishOnce sync.Once
}

// Finish ends the stream once everything written to the log files so far (including a last line
// without a trailing newline) has been sent; use it when the app has exited
func (s *LogStream) Finish() {
	s.finishOnce.Do(func() {
		close(s.finish)
	})
}

// Stream follows the given app's stdout and/or stderr log files until ctx is cancelled or Finish is called.
// The files do not need to exist yet, and are reopened when they are replaced or truncated.
func Stream(ctx context.Context, app apps.App, logType LogType) *LogStream {
	ch := make(chan Log, 100)
	s := &LogStream{Logs: ch, finish: make(chan struct{})}

	var wg sync.WaitGroup
	if logType == OutLogs || logType == AllLogs {
		wg.Go(func() {
			follow(ctx, app.StdoutPath, false, ch, s.finish)
		})
	}
	if logType == ErrLogs || logType == AllLogs {
		wg.Go(func() {
			follow(ctx, app.StderrPath, true, ch, s.finish)
		})
	}

	go func() {
		wg.Wait()
		close(ch)
	}()
	return s
}

// follow sends the lines of the file at path to out until ctx is cancelled or, once finish is
// closed, until the end of the file is reached
func follow(ctx context.Context, path string, isErr bool, out chan<- Log, finish <-chan struct{}) {
	var file *os.File
	var reader *bufio.Reader
	var offset int64
	var partial strings.Builder

	closeFile := func() {
		if file != nil {
			if err := file.Close(); err != nil {
				util.DebugLog("failed to close %s: %v", path, err)
			}
			file = nil
		}
	}
	defer closeFile()

	send := func(value string) bool {
		select {
		case out <- Log{Value: value, IsErr: isErr}:
			return true
		case <-ctx.Done():
			return false
		}
	}
	flushPartial := func() bool {
		if partial.Len() == 0 {
			return true
		}
		value := partial.String()
		partial.Reset()
		return send(value)
	}

	finishing := false
	for {
		if file == nil {
			if f, err := os.Open(path); err == nil {
				file, reader, offset = f, bufio.NewReader(f), 0
			} else if !os.IsNotExist(err) {
				util.DebugLog("failed to open %s: %v", path, err)
			}
		}

		if file != nil {
			for {
				line, err := reader.ReadString('\n')
				offset += int64(len(line))
				if err == nil {
					partial.WriteString(strings.TrimSuffix(line, "\n"))
					if !flushPartial() {
						return
					}
					continue
				}

				partial.WriteString(line)
				// a very long line without a newline is sent in parts
				if partial.Len() >= maxBufferCapacity && !flushPartial() {
					return
				}
				if !errors.Is(err, io.EOF) {
					util.DebugLog("failed to read %s: %v", path, err)
				}
				break
			}

			if replaced(file, path, offset) {
				// the file was recreated (e.g. the app was restarted): continue with the new one
				if !flushPartial() {
					return
				}
				closeFile()
				continue
			}
		}

		if finishing {
			flushPartial()
			return
		}

		select {
		case <-ctx.Done():
			return
		case <-finish:
			finishing = true // read once more, up to the end of the file
		case <-time.After(pollInterval):
		}
	}
}

// replaced reports whether the file at path is no longer the opened one or was truncated
func replaced(file *os.File, path string, offset int64) bool {
	current, err := os.Stat(path)
	if err != nil {
		return false // removed: keep the opened file until a new one appears
	}
	opened, err := file.Stat()
	if err != nil {
		return true
	}
	return !os.SameFile(current, opened) || current.Size() < offset
}
