package config

import (
	"encoding/gob"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Notifiarr/toolbarr/pkg/mnd"
	"github.com/Notifiarr/toolbarr/pkg/starrs"
	"golift.io/starr"
)

func TestWriteEncryptsSecretsAndKeepsMemoryPlain(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "toolbarr.conf")
	cfg, err := Get(&Input{File: path, Name: "toolbarr"})
	if err != nil {
		t.Fatal(err)
	}

	settings := cfg.Settings()
	settings.Instances[starr.Radarr.String()] = []starrs.AppConfig{{
		App:  starr.Radarr.String(),
		Name: "Radarr2",
		URL:  "http://127.0.0.1:7878",
		Key:  "plain-api-key",
		Pass: "plain-password",
		User: "admin",
	}}

	saved, err := cfg.Write(settings)
	if err != nil {
		t.Fatal(err)
	}

	if saved.Instances[starr.Radarr.String()][0].Key != "plain-api-key" {
		t.Fatalf("running config lost the API key: %q", saved.Instances[starr.Radarr.String()][0].Key)
	}

	raw := readConfigFile(t, path)
	got := raw.Instances[starr.Radarr.String()][0]
	if !strings.HasPrefix(got.Key, secretPrefix) || !strings.HasPrefix(got.Pass, secretPrefix) {
		t.Fatalf("secrets were not encrypted: key=%q pass=%q", got.Key, got.Pass)
	}

	if strings.Contains(got.Key, "plain-api-key") || strings.Contains(got.Pass, "plain-password") {
		t.Fatal("encrypted config still contains plaintext secrets")
	}

	assertMode0600(t, path)
	assertMode0600(t, keyFile(path))
}

func TestLoadDecryptsSecretsAndMigratesPlaintext(t *testing.T) {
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

	got := cfg.Settings().Instances[starr.Radarr.String()][0]
	if got.Key != "legacy-key" || got.Pass != "legacy-pass" {
		t.Fatalf("loaded secrets = %+v", got)
	}

	disk := readConfigFile(t, path)
	stored := disk.Instances[starr.Radarr.String()][0]
	if !strings.HasPrefix(stored.Key, secretPrefix) || !strings.HasPrefix(stored.Pass, secretPrefix) {
		t.Fatalf("plaintext config was not migrated: %+v", stored)
	}

	cfg, err = Get(&Input{File: path, Name: "toolbarr"})
	if err != nil {
		t.Fatal(err)
	}

	got = cfg.Settings().Instances[starr.Radarr.String()][0]
	if got.Key != "legacy-key" || got.Pass != "legacy-pass" {
		t.Fatalf("reloaded secrets = %+v", got)
	}
}

func TestLoadFailsWhenEncryptedKeyIsMissing(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "toolbarr.conf")
	cfg, err := Get(&Input{File: path, Name: "toolbarr"})
	if err != nil {
		t.Fatal(err)
	}

	settings := cfg.Settings()
	settings.Instances[starr.Sonarr.String()] = []starrs.AppConfig{{
		App: starr.Sonarr.String(),
		Key: "secret",
	}}
	if _, err = cfg.Write(settings); err != nil {
		t.Fatal(err)
	}

	if err = os.Remove(keyFile(path)); err != nil {
		t.Fatal(err)
	}

	if _, err = Get(&Input{File: path, Name: "toolbarr"}); err == nil {
		t.Fatal("expected missing key file to fail")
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
