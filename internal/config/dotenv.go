package config

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// loadLocalDotEnv loads KEY=VALUE pairs from .env beside the executable or cwd
// without overwriting already-defined OS environment variables.
func loadLocalDotEnv() {
	seen := map[string]struct{}{}
	candidates := make([]string, 0, 2)
	if base := executableBaseDir(); base != "" {
		candidates = append(candidates, filepath.Join(base, ".env"))
	}
	if cwd, err := os.Getwd(); err == nil && cwd != "" {
		candidates = append(candidates, filepath.Join(cwd, ".env"))
	}
	for _, path := range candidates {
		abs, err := filepath.Abs(path)
		if err != nil {
			abs = path
		}
		if _, dup := seen[abs]; dup {
			continue
		}
		seen[abs] = struct{}{}
		_ = loadDotEnvFile(abs)
	}
}

func loadDotEnvFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		line = strings.TrimPrefix(line, "\uFEFF")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		idx := strings.IndexByte(line, '=')
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		if key == "" {
			continue
		}
		if len(val) >= 2 && ((val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'')) {
			val = val[1 : len(val)-1]
		}
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, val)
		}
	}
	return scanner.Err()
}

// executableBaseDir returns the compiled binary's directory, or "" if running via `go run` (go-build temp dir).
func executableBaseDir() string {
	exe, err := os.Executable()
	if err != nil || exe == "" {
		return ""
	}
	dir := filepath.Clean(filepath.Dir(exe))
	lowerDir := strings.ToLower(dir)
	tempDir := strings.ToLower(filepath.Clean(os.TempDir()))
	if tempDir != "" && strings.HasPrefix(lowerDir, tempDir) && strings.Contains(lowerDir, "go-build") {
		return ""
	}
	return dir
}

func defaultDataDir() string {
	if base := executableBaseDir(); base != "" {
		return filepath.Join(base, "data")
	}
	return "data"
}

// loadOrCreateSecretKey persists an auto-generated 32-byte key beside the SQLite file
// so encrypted cookies and API keys remain readable across restarts.
func loadOrCreateSecretKey(dbPath string) (string, string, error) {
	dir := filepath.Dir(dbPath)
	if dbPath == ":memory:" || strings.HasPrefix(dbPath, "file:") || dir == "" || dir == "." {
		dir = defaultDataDir()
	}
	keyPath := filepath.Join(dir, "secret.key")
	if raw, err := os.ReadFile(keyPath); err == nil {
		if existing := strings.TrimSpace(string(raw)); len(existing) >= 16 {
			return existing, keyPath, nil
		}
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", "", fmt.Errorf("create data directory for secret.key: %w", err)
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", fmt.Errorf("generate secret key: %w", err)
	}
	key := hex.EncodeToString(buf)
	if err := os.WriteFile(keyPath, []byte(key+"\n"), 0o600); err != nil {
		return "", "", fmt.Errorf("persist secret.key: %w", err)
	}
	return key, keyPath, nil
}
