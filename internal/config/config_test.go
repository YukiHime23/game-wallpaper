package config

import (
	"flag"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadWithEnv_Defaults(t *testing.T) {
	home := filepath.Join(t.TempDir(), "home")
	cwd := filepath.Join(t.TempDir(), "work")
	require.NoError(t, os.MkdirAll(cwd, 0o755))

	cfg, err := LoadWithEnv("azurlane", nil, "AzurLane_Wallpaper", nil, home, cwd)
	require.NoError(t, err)

	assert.Equal(t, filepath.Join(home, "AzurLane_Wallpaper"), cfg.OutputDir)
	assert.Equal(t, filepath.Join(home, DefaultDBFileName), cfg.DBPath)
	assert.Equal(t, DefaultWorkers, cfg.Workers)
	assert.Equal(t, DefaultQueueSize, cfg.QueueSize)
	assert.Equal(t, DefaultTimeout, cfg.Timeout)
	assert.Empty(t, cfg.EnvFile)
}

func TestLoadWithEnv_Precedence(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	cwd := filepath.Join(root, "repo", "sub")
	require.NoError(t, os.MkdirAll(cwd, 0o755))

	envContent := `
# comment
YOSTAR_PATH=env_wallpapers
YOSTAR_DB_PATH=env.db
export YOSTAR_WORKERS=3
YOSTAR_QUEUE_SIZE="50"
YOSTAR_TIMEOUT='15s'
`
	envPath := filepath.Join(root, "repo", ".env")
	require.NoError(t, os.WriteFile(envPath, []byte(envContent), 0o600))

	osEnv := map[string]string{
		"YOSTAR_WORKERS":    "8",
		"YOSTAR_QUEUE_SIZE": "200",
	}
	getenv := func(k string) string { return osEnv[k] }

	// CLI overrides OS env and .env; OS env overrides .env; .env overrides default.
	args := []string{"--workers=12", "--timeout=45s"}
	cfg, err := LoadWithEnv("azurlane", args, "AzurLane_Wallpaper", getenv, home, cwd)
	require.NoError(t, err)

	assert.Equal(t, envPath, cfg.EnvFile)
	assert.Equal(t, filepath.Join(root, "repo", "env_wallpapers"), cfg.OutputDir)
	assert.Equal(t, filepath.Join(root, "repo", "env.db"), cfg.DBPath)
	assert.Equal(t, 12, cfg.Workers)
	assert.Equal(t, 200, cfg.QueueSize)
	assert.Equal(t, 45*time.Second, cfg.Timeout)
}

func TestLoadWithEnv_PathResolutionRules(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	cwd := filepath.Join(root, "cwd")
	absOut := filepath.Join(root, "abs_out")
	absDB := filepath.Join(root, "abs.db")
	require.NoError(t, os.MkdirAll(cwd, 0o755))

	// Relative CLI --path joins $HOME; relative CLI --db joins cwd.
	cfg, err := LoadWithEnv("arknights", []string{"--path=MyWalls", "--db=local.db"}, "Arknight_Wallpaper", nil, home, cwd)
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(home, "MyWalls"), cfg.OutputDir)
	assert.Equal(t, filepath.Join(cwd, "local.db"), cfg.DBPath)

	// Absolute paths stay untouched.
	cfgAbs, err := LoadWithEnv("arknights", []string{"--path=" + absOut, "--db=" + absDB}, "Arknight_Wallpaper", nil, home, cwd)
	require.NoError(t, err)
	assert.Equal(t, absOut, cfgAbs.OutputDir)
	assert.Equal(t, absDB, cfgAbs.DBPath)

	// :memory: DB path stays untouched.
	cfgMem, err := LoadWithEnv("arknights", []string{"--db=:memory:"}, "Arknight_Wallpaper", nil, home, cwd)
	require.NoError(t, err)
	assert.Equal(t, ":memory:", cfgMem.DBPath)
}

func TestLoadWithEnv_ExplicitEnvFileAndErrors(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	cwd := filepath.Join(root, "cwd")
	require.NoError(t, os.MkdirAll(cwd, 0o755))

	customEnv := filepath.Join(root, "custom.env")
	require.NoError(t, os.WriteFile(customEnv, []byte("YOSTAR_PATH=custom_dir\n"), 0o600))

	cfg, err := LoadWithEnv("mahjongsoul", []string{"--env-file=" + customEnv}, "MahjongSoul_Wallpaper", nil, home, cwd)
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(root, "custom_dir"), cfg.OutputDir)

	_, err = LoadWithEnv("mahjongsoul", []string{"--env-file=" + filepath.Join(root, "missing.env")}, "MahjongSoul_Wallpaper", nil, home, cwd)
	require.Error(t, err)

	_, err = LoadWithEnv("mahjongsoul", []string{"--workers=0"}, "MahjongSoul_Wallpaper", nil, home, cwd)
	require.Error(t, err)

	_, err = LoadWithEnv("mahjongsoul", []string{"--queue=0"}, "MahjongSoul_Wallpaper", nil, home, cwd)
	require.Error(t, err)

	_, err = LoadWithEnv("mahjongsoul", []string{"--timeout=-1s"}, "MahjongSoul_Wallpaper", nil, home, cwd)
	require.Error(t, err)

	_, err = LoadWithEnv("mahjongsoul", []string{"--help"}, "MahjongSoul_Wallpaper", nil, home, cwd)
	assert.ErrorIs(t, err, flag.ErrHelp)
}

func TestLoadWithEnvOptions_ExtraFlagsAndDynamicDefault(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	cwd := filepath.Join(root, "cwd")
	require.NoError(t, os.MkdirAll(cwd, 0o755))

	var comic bool
	opts := Options{
		ExtraFlags: func(fs *flag.FlagSet) {
			fs.BoolVar(&comic, "comic", false, "Download comics")
		},
		DefaultFolder: func() string {
			if comic {
				return "AzurLane_Comic"
			}
			return "AzurLane_Wallpaper"
		},
	}

	// With --comic and no --path, default switches to AzurLane_Comic.
	cfg, err := LoadWithEnvOptions("azurlane", []string{"--comic"}, "AzurLane_Wallpaper", nil, home, cwd, opts)
	require.NoError(t, err)
	assert.True(t, comic)
	assert.Equal(t, filepath.Join(home, "AzurLane_Comic"), cfg.OutputDir)

	// Explicit --path overrides dynamic default even when --comic is set.
	comic = false
	cfgOverride, err := LoadWithEnvOptions("azurlane", []string{"--comic", "--path=CustomComic"}, "AzurLane_Wallpaper", nil, home, cwd, opts)
	require.NoError(t, err)
	assert.True(t, comic)
	assert.Equal(t, filepath.Join(home, "CustomComic"), cfgOverride.OutputDir)
}
