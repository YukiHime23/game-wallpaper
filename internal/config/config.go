package config

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultDBFileName = "yostar-gallery.db"
	DefaultWorkers    = 5
	DefaultQueueSize  = 100
	DefaultTimeout    = 30 * time.Second
)

const (
	envPath      = "YOSTAR_PATH"
	envDBPath    = "YOSTAR_DB_PATH"
	envWorkers   = "YOSTAR_WORKERS"
	envQueueSize = "YOSTAR_QUEUE_SIZE"
	envTimeout   = "YOSTAR_TIMEOUT"
)

type valueSource int

const (
	sourceDefault valueSource = iota
	sourceDotEnv
	sourceOSEnv
	sourceCLI
)

// Config holds runtime settings resolved from CLI flags, OS env, .env, and defaults.
type Config struct {
	OutputDir string
	DBPath    string
	Workers   int
	QueueSize int
	Timeout   time.Duration
	EnvFile   string
}

// Options customizes flag registration and default resolution for a specific command.
type Options struct {
	ExtraFlags    func(fs *flag.FlagSet)
	DefaultFolder func() string
}

// Load resolves configuration using the real OS environment, user home directory, and working directory.
func Load(appName string, args []string, defaultFolder string) (Config, error) {
	return LoadWithOptions(appName, args, defaultFolder, Options{})
}

// LoadWithOptions resolves configuration with command-specific flag and default options.
func LoadWithOptions(appName string, args []string, defaultFolder string, opts Options) (Config, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return Config{}, fmt.Errorf("resolve user home directory: %w", err)
	}
	cwd, err := os.Getwd()
	if err != nil {
		return Config{}, fmt.Errorf("resolve working directory: %w", err)
	}
	return LoadWithEnvOptions(appName, args, defaultFolder, os.Getenv, homeDir, cwd, opts)
}

// LoadWithEnv resolves configuration with precedence: CLI flag > OS env > .env > default.
func LoadWithEnv(
	appName string,
	args []string,
	defaultFolder string,
	getenv func(string) string,
	homeDir, cwd string,
) (Config, error) {
	return LoadWithEnvOptions(appName, args, defaultFolder, getenv, homeDir, cwd, Options{})
}

// LoadWithEnvOptions resolves configuration with command-specific options and injectable env/paths.
func LoadWithEnvOptions(
	appName string,
	args []string,
	defaultFolder string,
	getenv func(string) string,
	homeDir, cwd string,
	opts Options,
) (Config, error) {
	if getenv == nil {
		getenv = func(string) string { return "" }
	}

	fs := flag.NewFlagSet(appName, flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	pathFlag := fs.String("path", defaultFolder, "Output directory for downloaded wallpapers")
	dbFlag := fs.String("db", "", "Path to SQLite database file")
	workersFlag := fs.Int("workers", DefaultWorkers, "Number of concurrent download workers")
	queueFlag := fs.Int("queue", DefaultQueueSize, "Size of the download queue buffer")
	timeoutFlag := fs.Duration("timeout", DefaultTimeout, "HTTP request timeout")
	envFileFlag := fs.String("env-file", "", "Path to .env file")

	if opts.ExtraFlags != nil {
		opts.ExtraFlags(fs)
	}

	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}

	resolvedDefault := defaultFolder
	if opts.DefaultFolder != nil {
		if candidate := strings.TrimSpace(opts.DefaultFolder()); candidate != "" {
			resolvedDefault = candidate
		}
	}

	explicitFlags := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		explicitFlags[f.Name] = true
	})

	envVars, envFilePath, envDir, err := loadDotEnv(*envFileFlag, cwd)
	if err != nil {
		return Config{}, err
	}

	rawPath, pathSrc := pickString(explicitFlags["path"], *pathFlag, envPath, resolvedDefault, getenv, envVars)
	outputDir, err := resolveOutputDir(rawPath, pathSrc, homeDir, envDir)
	if err != nil {
		return Config{}, err
	}

	rawDB, dbSrc := pickString(explicitFlags["db"], *dbFlag, envDBPath, "", getenv, envVars)
	dbPath, err := resolveDBPath(rawDB, dbSrc, homeDir, cwd, envDir)
	if err != nil {
		return Config{}, err
	}

	workers, err := pickInt(explicitFlags["workers"], *workersFlag, envWorkers, DefaultWorkers, getenv, envVars)
	if err != nil {
		return Config{}, fmt.Errorf("invalid workers setting: %w", err)
	}

	queueSize, err := pickInt(explicitFlags["queue"], *queueFlag, envQueueSize, DefaultQueueSize, getenv, envVars)
	if err != nil {
		return Config{}, fmt.Errorf("invalid queue size setting: %w", err)
	}

	timeout, err := pickDuration(explicitFlags["timeout"], *timeoutFlag, envTimeout, DefaultTimeout, getenv, envVars)
	if err != nil {
		return Config{}, fmt.Errorf("invalid timeout setting: %w", err)
	}

	cfg := Config{
		OutputDir: outputDir,
		DBPath:    dbPath,
		Workers:   workers,
		QueueSize: queueSize,
		Timeout:   timeout,
		EnvFile:   envFilePath,
	}

	if err := validate(cfg); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func validate(cfg Config) error {
	if strings.TrimSpace(cfg.OutputDir) == "" {
		return errors.New("output path cannot be empty")
	}
	if strings.TrimSpace(cfg.DBPath) == "" {
		return errors.New("database path cannot be empty")
	}
	if cfg.Workers < 1 {
		return fmt.Errorf("workers must be >= 1, got %d", cfg.Workers)
	}
	if cfg.QueueSize < 1 {
		return fmt.Errorf("queue size must be >= 1, got %d", cfg.QueueSize)
	}
	if cfg.Timeout <= 0 {
		return fmt.Errorf("timeout must be > 0, got %s", cfg.Timeout)
	}
	return nil
}

func pickString(
	cliSet bool,
	cliVal, envKey, defVal string,
	getenv func(string) string,
	dotEnv map[string]string,
) (string, valueSource) {
	if cliSet {
		return cliVal, sourceCLI
	}
	if v := strings.TrimSpace(getenv(envKey)); v != "" {
		return v, sourceOSEnv
	}
	if v, ok := dotEnv[envKey]; ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v), sourceDotEnv
	}
	return defVal, sourceDefault
}

func pickInt(
	cliSet bool,
	cliVal int,
	envKey string,
	defVal int,
	getenv func(string) string,
	dotEnv map[string]string,
) (int, error) {
	if cliSet {
		return cliVal, nil
	}
	if v := strings.TrimSpace(getenv(envKey)); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return 0, fmt.Errorf("%s=%q: %w", envKey, v, err)
		}
		return n, nil
	}
	if v, ok := dotEnv[envKey]; ok && strings.TrimSpace(v) != "" {
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			return 0, fmt.Errorf("%s=%q in .env: %w", envKey, v, err)
		}
		return n, nil
	}
	return defVal, nil
}

func pickDuration(
	cliSet bool,
	cliVal time.Duration,
	envKey string,
	defVal time.Duration,
	getenv func(string) string,
	dotEnv map[string]string,
) (time.Duration, error) {
	if cliSet {
		return cliVal, nil
	}
	if v := strings.TrimSpace(getenv(envKey)); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return 0, fmt.Errorf("%s=%q: %w", envKey, v, err)
		}
		return d, nil
	}
	if v, ok := dotEnv[envKey]; ok && strings.TrimSpace(v) != "" {
		d, err := time.ParseDuration(strings.TrimSpace(v))
		if err != nil {
			return 0, fmt.Errorf("%s=%q in .env: %w", envKey, v, err)
		}
		return d, nil
	}
	return defVal, nil
}

func resolveOutputDir(raw string, src valueSource, homeDir, envDir string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("output path cannot be empty")
	}
	if filepath.IsAbs(raw) {
		return filepath.Clean(raw), nil
	}
	if src == sourceDotEnv && envDir != "" {
		return filepath.Clean(filepath.Join(envDir, raw)), nil
	}
	if homeDir == "" {
		return filepath.Clean(raw), nil
	}
	return filepath.Clean(filepath.Join(homeDir, raw)), nil
}

func resolveDBPath(raw string, src valueSource, homeDir, cwd, envDir string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		if homeDir == "" {
			return DefaultDBFileName, nil
		}
		return filepath.Clean(filepath.Join(homeDir, DefaultDBFileName)), nil
	}
	if raw == ":memory:" || strings.HasPrefix(raw, "file:") {
		return raw, nil
	}
	if filepath.IsAbs(raw) {
		return filepath.Clean(raw), nil
	}
	if src == sourceDotEnv && envDir != "" {
		return filepath.Clean(filepath.Join(envDir, raw)), nil
	}
	if cwd == "" {
		return filepath.Clean(raw), nil
	}
	return filepath.Clean(filepath.Join(cwd, raw)), nil
}

func loadDotEnv(explicitPath, cwd string) (map[string]string, string, string, error) {
	if explicitPath != "" {
		absPath := explicitPath
		if !filepath.IsAbs(absPath) && cwd != "" {
			absPath = filepath.Join(cwd, absPath)
		}
		absPath = filepath.Clean(absPath)
		info, err := os.Stat(absPath)
		if err != nil {
			return nil, "", "", fmt.Errorf("open env file %q: %w", explicitPath, err)
		}
		if info.IsDir() {
			return nil, "", "", fmt.Errorf("env file %q is a directory", explicitPath)
		}
		vars, err := parseDotEnvFile(absPath)
		if err != nil {
			return nil, "", "", err
		}
		return vars, absPath, filepath.Dir(absPath), nil
	}

	discovered := findDotEnv(cwd)
	if discovered == "" {
		return map[string]string{}, "", "", nil
	}
	vars, err := parseDotEnvFile(discovered)
	if err != nil {
		return nil, "", "", err
	}
	return vars, discovered, filepath.Dir(discovered), nil
}

func findDotEnv(startDir string) string {
	if startDir == "" {
		return ""
	}
	dir := filepath.Clean(startDir)
	for {
		candidate := filepath.Join(dir, ".env")
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func parseDotEnvFile(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open env file %q: %w", path, err)
	}
	defer f.Close()

	return parseDotEnvReader(f)
}

func parseDotEnvReader(r io.Reader) (map[string]string, error) {
	result := make(map[string]string)
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "export ") {
			line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
		}
		idx := strings.IndexByte(line, '=')
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		if len(val) >= 2 {
			if (val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'') {
				val = val[1 : len(val)-1]
			}
		}
		result[key] = val
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read env file: %w", err)
	}
	return result, nil
}
