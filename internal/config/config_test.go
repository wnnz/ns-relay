package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadZeroConfigDefaultsToSQLiteWithPersistentKey(t *testing.T) {
	tmp := t.TempDir()
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(origWD) })

	for _, k := range []string{"DATABASE_URL", "SQLITE_PATH", "SECRET_KEY", "COOKIE_SECURE", "DEV_IN_MEMORY_STORE", "OPEN_BROWSER"} {
		t.Setenv(k, "")
	}

	cfg1, err := Load()
	if err != nil {
		t.Fatalf("Load zero-config failed: %v", err)
	}
	if cfg1.StorageDriver != "sqlite" || !cfg1.AutoLocalMode || cfg1.CookieSecure {
		t.Fatalf("unexpected zero-config cfg: %+v", cfg1)
	}
	if len(cfg1.SecretKey) < 32 || cfg1.AutoSecretKeyPath == "" {
		t.Fatalf("expected persisted secret key, got len=%d path=%q", len(cfg1.SecretKey), cfg1.AutoSecretKeyPath)
	}

	cfg2, err := Load()
	if err != nil {
		t.Fatalf("second Load failed: %v", err)
	}
	if cfg2.SecretKey != cfg1.SecretKey {
		t.Fatalf("expected secret.key to persist across loads, got %q != %q", cfg2.SecretKey, cfg1.SecretKey)
	}
}

func TestLoadExplicitStorageBackendsAndDotEnv(t *testing.T) {
	tmp := t.TempDir()
	envPath := filepath.Join(tmp, ".env")
	if err := os.WriteFile(envPath, []byte("PORT=19090\nSQLITE_PATH="+filepath.Join(tmp, "custom.db")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("PORT", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("SQLITE_PATH", "")
	t.Setenv("SECRET_KEY", "")
	t.Setenv("DEV_IN_MEMORY_STORE", "")
	t.Setenv("COOKIE_SECURE", "")

	// Ensure OS env unset before loadDotEnvFile check
	_ = os.Unsetenv("PORT")
	_ = os.Unsetenv("SQLITE_PATH")
	if err := loadDotEnvFile(envPath); err != nil {
		t.Fatalf("loadDotEnvFile failed: %v", err)
	}
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load sqlite from .env failed: %v", err)
	}
	if cfg.Port != "19090" || cfg.StorageDriver != "sqlite" || cfg.AutoLocalMode {
		t.Fatalf("unexpected .env sqlite cfg: %+v", cfg)
	}

	t.Setenv("SQLITE_PATH", "")
	t.Setenv("DATABASE_URL", "postgres://user:pass@127.0.0.1:5432/nsrelay")
	t.Setenv("SECRET_KEY", "")
	if _, err := Load(); err == nil {
		t.Fatal("expected postgres without SECRET_KEY to fail")
	}

	t.Setenv("SECRET_KEY", "0123456789abcdef0123456789abcdef")
	pgCfg, err := Load()
	if err != nil {
		t.Fatalf("Load postgres failed: %v", err)
	}
	if pgCfg.StorageDriver != "postgres" || !pgCfg.CookieSecure {
		t.Fatalf("unexpected postgres cfg: %+v", pgCfg)
	}

	if got, ok := parseSQLiteDatabaseURL("sqlite:///C:/nsrelay/data.db"); !ok || filepath.ToSlash(got) != "C:/nsrelay/data.db" {
		t.Fatalf("unexpected sqlite:/// parse: got=%q ok=%v", got, ok)
	}
}
