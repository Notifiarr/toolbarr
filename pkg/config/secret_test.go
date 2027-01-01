package config

import (
	"encoding/gob"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Notifiarr/toolbarr/pkg/mnd"
	"github.com/Notifiarr/toolbarr/pkg/starrs"
	"golift.io/starr"
)

func TestWriteWithoutPasswordKeepsSecretsPlain(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "toolbarr.conf")
	cfg := newTestConfig(t, path)
	writeRadarrSecrets(t, cfg, "plain-password")

	if cfg.LockState().HasPassword {
		t.Fatal("expected no password after a plain write")
	}

	got := readConfigFile(t, path).Instances[starr.Radarr.String()][0]
	if got.Key != "plain-api-key" || got.Pass != "plain-password" {
		t.Fatalf("secrets were not stored in plaintext: %+v", got)
	}

	assertMode0600(t, path)

	cfg, err := Get(&Input{File: path, Name: "toolbarr"})
	if err != nil {
		t.Fatal(err)
	}

	if cfg.LockState().NeedsUnlock || cfg.LockState().NeedsSetup {
		t.Fatalf("plain config asked for a password: %+v", cfg.LockState())
	}

	assertRadarrSecrets(t, cfg)
}

func TestPasswordBeforeFirstSecretRequiresUnlock(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "toolbarr.conf")
	cfg := newTestConfig(t, path)

	if err := cfg.SetPassword("correct-horse"); err != nil {
		t.Fatal(err)
	}

	cfg, err := Get(&Input{File: path, Name: "toolbarr"})
	if err != nil {
		t.Fatal(err)
	}

	if !cfg.LockState().NeedsUnlock || !cfg.LockState().HasPassword {
		t.Fatalf("password-only config did not lock: %+v", cfg.LockState())
	}

	if err = cfg.Unlock("correct-horse"); err != nil {
		t.Fatal(err)
	}

	writeRadarrSecrets(t, cfg, "plain-password")
	assertEncryptedFile(t, path)
}

func TestPrefixedInstancePasswordStillEncrypts(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "toolbarr.conf")
	cfg := newTestConfig(t, path)
	writeRadarrSecrets(t, cfg, secretPrefix+"not-base64")

	if err := cfg.SetPassword("correct-horse"); err != nil {
		t.Fatal(err)
	}

	stored := readConfigFile(t, path).Instances[starr.Radarr.String()][0]
	if stored.Pass == secretPrefix+"not-base64" {
		t.Fatal("prefixed instance password was stored without encryption")
	}

	cfg, err := Get(&Input{File: path, Name: "toolbarr"})
	if err != nil {
		t.Fatal(err)
	}

	if err = cfg.Unlock("correct-horse"); err != nil {
		t.Fatal(err)
	}

	if cfg.Settings().Instances[starr.Radarr.String()][0].Pass != secretPrefix+"not-base64" {
		t.Fatal("prefixed instance password did not round-trip")
	}
}

func TestUnlockReportsCorruptSecretsSeparately(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "toolbarr.conf")
	cfg := newTestConfig(t, path)
	writeRadarrSecrets(t, cfg, "plain-password")

	if err := cfg.SetPassword("correct-horse"); err != nil {
		t.Fatal(err)
	}

	disk := readConfigFile(t, path)
	disk.Instances[starr.Radarr.String()][0].Key = secretPrefix + "not-valid-ciphertext"
	writePlainConfig(t, path, disk)

	cfg, err := Get(&Input{File: path, Name: "toolbarr"})
	if err != nil {
		t.Fatal(err)
	}

	err = cfg.Unlock("correct-horse")
	if err == nil {
		t.Fatal("expected corrupt ciphertext to fail unlock")
	}

	if errors.Is(err, ErrWrongPassword) {
		t.Fatalf("corrupt ciphertext reported as a wrong password: %v", err)
	}
}

func TestWriteUsesCurrentPasswordMetadata(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "toolbarr.conf")
	cfg := newTestConfig(t, path)
	writeRadarrSecrets(t, cfg, "plain-password")

	if err := cfg.SetPassword("correct-horse"); err != nil {
		t.Fatal(err)
	}

	stale := cfg.Settings()
	if err := cfg.ChangePassword("correct-horse", "new-password"); err != nil {
		t.Fatal(err)
	}

	stale.Hide["Dark"] = true
	if _, err := cfg.Write(stale); err != nil {
		t.Fatal(err)
	}

	cfg, err := Get(&Input{File: path, Name: "toolbarr"})
	if err != nil {
		t.Fatal(err)
	}

	if err = cfg.Unlock("new-password"); err != nil {
		t.Fatal(err)
	}

	assertRadarrSecrets(t, cfg)
}

func TestPasswordEncryptsSecretsAndRequiresUnlock(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "toolbarr.conf")
	cfg := newTestConfig(t, path)
	writeRadarrSecrets(t, cfg, "plain-password")

	if err := cfg.SetPassword("correct-horse"); err != nil {
		t.Fatal(err)
	}

	if !cfg.LockState().HasPassword {
		t.Fatal("expected password to be set")
	}

	assertRunningKey(t, cfg, "plain-api-key")
	assertEncryptedFile(t, path)
	assertMode0600(t, path)
	assertReloadRequiresUnlock(t, path)
}

func TestChangeAndRemovePassword(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "toolbarr.conf")
	cfg := newTestConfig(t, path)
	writeRadarrSecrets(t, cfg, "plain-password")

	if err := cfg.SetPassword("correct-horse"); err != nil {
		t.Fatal(err)
	}

	if err := cfg.ChangePassword("wrong-password", "new-password"); err == nil {
		t.Fatal("expected wrong current password to fail")
	}

	if err := cfg.ChangePassword("correct-horse", "new-password"); err != nil {
		t.Fatal(err)
	}

	assertReloadUnlocksWith(t, path, "new-password")
	assertPasswordRemoved(t, path)
}

func TestLoadPlaintextDoesNotForcePassword(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "toolbarr.conf")

	plain := &Settings{
		Instances: starrs.Instances{
			starr.Radarr.String(): {{
				App:  starr.Radarr.String(),
				Name: "Radarr2",
				Key:  "legacy-key",
				Pass: "legacy-pass",
			}},
		},
	}
	writePlainConfig(t, path, plain)

	cfg, err := Get(&Input{File: path, Name: "toolbarr"})
	if err != nil {
		t.Fatal(err)
	}

	if cfg.LockState().NeedsSetup || cfg.LockState().NeedsUnlock {
		t.Fatalf("plaintext config asked for a password: %+v", cfg.LockState())
	}

	got := cfg.Settings().Instances[starr.Radarr.String()][0]
	if got.Key != "legacy-key" || got.Pass != "legacy-pass" {
		t.Fatalf("loaded secrets = %+v", got)
	}

	if err = cfg.SetPassword("correct-horse"); err != nil {
		t.Fatal(err)
	}

	stored := readConfigFile(t, path).Instances[starr.Radarr.String()][0]
	if !strings.HasPrefix(stored.Key, secretPrefix) || !strings.HasPrefix(stored.Pass, secretPrefix) {
		t.Fatalf("plaintext config was not encrypted: %+v", stored)
	}
}

func TestResetSecretsWipesKeysAndSetsNewPassword(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "toolbarr.conf")
	cfg := newTestConfig(t, path)

	if err := cfg.SetPassword("correct-horse"); err != nil {
		t.Fatal(err)
	}

	settings := cfg.Settings()
	settings.Instances[starr.Sonarr.String()] = []starrs.AppConfig{{
		App: starr.Sonarr.String(),
		Key: "secret",
	}}
	if _, err := cfg.Write(settings); err != nil {
		t.Fatal(err)
	}

	cfg, err := Get(&Input{File: path, Name: "toolbarr"})
	if err != nil {
		t.Fatal(err)
	}

	if err = cfg.ResetSecrets("new-password"); err != nil {
		t.Fatal(err)
	}

	if cfg.Settings().Instances[starr.Sonarr.String()][0].Key != "" {
		t.Fatal("reset did not wipe the API key")
	}

	cfg, err = Get(&Input{File: path, Name: "toolbarr"})
	if err != nil {
		t.Fatal(err)
	}

	if err = cfg.Unlock("new-password"); err != nil {
		t.Fatal(err)
	}

	if cfg.Settings().Instances[starr.Sonarr.String()][0].Key != "" {
		t.Fatal("wiped key came back after unlock")
	}
}

func newTestConfig(t *testing.T, path string) *Config {
	t.Helper()

	cfg, err := Get(&Input{File: path, Name: "toolbarr"})
	if err != nil {
		t.Fatal(err)
	}

	return cfg
}

func writeRadarrSecrets(t *testing.T, cfg *Config, pass string) {
	t.Helper()

	settings := cfg.Settings()
	settings.Instances[starr.Radarr.String()] = []starrs.AppConfig{{
		App:  starr.Radarr.String(),
		Name: "Radarr2",
		URL:  "http://127.0.0.1:7878",
		Key:  "plain-api-key",
		Pass: pass,
		User: "admin",
	}}

	if _, err := cfg.Write(settings); err != nil {
		t.Fatal(err)
	}
}

func assertRunningKey(t *testing.T, cfg *Config, key string) {
	t.Helper()

	if cfg.Settings().Instances[starr.Radarr.String()][0].Key != key {
		t.Fatal("running config lost the API key")
	}
}

func assertEncryptedFile(t *testing.T, path string) {
	t.Helper()

	got := readConfigFile(t, path).Instances[starr.Radarr.String()][0]
	if !strings.HasPrefix(got.Key, secretPrefix) || !strings.HasPrefix(got.Pass, secretPrefix) {
		t.Fatalf("secrets were not encrypted: key=%q pass=%q", got.Key, got.Pass)
	}

	if strings.Contains(got.Key, "plain-api-key") || strings.Contains(got.Pass, "plain-password") {
		t.Fatal("encrypted config still contains plaintext secrets")
	}
}

func assertReloadRequiresUnlock(t *testing.T, path string) {
	t.Helper()

	cfg, err := Get(&Input{File: path, Name: "toolbarr"})
	if err != nil {
		t.Fatal(err)
	}

	if !cfg.LockState().NeedsUnlock {
		t.Fatal("expected locked config after reload")
	}

	if cfg.Settings().Instances[starr.Radarr.String()][0].Key != "" {
		t.Fatal("locked config exposed the API key")
	}

	if err = cfg.Unlock("wrong-password"); err == nil {
		t.Fatal("expected wrong password to fail")
	}

	if err = cfg.Unlock("correct-horse"); err != nil {
		t.Fatal(err)
	}

	assertRadarrSecrets(t, cfg)
}

func assertReloadUnlocksWith(t *testing.T, path, password string) {
	t.Helper()

	cfg, err := Get(&Input{File: path, Name: "toolbarr"})
	if err != nil {
		t.Fatal(err)
	}

	if err = cfg.Unlock(password); err != nil {
		t.Fatal(err)
	}

	assertRadarrSecrets(t, cfg)
}

func assertPasswordRemoved(t *testing.T, path string) {
	t.Helper()

	cfg, err := Get(&Input{File: path, Name: "toolbarr"})
	if err != nil {
		t.Fatal(err)
	}

	if err = cfg.Unlock("new-password"); err != nil {
		t.Fatal(err)
	}

	if err = cfg.RemovePassword("new-password"); err != nil {
		t.Fatal(err)
	}

	if cfg.LockState().HasPassword {
		t.Fatal("expected password to be removed")
	}

	got := readConfigFile(t, path).Instances[starr.Radarr.String()][0]
	if got.Key != "plain-api-key" || got.Pass != "plain-password" {
		t.Fatalf("removed password left encrypted secrets: %+v", got)
	}

	cfg, err = Get(&Input{File: path, Name: "toolbarr"})
	if err != nil {
		t.Fatal(err)
	}

	if cfg.LockState().NeedsUnlock {
		t.Fatal("removed password still required unlock")
	}

	assertRadarrSecrets(t, cfg)
}

func assertRadarrSecrets(t *testing.T, cfg *Config) {
	t.Helper()

	got := cfg.Settings().Instances[starr.Radarr.String()][0]
	if got.Key != "plain-api-key" || got.Pass != "plain-password" {
		t.Fatalf("secrets = %+v", got)
	}
}

func writePlainConfig(t *testing.T, path string, settings *Settings) {
	t.Helper()

	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	if err = gob.NewEncoder(file).Encode(settings); err != nil {
		t.Fatal(err)
	}
}

func readConfigFile(t *testing.T, path string) *Settings {
	t.Helper()

	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	var settings Settings
	if err = gob.NewDecoder(file).Decode(&settings); err != nil {
		t.Fatal(err)
	}

	return &settings
}

func assertMode0600(t *testing.T, path string) {
	t.Helper()

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	if mnd.IsWindows {
		return
	}

	if info.Mode().Perm() != mnd.Mode0600 {
		t.Fatalf("%s mode = %o, want 0600", path, info.Mode().Perm())
	}
}
