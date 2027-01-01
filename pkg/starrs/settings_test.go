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
	"golift.io/starr/sonarr"
)

func TestGetNaming(t *testing.T) {
	starrs, config := radarrTestStarrs(t)

	naming, err := starrs.GetNaming(config)
	if err != nil {
		t.Fatal(err)
	}

	got, ok := naming.(map[string]any)
	if !ok {
		t.Fatalf("naming type %T", naming)
	}

	if got["standardMovieFormat"] != "{Movie Title}" {
		t.Fatalf("naming format %q", got["standardMovieFormat"])
	}

	if _, ok := got["renameMovies"]; !ok {
		t.Fatal("expected renameMovies to be present even when false")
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

	saved, ok := updated.Data.(map[string]any)
	if !ok {
		t.Fatalf("updated naming type %T", updated.Data)
	}

	if saved["renameMovies"] != true {
		t.Fatal("expected renameMovies to stay true")
	}
}

func TestStructMapKeepsFalseNamingFields(t *testing.T) {
	got := structMap(&radarr.Naming{
		ID:                       1,
		RenameMovies:             false,
		ReplaceIllegalCharacters: false,
		StandardMovieFormat:      "{Movie Title}",
		MovieFolderFormat:        "{Movie Title}",
	})

	if _, ok := got["renameMovies"]; !ok {
		t.Fatal("expected renameMovies to be present even when false")
	}

	if _, ok := got["replaceIllegalCharacters"]; !ok {
		t.Fatal("expected replaceIllegalCharacters to be present even when false")
	}
}

func TestParseImportedConfigKeepsPresentNamingFields(t *testing.T) {
	got, err := parseImportedConfig([]byte(`{"renameMovies":false,"extra":true}`), radarr.Naming{})
	if err != nil {
		t.Fatal(err)
	}

	if got["renameMovies"] != false {
		t.Fatalf("renameMovies %v", got["renameMovies"])
	}

	if _, ok := got["standardMovieFormat"]; ok {
		t.Fatal("expected omitted naming fields to stay omitted")
	}

	if _, ok := got["extra"]; ok {
		t.Fatal("expected unknown fields to be dropped")
	}
}

func TestParseImportedConfigRejectsInvalidNamingFiles(t *testing.T) {
	cases := []string{
		`null`,
		`{}`,
		`{"unrelated":true}`,
		`{"renameMovies":null}`,
		`{"renameMovies":"yes"}`,
		`[]`,
	}

	for _, input := range cases {
		if _, err := parseImportedConfig([]byte(input), radarr.Naming{}); err == nil {
			t.Fatalf("expected %s to fail", input)
		}
	}
}

func TestGetMediaManagement(t *testing.T) {
	starrs, config := radarrTestStarrs(t)

	media, err := starrs.GetMediaManagement(config)
	if err != nil {
		t.Fatal(err)
	}

	got, ok := media.(map[string]any)
	if !ok {
		t.Fatalf("media type %T", media)
	}

	if got["recycleBinCleanupDays"] != int64(7) {
		t.Fatalf("recycle days %v", got["recycleBinCleanupDays"])
	}

	if _, ok := got["enableMediaInfo"]; !ok {
		t.Fatal("expected enableMediaInfo to be present even when false")
	}
}

func TestUpdateMediaManagement(t *testing.T) {
	starrs, config := radarrTestStarrs(t)

	updated, err := starrs.UpdateMediaManagement(config, map[string]any{
		"enableMediaInfo":       true,
		"recycleBinCleanupDays": 14,
		"recycleBin":            "",
		"chownGroup":            "",
		"id":                    1,
	})
	if err != nil {
		t.Fatal(err)
	}

	saved, ok := updated.Data.(map[string]any)
	if !ok {
		t.Fatalf("updated media type %T", updated.Data)
	}

	if saved["enableMediaInfo"] != true {
		t.Fatal("expected enableMediaInfo to stay true")
	}

	if saved["recycleBinCleanupDays"] != int64(14) {
		t.Fatalf("recycle days %v", saved["recycleBinCleanupDays"])
	}
}

func TestStructMapKeepsFalseMediaManagementFields(t *testing.T) {
	got := structMap(&radarr.MediaManagement{
		ID:              1,
		EnableMediaInfo: false,
		RecycleBin:      "",
		ChownGroup:      "",
	})

	if _, ok := got["enableMediaInfo"]; !ok {
		t.Fatal("expected enableMediaInfo to be present even when false")
	}
}

func TestSystemStatus(t *testing.T) {
	starrs, config := appTestStarrs(t, "Radarr", radarrStatusHandler)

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

func TestProwlarrSystemStatus(t *testing.T) {
	starrs, config := appTestStarrs(t, "Prowlarr", prowlarrStatusHandler)

	status, err := starrs.SystemStatus(config)
	if err != nil {
		t.Fatal(err)
	}

	encoded, err := json.Marshal(status)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(encoded), `"appName":"Prowlarr"`) {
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

func TestDeleteCustomFormatsContinuesAfterFailure(t *testing.T) {
	deleted := []string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/api/v3/customFormat/") {
			if strings.HasSuffix(r.URL.Path, "/4") {
				http.Error(w, "delete failed", http.StatusInternalServerError)
				return
			}

			deleted = append(deleted, r.URL.Path)
			w.WriteHeader(http.StatusOK)

			return
		}

		http.NotFound(w, r)
	}))
	t.Cleanup(server.Close)

	starrs := &Starrs{ctx: context.Background(), log: logs.New()}
	_, err := starrs.DeleteCustomFormats(testConfig(server.URL), []int64{3, 4, 5})
	if err == nil {
		t.Fatal("expected a partial delete failure")
	}

	if len(deleted) != 2 || deleted[0] != "/api/v3/customFormat/3" || deleted[1] != "/api/v3/customFormat/5" {
		t.Fatalf("deleted %v", deleted)
	}
}

func TestCustomFormatSchemaRejectsReadarr(t *testing.T) {
	starrs := &Starrs{ctx: context.Background(), log: logs.New()}
	_, err := starrs.CustomFormatSchema(&AppConfig{
		App:  "Readarr",
		Name: "Readarr",
		URL:  "http://127.0.0.1",
		Key:  "k",
	})
	if err == nil {
		t.Fatal("expected Readarr custom format schema to fail")
	}

	_, err = starrs.ParseRelease(&AppConfig{
		App:  "Readarr",
		Name: "Readarr",
		URL:  "http://127.0.0.1",
		Key:  "k",
	}, "Book.Title")
	if err == nil {
		t.Fatal("expected Readarr parse to fail")
	}
}

func TestCustomFormatSchemaAndParse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(customFormatEditHandler))
	t.Cleanup(server.Close)

	starrs := &Starrs{ctx: context.Background(), log: logs.New()}
	config := testConfig(server.URL)

	schema, err := starrs.CustomFormatSchema(config)
	if err != nil {
		t.Fatal(err)
	}

	list, ok := schema.([]map[string]any)
	if !ok || len(list) != 1 {
		t.Fatalf("schema %+v", schema)
	}

	parsed, err := starrs.ParseRelease(config, "Movie.x265")
	if err != nil {
		t.Fatal(err)
	}

	result, ok := parsed.(map[string]any)
	if !ok || result["customFormatScore"] != float64(10) {
		t.Fatalf("parse %+v", parsed)
	}

	reply, err := starrs.AddCustomFormat(config, map[string]any{
		"name":                            "HEVC",
		"includeCustomFormatWhenRenaming": false,
		"specifications":                  []any{},
	})
	if err != nil {
		t.Fatal(err)
	}

	if reply.Data == nil {
		t.Fatal("missing added format")
	}
}

func TestGetSonarrMediaManagementKeepsNewFields(t *testing.T) {
	starrs, config := appTestStarrs(t, "Sonarr", sonarrSettingsHandler)

	media, err := starrs.GetMediaManagement(config)
	if err != nil {
		t.Fatal(err)
	}

	got, ok := media.(map[string]any)
	if !ok {
		t.Fatalf("media type %T", media)
	}

	if got["skipFreeSpaceCheckWhenGrabbing"] != true {
		t.Fatalf("skip grabbing %v", got["skipFreeSpaceCheckWhenGrabbing"])
	}

	if got["userRejectedExtensions"] != "exe,bat" {
		t.Fatalf("rejected extensions %v", got["userRejectedExtensions"])
	}

	if got["seasonPackUpgrade"] != "threshold" {
		t.Fatalf("season pack upgrade %v", got["seasonPackUpgrade"])
	}

	if got["seasonPackUpgradeThreshold"] != float64(80) {
		t.Fatalf("season pack threshold %v", got["seasonPackUpgradeThreshold"])
	}
}

func TestUpdateSonarrMediaManagementKeepsNewFields(t *testing.T) {
	starrs, config := appTestStarrs(t, "Sonarr", sonarrSettingsHandler)

	updated, err := starrs.UpdateMediaManagement(config, map[string]any{
		"id":                             1,
		"skipFreeSpaceCheckWhenGrabbing": true,
		"userRejectedExtensions":         "iso",
		"seasonPackUpgrade":              "any",
		"seasonPackUpgradeThreshold":     50,
	})
	if err != nil {
		t.Fatal(err)
	}

	saved, ok := updated.Data.(map[string]any)
	if !ok {
		t.Fatalf("updated media type %T", updated.Data)
	}

	if saved["skipFreeSpaceCheckWhenGrabbing"] != true {
		t.Fatal("expected skipFreeSpaceCheckWhenGrabbing to stay true")
	}

	if saved["userRejectedExtensions"] != "iso" {
		t.Fatalf("rejected extensions %v", saved["userRejectedExtensions"])
	}

	if saved["seasonPackUpgrade"] != "any" {
		t.Fatalf("season pack upgrade %v", saved["seasonPackUpgrade"])
	}

	if saved["seasonPackUpgradeThreshold"] != float64(50) {
		t.Fatalf("season pack threshold %v", saved["seasonPackUpgradeThreshold"])
	}
}

func TestGetLidarrMediaManagementKeepsNewFields(t *testing.T) {
	starrs, config := appTestStarrs(t, "Lidarr", lidarrSettingsHandler)

	media, err := starrs.GetMediaManagement(config)
	if err != nil {
		t.Fatal(err)
	}

	got, ok := media.(map[string]any)
	if !ok {
		t.Fatalf("media type %T", media)
	}

	if _, ok := got["enableMediaInfo"]; !ok {
		t.Fatal("expected enableMediaInfo to be present even when false")
	}

	if got["useScriptImport"] != true {
		t.Fatalf("use script import %v", got["useScriptImport"])
	}

	if got["scriptImportPath"] != "/usr/bin/import.sh" {
		t.Fatalf("script import path %v", got["scriptImportPath"])
	}
}

func TestGetLidarrNamingKeepsNewFields(t *testing.T) {
	starrs, config := appTestStarrs(t, "Lidarr", lidarrSettingsHandler)

	naming, err := starrs.GetNaming(config)
	if err != nil {
		t.Fatal(err)
	}

	got, ok := naming.(map[string]any)
	if !ok {
		t.Fatalf("naming type %T", naming)
	}

	if got["separator"] != "-" {
		t.Fatalf("separator %v", got["separator"])
	}

	if got["numberStyle"] != "arabic" {
		t.Fatalf("number style %v", got["numberStyle"])
	}
}

func TestStructMapKeepsFalseSonarrMediaFields(t *testing.T) {
	got := structMap(&sonarr.MediaManagement{
		ID:                             1,
		SkipFreeSpaceCheckWhenGrabbing: false,
		UserRejectedExtensions:         "",
		SeasonPackUpgradeThreshold:     0,
	})

	if _, ok := got["skipFreeSpaceCheckWhenGrabbing"]; !ok {
		t.Fatal("expected skipFreeSpaceCheckWhenGrabbing to be present even when false")
	}

	if _, ok := got["userRejectedExtensions"]; !ok {
		t.Fatal("expected userRejectedExtensions to be present even when empty")
	}

	if _, ok := got["seasonPackUpgradeThreshold"]; !ok {
		t.Fatal("expected seasonPackUpgradeThreshold to be present even when zero")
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

func appTestStarrs(t *testing.T, app string, handler http.HandlerFunc) (*Starrs, *AppConfig) {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	config := testConfig(server.URL)
	config.App = app
	config.Name = app

	return &Starrs{ctx: context.Background(), log: logs.New()}, config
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

func sonarrSettingsHandler(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/api/v3/config/mediaManagement":
		writeJSON(w, `{
			"id":1,
			"skipFreeSpaceCheckWhenGrabbing":true,
			"userRejectedExtensions":"exe,bat",
			"seasonPackUpgrade":"threshold",
			"seasonPackUpgradeThreshold":80
		}`)
	case r.Method == http.MethodPut && r.URL.Path == "/api/v3/config/mediaManagement":
		body, _ := io.ReadAll(r.Body)
		writeJSON(w, string(body))
	default:
		http.NotFound(w, r)
	}
}

func lidarrSettingsHandler(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/api/v1/config/mediaManagement":
		writeJSON(w, `{
			"id":1,
			"enableMediaInfo":false,
			"useScriptImport":true,
			"scriptImportPath":"/usr/bin/import.sh"
		}`)
	case r.Method == http.MethodGet && r.URL.Path == "/api/v1/config/naming":
		writeJSON(w, `{
			"id":1,
			"renameTracks":false,
			"separator":"-",
			"numberStyle":"arabic"
		}`)
	default:
		http.NotFound(w, r)
	}
}

func radarrStatusHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet && r.URL.Path == "/api/v3/system/status" {
		writeJSON(w, `{"appName":"Radarr","instanceName":"Radarr","version":"5.0.0","osName":"linux"}`)
		return
	}

	http.NotFound(w, r)
}

func prowlarrStatusHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet && r.URL.Path == "/api/v1/system/status" {
		writeJSON(w, `{"appName":"Prowlarr","instanceName":"Prowlarr","version":"1.0.0","osName":"linux"}`)
		return
	}

	http.NotFound(w, r)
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
		writeJSON(w, `{"id":1,"recycleBinCleanupDays":7,"recycleBin":"","chownGroup":"","enableMediaInfo":false}`)
	case r.Method == http.MethodPut && r.URL.Path == "/api/v3/config/mediaManagement":
		body, _ := io.ReadAll(r.Body)
		writeJSON(w, string(body))
	default:
		http.NotFound(w, r)
	}
}

func customFormatEditHandler(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/api/v3/customFormat/schema":
		writeJSON(w, `[{"implementation":"ReleaseTitleSpecification","fields":[{"name":"value"}]}]`)
	case r.Method == http.MethodGet && r.URL.Path == "/api/v3/parse":
		writeJSON(w, `{"customFormats":[{"name":"HEVC"}],"customFormatScore":10}`)
	case r.Method == http.MethodPost && r.URL.Path == "/api/v3/customFormat":
		writeJSON(w, `{"id":9,"name":"HEVC","includeCustomFormatWhenRenaming":false,"specifications":[]}`)
	default:
		http.NotFound(w, r)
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

func writeJSON(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(body))
}
