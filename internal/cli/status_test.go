package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/0xB1a60/runapp/internal/apps"
	"github.com/0xB1a60/runapp/internal/common"
)

func TestStatusErrorCode(t *testing.T) {
	app := newTestApp(t, "true")

	_, err := apps.Get("missing")
	require.Equal(t, "not_found", statusErrorCode(err))

	// an existing app whose config cannot be parsed was reported as not found
	require.NoError(t, os.WriteFile(filepath.Join(app.ConfigPath, common.FileConfig), []byte("{broken"), 0o600))
	_, err = apps.Get(app.Name)
	require.Error(t, err)
	require.Equal(t, "read_failed", statusErrorCode(err))
}
