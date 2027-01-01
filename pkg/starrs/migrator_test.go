package starrs

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/Notifiarr/toolbarr/pkg/logs"
	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

func TestRewriteRootPathPrefixAndSlash(t *testing.T) {
	t.Parallel()

	got, ok := rewriteRootPath(`F:\Films\Die Hard`, `F:\Films\`, `/mnt/films/`)
	if !ok {
		t.Fatal("expected windows movie path to rewrite")
	}

	if got != "/mnt/films/Die Hard" {
		t.Fatalf("got %q", got)
	}
}

func TestRewriteRootPathWithoutTrailingSlash(t *testing.T) {
	t.Parallel()

	got, ok := rewriteRootPath(`F:\Films`, `F:\Films\`, `/mnt/films/`)
	if !ok {
		t.Fatal("expected root folder path without trailing slash to rewrite")
	}

	if got != "/mnt/films" {
		t.Fatalf("got %q", got)
	}
}

func TestRewriteRootPathSimilarPrefix(t *testing.T) {
	t.Parallel()

	if _, ok := rewriteRootPath("/data/tv2/Show", "/data/tv", "/mnt/tv"); ok {
		t.Fatal("similar prefix /data/tv2 must not match /data/tv")
	}
}

func TestPathInRootMixedSeparators(t *testing.T) {
	t.Parallel()

	if !pathInRoot(`F:/Films/Die Hard`, `F:\Films\`) {
		t.Fatal("mixed separators should still match the root")
	}
}

func TestPathInRootFilesystemRoot(t *testing.T) {
	t.Parallel()

	if !pathInRoot("/movies/x", "/") {
		t.Fatal("POSIX root / should match absolute paths")
	}

	got, ok := rewriteRootPath("/movies/x", "/", "/mnt/films/")
	if !ok {
		t.Fatal("expected filesystem root rewrite")
	}

	if got != "/mnt/films/movies/x" {
		t.Fatalf("got %q", got)
	}
}

func TestUpdateRootFolderRewritesRelativePathFromForwardSlashWindowsRoot(t *testing.T) {
	dbPath := writeRadarrFixture(t)
	starrs := &Starrs{log: logs.New()}
	sql, err := starrs.newSQL(&AppConfig{DBPath: dbPath})
	if err != nil {
		t.Fatal(err)
	}
	defer sql.Close()

	if _, err := sql.conn.Exec(`UPDATE RootFolders SET Path='F:/Films/' WHERE Id=1`); err != nil {
		t.Fatal(err)
	}

	if _, err := starrs.updateRootFolder(AppTables("Radarr"), sql, `F:/Films/`, `/mnt/films/`); err != nil {
		t.Fatal(err)
	}

	assertQuery(t, sql.conn, `SELECT RelativePath FROM MovieFiles WHERE Id=1`, `Season/Die Hard.mkv`)
}

func TestJoinPathAddsSeparator(t *testing.T) {
	t.Parallel()

	if got := joinPath("/mnt/films", "Die Hard"); got != "/mnt/films/Die Hard" {
		t.Fatalf("got %q", got)
	}

	if got := joinPath("/mnt/films/", "Die Hard"); got != "/mnt/films/Die Hard" {
		t.Fatalf("got %q", got)
	}
}

func TestRemapMediaFilePathKeepsAlbumAndFile(t *testing.T) {
	t.Parallel()

	folders := artistFolderMap([]string{`/data/media/Music/+44 - pop rock+punk band`})
	got, ok := remapMediaFilePath(
		`\\NAS\Music\+44\Album\track.mp3`,
		`//NAS/Music`,
		`/data/media/Music/`,
		folders,
	)
	if !ok {
		t.Fatal("expected UNC track path to remap")
	}

	want := `/data/media/Music/+44 - pop rock+punk band/Album/track.mp3`
	if got != want {
		t.Fatalf("got %q", got)
	}
}

func TestMediaOldRootStopsAboveSharedArtistFolder(t *testing.T) {
	t.Parallel()

	got := mediaOldRoot([]*Entry{
		{Path: `\\NAS-1701-D\Music\+44\Album\one.mp3`},
		{Path: `\\NAS-1701-D\Music\+44\Album\two.mp3`},
	}, artistFolderMap([]string{`/data/media/Music/+44 - band`}))
	if got != `//NAS-1701-D/Music` {
		t.Fatalf("got %q", got)
	}
}

func TestArtistFolderMapSkipsAmbiguousNames(t *testing.T) {
	t.Parallel()

	folders := artistFolderMap([]string{
		`/data/media/Music/Alice Cooper - 1964`,
		`/data/media/Music/Alice Cooper - later`,
	})
	if _, ok := folders[normalizeFolder("Alice Cooper")]; ok {
		t.Fatal("expected ambiguous artist folder to stay unmapped")
	}
}

func TestMediaOldRootSkipsUnmatchedSingleTrack(t *testing.T) {
	t.Parallel()

	got := mediaOldRoot([]*Entry{
		{Path: `/old/Artist/Album/track.mp3`},
	}, artistFolderMap([]string{`/new/Other Artist`}))
	if got != "" {
		t.Fatalf("got %q", got)
	}
}

func TestArtistParentRootIgnoresShareFolderNamedLikeArtist(t *testing.T) {
	t.Parallel()

	folders := artistFolderMap([]string{
		`/data/media/Music/Music`,
		`/data/media/Music/ActualArtist`,
	})
	got := artistParentRoot(`//NAS/Music/ActualArtist/Album/track.mp3`, folders)
	if got != `//NAS/Music` {
		t.Fatalf("got %q", got)
	}

	got = artistParentRoot(`//NAS/Music/Unknown/Album/track.mp3`, folders)
	if got != "" {
		t.Fatalf("got %q", got)
	}
}

func TestArtistParentRootKeepsSelfTitledDiscAlbum(t *testing.T) {
	t.Parallel()

	folders := artistFolderMap([]string{`/data/media/Music/Muse`})
	got := artistParentRoot(`/old/Muse/Muse/Disc 1/track.mp3`, folders)
	if got != `/old` {
		t.Fatalf("got %q", got)
	}

	got = artistParentRoot(`/old/Muse/Absolution/CD2/track.mp3`, folders)
	if got != `/old` {
		t.Fatalf("got %q", got)
	}
}

func TestMediaEntryRootsKeepsTwoSourceShares(t *testing.T) {
	t.Parallel()

	folders := artistFolderMap([]string{
		`/data/media/Music/+44 - band`,
		`/data/media/Music/Muse`,
	})
	entries := []*Entry{
		{Path: `\\NAS1\Music\+44\Album\one.mp3`},
		{Path: `\\NAS2\Music\Muse\Album\two.mp3`},
		{Path: `\\NAS1\Music\Unknown\Album\three.mp3`},
	}

	got := mediaEntryRoots(entries, folders)
	want := []string{`//NAS1/Music`, `//NAS2/Music`, `//NAS1/Music`}
	for idx := range want {
		if got[idx] != want[idx] {
			t.Fatalf("entry %d: got %q want %q", idx, got[idx], want[idx])
		}
	}
}

func TestRemapMediaFilePathSkipsWhenRootUnknown(t *testing.T) {
	t.Parallel()

	if _, ok := remapMediaFilePath(`/old/Artist/Album/track.mp3`, "", `/new/`, nil); ok {
		t.Fatal("expected unmatched path with no root to skip")
	}
}

func TestUpdateInvalidMediaFilesRemapsLidarrTracks(t *testing.T) {
	dbPath := writeLidarrFixture(t)
	starrs := &Starrs{log: logs.New()}
	sql, err := starrs.newSQL(&AppConfig{DBPath: dbPath})
	if err != nil {
		t.Fatal(err)
	}
	defer sql.Close()

	if _, err := sql.conn.Exec(`UPDATE Artists SET Path='/media/Music/+44 - band' WHERE Id=1`); err != nil {
		t.Fatal(err)
	}

	if _, err := sql.conn.Exec(`UPDATE TrackFiles SET Path='\\NAS\Music\+44\Album\track.mp3' WHERE Id=1`); err != nil {
		t.Fatal(err)
	}

	column := AppTables("Lidarr")["TrackFiles"]
	msg, err := starrs.updateInvalidMediaFiles(sql, &column, `/media/Music/`, map[int64]bool{1: true})
	if err != nil {
		t.Fatal(err)
	}

	if msg == "" {
		t.Fatal("expected a result message")
	}

	assertQuery(t, sql.conn, `SELECT Path FROM TrackFiles WHERE Id=1`, `/media/Music/+44 - band/Album/track.mp3`)
}

func TestUpdateInvalidMediaFilesSkipsUnmatchedTrack(t *testing.T) {
	dbPath := writeLidarrFixture(t)
	starrs := &Starrs{log: logs.New()}
	sql, err := starrs.newSQL(&AppConfig{DBPath: dbPath})
	if err != nil {
		t.Fatal(err)
	}
	defer sql.Close()

	if _, err := sql.conn.Exec(`UPDATE TrackFiles SET Path='/old/Unknown/Album/track.mp3' WHERE Id=1`); err != nil {
		t.Fatal(err)
	}

	column := AppTables("Lidarr")["TrackFiles"]
	if _, err := starrs.updateInvalidMediaFiles(sql, &column, `/media/Music/`, map[int64]bool{1: true}); err != nil {
		t.Fatal(err)
	}

	assertQuery(t, sql.conn, `SELECT Path FROM TrackFiles WHERE Id=1`, `/old/Unknown/Album/track.mp3`)
}

func TestUpdateInvalidMediaFilesUsesUnselectedSiblingRoot(t *testing.T) {
	dbPath := writeLidarrFixture(t)
	starrs := &Starrs{log: logs.New()}
	sql, err := starrs.newSQL(&AppConfig{DBPath: dbPath})
	if err != nil {
		t.Fatal(err)
	}
	defer sql.Close()

	if _, err := sql.conn.Exec(`UPDATE Artists SET Path='/media/Music/+44 - band' WHERE Id=1`); err != nil {
		t.Fatal(err)
	}

	if _, err := sql.conn.Exec(`UPDATE TrackFiles SET Path='\\NAS\Music\+44\Album\one.mp3' WHERE Id=1`); err != nil {
		t.Fatal(err)
	}

	if _, err := sql.conn.Exec(
		`INSERT INTO TrackFiles (Id, Path, OriginalFilePath) VALUES (2, '\\NAS\Music\Unknown\Album\two.mp3', 'two.mp3')`,
	); err != nil {
		t.Fatal(err)
	}

	column := AppTables("Lidarr")["TrackFiles"]
	if _, err := starrs.updateInvalidMediaFiles(sql, &column, `/media/Music/`, map[int64]bool{2: true}); err != nil {
		t.Fatal(err)
	}

	assertQuery(t, sql.conn, `SELECT Path FROM TrackFiles WHERE Id=1`, `\\NAS\Music\+44\Album\one.mp3`)
	assertQuery(t, sql.conn, `SELECT Path FROM TrackFiles WHERE Id=2`, `/media/Music/Unknown/Album/two.mp3`)
}

func TestUpdateInvalidMediaFilesKeepsSelfTitledDiscAlbum(t *testing.T) {
	dbPath := writeLidarrFixture(t)
	starrs := &Starrs{log: logs.New()}
	sql, err := starrs.newSQL(&AppConfig{DBPath: dbPath})
	if err != nil {
		t.Fatal(err)
	}
	defer sql.Close()

	if _, err := sql.conn.Exec(`UPDATE Artists SET Path='/media/Music/Muse' WHERE Id=1`); err != nil {
		t.Fatal(err)
	}

	if _, err := sql.conn.Exec(`UPDATE TrackFiles SET Path='/old/Muse/Muse/Disc 1/track.mp3' WHERE Id=1`); err != nil {
		t.Fatal(err)
	}

	column := AppTables("Lidarr")["TrackFiles"]
	if _, err := starrs.updateInvalidMediaFiles(sql, &column, `/media/Music/`, map[int64]bool{1: true}); err != nil {
		t.Fatal(err)
	}

	assertQuery(t, sql.conn, `SELECT Path FROM TrackFiles WHERE Id=1`, `/media/Music/Muse/Muse/Disc 1/track.mp3`)
}

func TestUpdateRootFolderRewritesLidarrPaths(t *testing.T) {
	dbPath := writeLidarrFixture(t)
	starrs := &Starrs{log: logs.New()}
	sql, err := starrs.newSQL(&AppConfig{DBPath: dbPath})
	if err != nil {
		t.Fatal(err)
	}
	defer sql.Close()

	msg, err := starrs.updateRootFolder(AppTables("Lidarr"), sql, `/media/Music/`, `/mnt/music/`)
	if err != nil {
		t.Fatal(err)
	}

	if msg == "" {
		t.Fatal("expected a result message")
	}

	assertQuery(t, sql.conn, `SELECT Path FROM RootFolders WHERE Id=1`, `/mnt/music/`)
	assertQuery(t, sql.conn, `SELECT Path FROM Artists WHERE Id=1`, `/mnt/music/+44`)
	assertQuery(t, sql.conn, `SELECT Path FROM TrackFiles WHERE Id=1`, `/mnt/music/+44/Album/track.mp3`)
	assertQuery(t, sql.conn, `SELECT RootFolderPath FROM ImportLists WHERE Id=1`, `/mnt/music`)
}

func TestUpdateRootFolderRewritesRadarrPaths(t *testing.T) {
	dbPath := writeRadarrFixture(t)
	starrs := &Starrs{log: logs.New()}
	sql, err := starrs.newSQL(&AppConfig{DBPath: dbPath})
	if err != nil {
		t.Fatal(err)
	}
	defer sql.Close()

	msg, err := starrs.updateRootFolder(AppTables("Radarr"), sql, `F:\Films\`, `/mnt/films/`)
	if err != nil {
		t.Fatal(err)
	}

	if msg == "" {
		t.Fatal("expected a result message")
	}

	assertQuery(t, sql.conn, `SELECT Path FROM RootFolders WHERE Id=1`, `/mnt/films/`)
	assertQuery(t, sql.conn, `SELECT Path FROM Movies WHERE Id=1`, `/mnt/films/Die Hard`)
	assertQuery(t, sql.conn, `SELECT RootFolderPath FROM ImportLists WHERE Id=1`, `/mnt/films`)
	assertQuery(t, sql.conn, `SELECT RootFolderPath FROM Collections WHERE Id=1`, `/mnt/films`)
	assertQuery(t, sql.conn, `SELECT RelativePath FROM MovieFiles WHERE Id=1`, `Season/Die Hard.mkv`)
}

func TestUpdateRootFolderLeavesSimilarRootAlone(t *testing.T) {
	dbPath := writeRadarrFixture(t)
	starrs := &Starrs{log: logs.New()}
	sql, err := starrs.newSQL(&AppConfig{DBPath: dbPath})
	if err != nil {
		t.Fatal(err)
	}
	defer sql.Close()

	if _, err := sql.conn.Exec(`INSERT INTO Movies (Id, Path) VALUES (2, 'F:\Films2\Other')`); err != nil {
		t.Fatal(err)
	}

	if _, err := starrs.updateRootFolder(AppTables("Radarr"), sql, `F:\Films\`, `/mnt/films/`); err != nil {
		t.Fatal(err)
	}

	assertQuery(t, sql.conn, `SELECT Path FROM Movies WHERE Id=2`, `F:\Films2\Other`)
}

func writeLidarrFixture(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	path := filepath.Join(dir, "lidarr.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	stmts := []string{
		`CREATE TABLE RootFolders (Id INTEGER PRIMARY KEY, Path TEXT UNIQUE)`,
		`CREATE TABLE Artists (Id INTEGER PRIMARY KEY, Path TEXT)`,
		`CREATE TABLE TrackFiles (Id INTEGER PRIMARY KEY, Path TEXT, OriginalFilePath TEXT)`,
		`CREATE TABLE ImportLists (Id INTEGER PRIMARY KEY, Name TEXT, RootFolderPath TEXT)`,
		`INSERT INTO RootFolders (Id, Path) VALUES (1, '/media/Music/')`,
		`INSERT INTO Artists (Id, Path) VALUES (1, '/media/Music/+44')`,
		`INSERT INTO TrackFiles (Id, Path, OriginalFilePath) VALUES (1, '/media/Music/+44/Album/track.mp3', 'track.mp3')`,
		`INSERT INTO ImportLists (Id, Name, RootFolderPath) VALUES (1, 'list', '/media/Music')`,
	}

	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}

	return path
}

func writeRadarrFixture(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	path := filepath.Join(dir, "radarr.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	stmts := []string{
		`CREATE TABLE RootFolders (Id INTEGER PRIMARY KEY, Path TEXT UNIQUE)`,
		`CREATE TABLE Movies (Id INTEGER PRIMARY KEY, Path TEXT)`,
		`CREATE TABLE ImportLists (Id INTEGER PRIMARY KEY, Name TEXT, RootFolderPath TEXT)`,
		`CREATE TABLE Collections (Id INTEGER PRIMARY KEY, Title TEXT, RootFolderPath TEXT)`,
		`CREATE TABLE MovieFiles (Id INTEGER PRIMARY KEY, RelativePath TEXT)`,
		`CREATE TABLE Config (Key TEXT UNIQUE, Value TEXT)`,
		`INSERT INTO RootFolders (Id, Path) VALUES (1, 'F:\Films\')`,
		`INSERT INTO Movies (Id, Path) VALUES (1, 'F:\Films\Die Hard')`,
		`INSERT INTO ImportLists (Id, Name, RootFolderPath) VALUES (1, 'list', 'F:\Films')`,
		`INSERT INTO Collections (Id, Title, RootFolderPath) VALUES (1, 'col', 'F:\Films')`,
		`INSERT INTO MovieFiles (Id, RelativePath) VALUES (1, 'Season\Die Hard.mkv')`,
	}

	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}

	return path
}

func assertQuery(t *testing.T, db *sqlx.DB, query, want string) {
	t.Helper()

	var got string
	if err := db.QueryRow(query).Scan(&got); err != nil {
		t.Fatal(err)
	}

	if got != want {
		t.Fatalf("%s: got %q want %q", query, got, want)
	}
}

func TestUpdateRecyclebinClearsWithDeleteWhere(t *testing.T) {
	dbPath := writeRadarrFixture(t)
	starrs := &Starrs{log: logs.New()}
	sql, err := starrs.newSQL(&AppConfig{DBPath: dbPath})
	if err != nil {
		t.Fatal(err)
	}
	defer sql.Close()

	if _, err := sql.UpdateRecyclebin(context.Background(), `/mnt/recycle`); err != nil {
		t.Fatal(err)
	}

	assertQuery(t, sql.conn, `SELECT Value FROM Config WHERE Key='recyclebin'`, `/mnt/recycle`)

	if _, err := sql.UpdateRecyclebin(context.Background(), ""); err != nil {
		t.Fatal(err)
	}

	var leftover int
	if err := sql.conn.QueryRow(`SELECT COUNT(1) FROM Config WHERE Key='recyclebin'`).Scan(&leftover); err != nil {
		t.Fatal(err)
	}

	if leftover != 0 {
		t.Fatalf("recycle bin row still present: %d", leftover)
	}
}

func TestValidIdent(t *testing.T) {
	t.Parallel()

	if !validIdent("RootFolders") || validIdent("Root;Folders") || validIdent("") {
		t.Fatal("identifier validation failed")
	}
}

func TestUpdateRootFolderOnLeftoverRadarrDB(t *testing.T) {
	src := os.Getenv("TOOLBARR_RADARR_DB")
	if src == "" {
		src = filepath.Join("..", "..", "893-059-1d2__radarr.db")
	}

	if _, err := os.Stat(src); err != nil {
		t.Skip("leftover Radarr fixture is not present")
	}

	dst := filepath.Join(t.TempDir(), "radarr.db")
	in, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(dst, in, 0o600); err != nil {
		t.Fatal(err)
	}

	starrs := &Starrs{log: logs.New()}
	sqlConn, err := starrs.newSQL(&AppConfig{DBPath: dst})
	if err != nil {
		t.Fatal(err)
	}
	defer sqlConn.Close()

	if _, err := starrs.updateRootFolder(AppTables("Radarr"), sqlConn, `F:\Films\`, `/mnt/films/`); err != nil {
		t.Fatal(err)
	}

	assertQuery(t, sqlConn.conn, `SELECT Path FROM RootFolders WHERE Path='/mnt/films/'`, `/mnt/films/`)

	var leftover int
	err = sqlConn.conn.QueryRow(
		`SELECT COUNT(1) FROM ImportLists WHERE RootFolderPath LIKE 'F:%'`,
	).Scan(&leftover)
	if err != nil {
		t.Fatal(err)
	}

	if leftover != 0 {
		t.Fatalf("import lists still have Windows roots: %d", leftover)
	}
}

func TestRelativePathTablesFindsMovieFiles(t *testing.T) {
	dbPath := writeRadarrFixture(t)
	starrs := &Starrs{log: logs.New()}
	sql, err := starrs.newSQL(&AppConfig{DBPath: dbPath})
	if err != nil {
		t.Fatal(err)
	}
	defer sql.Close()

	tables, err := sql.RelativePathTables(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	found := false
	for _, table := range tables {
		if table == "MovieFiles" {
			found = true
		}
	}

	if !found {
		t.Fatalf("MovieFiles missing from %v", tables)
	}
}
