package starrs

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Notifiarr/toolbarr/pkg/logs"
	"golift.io/starr/radarr"
)

func TestGetNaming(t *testing.T) {
	starrs, config := radarrTestStarrs(t)

	naming, err := starrs.GetNaming(config)
	if err != nil {
		t.Fatal(err)
	}

	got, ok := naming.(*radarr.Naming)
	if !ok {
		t.Fatalf("naming type %T", naming)
	}

	if got.StandardMovieFormat != "{Movie Title}" {
		t.Fatalf("naming format %q", got.StandardMovieFormat)
	}
}

func TestUpdateNaming(t *testing.T) {
	starrs, config := radarrTestStarrs(t)

	updated, err := starrs.UpdateNaming(config, map[string]any{
		"renameMovies":        true,
		"standardMovieFormat": "{Movie Title} ({Release Year})",
		"movieFolderFormat":   "{Movie Title}",
		"id":                  1,
	})
	if err != nil {
		t.Fatal(err)
	}

	saved, ok := updated.Data.(*radarr.Naming)
	if !ok {
		t.Fatalf("updated naming type %T", updated.Data)
	}

	if !saved.RenameMovies {
		t.Fatal("expected renameMovies to stay true")
	}
}

func TestGetMediaManagement(t *testing.T) {
	starrs, config := radarrTestStarrs(t)

	media, err := starrs.GetMediaManagement(config)
	if err != nil {
		t.Fatal(err)
	}

	got, ok := media.(*radarr.MediaManagement)
	if !ok {
		t.Fatalf("media type %T", media)
	}

	if got.RecycleBinCleanupDays != 7 {
		t.Fatalf("recycle days %d", got.RecycleBinCleanupDays)
	}
}

func TestSystemStatus(t *testing.T) {
	starrs, config := radarrTestStarrs(t)

	status, err := starrs.SystemStatus(config)
	if err != nil {
		t.Fatal(err)
	}

	encoded, err := json.Marshal(status)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(encoded), `"appName":"Radarr"`) {
		t.Fatalf("status %s", encoded)
	}
}

func TestCustomFormatsDelete(t *testing.T) {
	deleted := []string{}
	server := httptest.NewServer(customFormatHandler(&deleted))
	t.Cleanup(server.Close)

	starrs := &Starrs{ctx: context.Background(), log: logs.New()}
	config := testConfig(server.URL)

	formats, err := starrs.CustomFormats(config)
	if err != nil {
		t.Fatal(err)
	}

	list, ok := formats.([]*radarr.CustomFormatOutput)
	if !ok || len(list) != 1 || list[0].Name != "Remux" {
		t.Fatalf("formats %+v", formats)
	}

	if _, err := starrs.DeleteCustomFormats(config, []int64{3, 4}); err != nil {
		t.Fatal(err)
	}

	if len(deleted) != 2 {
		t.Fatalf("deleted %v", deleted)
	}
}

func customFormatHandler(deleted *[]string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/api/v3/customFormat" {
			writeJSON(w, `[{"id":3,"name":"Remux","includeCustomFormatWhenRenaming":true,"specifications":[]}]`)
			return
		}

		if r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/api/v3/customFormat/") {
			*deleted = append(*deleted, r.URL.Path)
			w.WriteHeader(http.StatusOK)

			return
		}

		http.NotFound(w, r)
	}
}

func TestSettingsRejectProwlarrNaming(t *testing.T) {
	starrs := &Starrs{ctx: context.Background(), log: logs.New()}
	_, err := starrs.GetNaming(&AppConfig{
		App:  "Prowlarr",
		Name: "Prowlarr",
		URL:  "http://127.0.0.1",
		Key:  "k",
	})
	if err == nil {
		t.Fatal("expected Prowlarr naming to fail")
	}
}

func radarrTestStarrs(t *testing.T) (*Starrs, *AppConfig) {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(radarrSettingsHandler))
	t.Cleanup(server.Close)

	return &Starrs{ctx: context.Background(), log: logs.New()}, testConfig(server.URL)
}

func testConfig(url string) *AppConfig {
	return &AppConfig{
		App:     "Radarr",
		Name:    "Radarr",
		URL:     url,
		Key:     "test-key",
		Timeout: 5 * time.Second,
	}
}

func radarrSettingsHandler(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/api/v3/config/naming":
		writeJSON(w, `{
			"id":1,
			"renameMovies":false,
			"standardMovieFormat":"{Movie Title}",
			"movieFolderFormat":"{Movie Title}"
		}`)
	case r.Method == http.MethodPut && r.URL.Path == "/api/v3/config/naming":
		body, _ := io.ReadAll(r.Body)
		writeJSON(w, string(body))
	case r.Method == http.MethodGet && r.URL.Path == "/api/v3/config/mediaManagement":
		writeJSON(w, `{"id":1,"recycleBinCleanupDays":7,"recycleBin":"","chownGroup":""}`)
	case r.Method == http.MethodGet && r.URL.Path == "/api/v3/system/status":
		writeJSON(w, `{"appName":"Radarr","instanceName":"Radarr","version":"5.0.0","osName":"linux"}`)
	default:
		http.NotFound(w, r)
	}
}

func writeJSON(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(body))
}
