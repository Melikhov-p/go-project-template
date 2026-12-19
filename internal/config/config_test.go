package config_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/Melikhov-p/go-project-template/internal/config"
)

func TestLoad_Defaults(t *testing.T) {
	t.Setenv("CONFIG_PATH", "")

	cfg, err := config.Load()

	require.NoError(t, err)
	require.Equal(t, "0.0.0.0:8080", cfg.HTTP.Address())
	require.Equal(t, 5*time.Second, cfg.HTTP.ShutdownTimeout)
	require.Equal(t, "info", cfg.Logger.Level)
}

func TestLoad_FileAndEnvOverride(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte("http:\n  port: \"9000\"\nlogger:\n  level: debug\n"), 0o600))

	t.Setenv("CONFIG_PATH", path)
	t.Setenv("LOG_LEVEL", "error")

	cfg, err := config.Load()

	require.NoError(t, err)
	require.Equal(t, "9000", cfg.HTTP.Port)
	require.Equal(t, "error", cfg.Logger.Level, "env перекрывает yaml")
}

func TestLoad_MissingFile(t *testing.T) {
	t.Setenv("CONFIG_PATH", filepath.Join(t.TempDir(), "nope.yaml"))

	_, err := config.Load()

	require.Error(t, err)
}
