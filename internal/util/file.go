package util

import (
	"os"
	"path/filepath"
	"strings"
)

func FileExists(value string) bool {
	path, err := ResolvePath(value)
	if err != nil {
		return false
	}

	_, err = os.Stat(path)
	if err == nil {
		return true // file exists
	}
	if os.IsNotExist(err) {
		return false // file does not exist
	}
	// some other error, maybe permission issue
	return false
}

// WriteFile atomically replaces the file: the data is written to a temporary file in the
// same directory which is then renamed over the target, so concurrent readers see either
// the old or the new content, never a truncated file
func WriteFile(name string, data []byte) (err error) {
	f, err := os.CreateTemp(filepath.Dir(name), "."+filepath.Base(name)+".tmp-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = f.Close()
			_ = os.Remove(f.Name())
		}
	}()

	if _, err = f.Write(data); err != nil {
		return err
	}

	if err = f.Sync(); err != nil {
		return err
	}

	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), name)
}

// ResolvePath resolves a path, expanding the home directory if it is "~" or starts with "~/"
// ("~user" paths are left alone, they refer to another user's home directory)
func ResolvePath(path string) (string, error) {
	if path == "~" || strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		path = filepath.Join(home, path[1:])
	}
	return filepath.Clean(path), nil
}
