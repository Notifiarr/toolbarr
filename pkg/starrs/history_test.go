package starrs

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/Notifiarr/toolbarr/pkg/logs"
	_ "modernc.org/sqlite"
)

func TestHistoryPage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v3/history" {
			http.NotFound(w, r)
			return
		}

		writeJSON(w, `{"page":1,"pageSize":10,"totalRecords":1,`+
			`"records":[{"id":9,"sourceTitle":"Movie.2020","eventType":"grabbed",`+
			`"date":"2026-01-02T00:00:00Z"}]}`)
	}))
	t.Cleanup(server.Close)

	starrs := &Starrs{ctx: t.Context(), log: logs.New()}
	got, err := starrs.History(testConfig(server.URL), 10, 1, "date", "descending")
	if err != nil {
		t.Fatal(err)
	}

	if got == nil {
		t.Fatal("expected history page")
	}
}

func TestHistoryCleanup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "radarr.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}

	recent := time.Now().UTC().Format(time.RFC3339)
	_, err = db.Exec(`
		CREATE TABLE History (Id INTEGER PRIMARY KEY, MovieId INTEGER, Date TEXT, EventType INTEGER);
		CREATE TABLE Movies (Id INTEGER PRIMARY KEY, MovieFileId INTEGER);
		INSERT INTO Movies (Id, MovieFileId) VALUES (1, 10), (2, NULL);
		INSERT INTO History (Id, MovieId, Date, EventType) VALUES
			(1, 1, '2020-01-01T00:00:00Z', 1),
			(2, 1, ?, 3),
			(3, 2, '2020-01-01T00:00:00Z', 9),
			(4, 2, ?, 1);
	`, recent, recent)
	if err != nil {
		t.Fatal(err)
	}
	_ = db.Close()

	starrs := &Starrs{ctx: t.Context(), log: logs.New()}
	config := &AppConfig{App: "Radarr", Name: "Radarr", DBPath: path}

	count, err := starrs.CountHistoryCleanup(config, HistoryCleanup{Mode: historyIgnored})
	if err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Fatalf("ignored cleanup count %d, want 1", count)
	}

	if _, err = starrs.CleanupHistory(config, HistoryCleanup{Mode: historyIgnored}); err != nil {
		t.Fatal(err)
	}

	assertHistoryIDs(t, path, []int{1, 2, 4})

	if _, err = starrs.CleanupHistory(config, HistoryCleanup{
		Mode: historyOlderThan, Days: 30, KeepOnDisk: true,
	}); err != nil {
		t.Fatal(err)
	}

	assertHistoryIDs(t, path, []int{1, 2, 4})

	if _, err = starrs.CleanupHistory(config, HistoryCleanup{Mode: historyKeepLatest}); err != nil {
		t.Fatal(err)
	}

	assertHistoryIDs(t, path, []int{2, 4})

	if _, err = starrs.DeleteHistory(config, []int64{4}); err != nil {
		t.Fatal(err)
	}

	assertHistoryIDs(t, path, []int{2})
}

func assertHistoryIDs(t *testing.T, path string, want []int) {
	t.Helper()

	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	rows, err := db.Query("SELECT Id FROM History ORDER BY Id")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()

	var got []int
	for rows.Next() {
		var id int
		if err = rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		got = append(got, id)
	}

	if err = rows.Err(); err != nil {
		t.Fatal(err)
	}

	if len(got) != len(want) {
		t.Fatalf("history ids %v, want %v", got, want)
	}

	for idx := range want {
		if got[idx] != want[idx] {
			t.Fatalf("history ids %v, want %v", got, want)
		}
	}
}

func TestHistoryCleanupRequiresDatabase(t *testing.T) {
	starrs := &Starrs{ctx: t.Context(), log: logs.New()}
	_, err := starrs.CleanupHistory(&AppConfig{App: "Radarr", Name: "Radarr"}, HistoryCleanup{Mode: historyIgnored})
	if err == nil {
		t.Fatal("expected missing database path to fail")
	}
}

func TestHistoryOlderThanDeletesUnprotectedRows(t *testing.T) {
	path := filepath.Join(t.TempDir(), "radarr.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}

	old := time.Now().AddDate(0, 0, -40).UTC().Format(time.RFC3339)
	_, err = db.Exec(`
		CREATE TABLE History (Id INTEGER PRIMARY KEY, MovieId INTEGER, Date TEXT, EventType INTEGER);
		CREATE TABLE Movies (Id INTEGER PRIMARY KEY, MovieFileId INTEGER);
		INSERT INTO Movies (Id, MovieFileId) VALUES (1, NULL);
		INSERT INTO History (Id, MovieId, Date, EventType) VALUES (1, 1, ?, 1);
	`, old)
	if err != nil {
		t.Fatal(err)
	}
	_ = db.Close()

	starrs := &Starrs{ctx: t.Context(), log: logs.New()}
	if _, err = starrs.CleanupHistory(&AppConfig{App: "Radarr", Name: "Radarr", DBPath: path}, HistoryCleanup{
		Mode: historyOlderThan, Days: 30, KeepOnDisk: true,
	}); err != nil {
		t.Fatal(err)
	}

	assertHistoryIDs(t, path, nil)
}

func TestDatabaseHistory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "radarr.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec(`
		CREATE TABLE History (
			Id INTEGER PRIMARY KEY, MovieId INTEGER, Date TEXT, EventType INTEGER,
			SourceTitle TEXT, Data TEXT
		);
		INSERT INTO History (Id, MovieId, Date, EventType, SourceTitle, Data) VALUES
			(1, 1, '2020-01-01T00:00:00Z', 1, 'Old.Movie', '{"indexer":"NZBgeek"}'),
			(2, 1, '2026-01-02T00:00:00Z', 9, 'Ignored.Movie', '{"indexer":"Prowlarr"}');
	`)
	if err != nil {
		t.Fatal(err)
	}
	_ = db.Close()

	starrs := &Starrs{ctx: t.Context(), log: logs.New()}
	page, err := starrs.DatabaseHistory(
		&AppConfig{App: "Radarr", Name: "Radarr", DBPath: path},
		10, 1, "date", "descending",
	)
	if err != nil {
		t.Fatal(err)
	}

	if page.TotalRecords != 2 || len(page.Records) != 2 {
		t.Fatalf("unexpected page: %+v", page)
	}

	if page.Records[0].ID != 2 || page.Records[0].EventType != "downloadIgnored" {
		t.Fatalf("unexpected first row: %+v", page.Records[0])
	}

	if page.Records[0].Indexer != "Prowlarr" {
		t.Fatalf("unexpected indexer: %q", page.Records[0].Indexer)
	}
}

func TestLidarrHistoryCleanupKeepsAlbumsSeparate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lidarr.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}

	old := time.Now().AddDate(0, 0, -40).UTC().Format(time.RFC3339)
	_, err = db.Exec(`
		CREATE TABLE History (
			Id INTEGER PRIMARY KEY, TrackId INTEGER, AlbumId INTEGER, Date TEXT, EventType INTEGER
		);
		CREATE TABLE Tracks (Id INTEGER PRIMARY KEY, TrackFileId INTEGER);
		CREATE TABLE TrackFiles (Id INTEGER PRIMARY KEY, AlbumId INTEGER);
		INSERT INTO Tracks (Id, TrackFileId) VALUES (11, 21);
		INSERT INTO TrackFiles (Id, AlbumId) VALUES (21, 1);
		INSERT INTO History (Id, TrackId, AlbumId, Date, EventType) VALUES
			(1, 0, 1, ?, 1),
			(2, 0, 1, '2020-01-01T00:00:00Z', 1),
			(3, 0, 2, ?, 1),
			(4, 11, 1, ?, 3);
	`, old, old, old)
	if err != nil {
		t.Fatal(err)
	}
	_ = db.Close()

	starrs := &Starrs{ctx: t.Context(), log: logs.New()}
	config := &AppConfig{App: "Lidarr", Name: "Lidarr", DBPath: path}

	if _, err = starrs.CleanupHistory(config, HistoryCleanup{Mode: historyKeepLatest}); err != nil {
		t.Fatal(err)
	}

	assertHistoryIDs(t, path, []int{1, 3, 4})

	if _, err = starrs.CleanupHistory(config, HistoryCleanup{
		Mode: historyOlderThan, Days: 30, KeepOnDisk: true,
	}); err != nil {
		t.Fatal(err)
	}

	assertHistoryIDs(t, path, []int{1, 4})
}

func TestReadarrHistoryCleanupUsesEditionBookIDs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "readarr.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}

	old := time.Now().AddDate(0, 0, -40).UTC().Format(time.RFC3339)
	_, err = db.Exec(`
		CREATE TABLE History (Id INTEGER PRIMARY KEY, BookId INTEGER, Date TEXT, EventType INTEGER);
		CREATE TABLE Editions (Id INTEGER PRIMARY KEY, BookId INTEGER);
		CREATE TABLE BookFiles (Id INTEGER PRIMARY KEY, EditionId INTEGER);
		INSERT INTO Editions (Id, BookId) VALUES (5, 1);
		INSERT INTO BookFiles (Id, EditionId) VALUES (9, 5);
		INSERT INTO History (Id, BookId, Date, EventType) VALUES
			(1, 1, ?, 1),
			(2, 2, ?, 1);
	`, old, old)
	if err != nil {
		t.Fatal(err)
	}
	_ = db.Close()

	starrs := &Starrs{ctx: t.Context(), log: logs.New()}
	if _, err = starrs.CleanupHistory(&AppConfig{App: "Readarr", Name: "Readarr", DBPath: path}, HistoryCleanup{
		Mode: historyOlderThan, Days: 30, KeepOnDisk: true,
	}); err != nil {
		t.Fatal(err)
	}

	assertHistoryIDs(t, path, []int{1})
}

func TestDatabaseHistoryLooksUpIndexerNames(t *testing.T) {
	path := filepath.Join(t.TempDir(), "prowlarr.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec(`
		CREATE TABLE History (
			Id INTEGER PRIMARY KEY, IndexerId INTEGER, Date TEXT, EventType INTEGER, Data TEXT
		);
		CREATE TABLE Indexers (Id INTEGER PRIMARY KEY, Name TEXT);
		INSERT INTO Indexers (Id, Name) VALUES (5, 'NZBgeek');
		INSERT INTO History (Id, IndexerId, Date, EventType, Data) VALUES
			(1, 5, '2026-01-02T00:00:00Z', 2, '{"Query":"ubuntu"}');
	`)
	if err != nil {
		t.Fatal(err)
	}
	_ = db.Close()

	starrs := &Starrs{ctx: t.Context(), log: logs.New()}
	page, err := starrs.DatabaseHistory(
		&AppConfig{App: "Prowlarr", Name: "Prowlarr", DBPath: path},
		10, 1, "date", "descending",
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(page.Records) != 1 || page.Records[0].SourceTitle != "ubuntu" {
		t.Fatalf("unexpected row: %+v", page.Records)
	}

	if page.Records[0].Indexer != "NZBgeek" {
		t.Fatalf("unexpected indexer: %q", page.Records[0].Indexer)
	}
}
