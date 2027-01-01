package starrs

import (
	"context"
	"errors"
	"path/filepath"
	"strings"

	wr "github.com/wailsapp/wails/v2/pkg/runtime"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

/* Root Folders filesystem paths migrator for sqlite3 db. */

// TableColumn is used to pull paths from specific columns in specific tables.
type TableColumn struct {
	Table  string
	Column string
	Name   string
}

// TableFileMap is a map of table name => item ID => item Path
// Used to display info or update paths on a table.
// XXX: This is too complicated.
type TableFileMap map[TableColumn][]*Entry

// TableCountMap is a map of table name => root folder => count.
// Used to count items mapped to a root folder from a specific table.
type TableCountMap map[string]map[string]int

// MigratorInfo is full of info about the current root folders.
// This data gets sent to the front end any time there is a change.
type MigratorInfo struct {
	Table       AppTable            // Names of main and sub tables.
	RootFolders []string            // Configured Root Folders.
	Invalid     map[string][]*Entry // Derived from items not located in root folders.
	Folders     TableCountMap       // Derived from both tables.
	Recycle     string              // Recycle Bin
}

// AppTable is a simple name map.
type AppTable map[string]TableColumn

// AppTables returns the primary item table for an app.
func AppTables(app string) AppTable {
	return map[string]AppTable{
		"Lidarr": {
			"Artists":     {Table: "Artists", Column: "Path", Name: `""`},
			"TrackFiles":  {Table: "TrackFiles", Column: "Path", Name: "OriginalFilePath"},
			"ImportLists": {Table: "ImportLists", Column: "RootFolderPath", Name: "Name"},
		},
		"Radarr": {
			"Movies":      {Table: "Movies", Column: "Path", Name: `""`},
			"ImportLists": {Table: "ImportLists", Column: "RootFolderPath", Name: "Name"},
			"Collections": {Table: "Collections", Column: "RootFolderPath", Name: "Title"},
		},
		"Readarr": {
			"Authors":     {Table: "Authors", Column: "Path", Name: `""`},
			"BookFiles":   {Table: "BookFiles", Column: "Path", Name: "OriginalFilePath"},
			"ImportLists": {Table: "ImportLists", Column: "RootFolderPath", Name: "Name"},
		},
		"Sonarr": {
			"Series":      {Table: "Series", Column: "Path", Name: `""`},
			"ImportLists": {Table: "ImportLists", Column: "RootFolderPath", Name: "Name"},
		},
		"Whisparr": {
			"Series":      {Table: "Series", Column: "Path", Name: `""`},
			"ImportLists": {Table: "ImportLists", Column: "RootFolderPath", Name: "Name"},
		},
	}[app]
}

// RootFolders is the response to the front end when changing or deleting root folders.
type RootFolders struct {
	Msg  string
	Info *MigratorInfo
}

// MigratorInfo returns the current info about root folders.
func (s *Starrs) MigratorInfo(config *AppConfig) (*MigratorInfo, error) {
	s.log.Tracef("Call:GetMigratorInfo(%s)", config.DBPath)

	sql, err := s.newSQL(config)
	if err != nil {
		return nil, err
	}
	defer sql.Close()

	info, err := s.migratorInfo(sql, config)
	if err != nil {
		return nil, errors.New(s.log.Translate("Querying Sqlite3 DB: %v", err.Error()))
	}

	return info, nil
}

// DeleteRootFolder removes a root folder.
func (s *Starrs) DeleteRootFolder(config *AppConfig, folder string) (*RootFolders, error) {
	s.log.Tracef("Call:DeleteDBRootFolder(%s,%s)", config.Name, folder)

	question := s.log.Translate(
		"Really delete %s root folder?\nPath: %s\nThis Action cannot be undone, and this application does not make backups.",
		config.Name, folder)
	if !s.app.Ask(s.log.Translate("Delete Root Folder"), question) {
		return &RootFolders{}, nil
	}

	sql, err := s.newSQL(config)
	if err != nil {
		return nil, err
	}
	defer sql.Close()

	_, err = sql.DeleteWhere("RootFolders", "Path", folder)
	if err != nil {
		return nil, errors.New(s.log.Translate("Querying Sqlite3 DB: %v", err.Error()))
	}

	return s.returnMessage(sql, config, s.log.Translate("Success! Deleted root folder: %s", folder))
}

// UpdateRootFolder changes the path for a root folder. It updates all the items with the folder.
func (s *Starrs) UpdateRootFolder(config *AppConfig, oldPath, newPath string) (*RootFolders, error) {
	s.log.Tracef("Call:UpdateDBRootFolder(%s,%s,%s)", config.Name, oldPath, newPath)

	sql, err := s.newSQL(config)
	if err != nil {
		return nil, err
	}
	defer sql.Close()

	msg, err := s.updateRootFolder(AppTables(config.App), sql, oldPath, newPath)
	if err != nil {
		return nil, errors.New(s.log.Translate("Querying Sqlite3 DB: %v", err.Error()))
	}

	return s.returnMessage(sql, config, msg)
}

func (s *Starrs) UpdateRecycleBin(config *AppConfig, newPath string) (*RootFolders, error) {
	s.log.Tracef("Call:UpdateDBRecycleBin(%s,%s)", config.Name, newPath)

	if newPath == "" {
		question := s.log.Translate("Really unset %s recycle bin?\n", config.Name)
		if !s.app.Ask(s.log.Translate("Unset Recycle Bin"), question) {
			return &RootFolders{}, nil
		}
	}

	sql, err := s.newSQL(config)
	if err != nil {
		return nil, err
	}
	defer sql.Close()

	count, err := sql.UpdateRecyclebin(s.ctx, newPath)
	if err != nil {
		return nil, errors.New(s.log.Translate("Querying Sqlite3 DB: %v", err.Error()))
	}

	msg := s.log.Translate("Changed recycle bin path! Rows Updated: %d", count)
	if newPath == "" {
		msg = s.log.Translate("Unset recycle bin path! Rows Updated: %d", count)
	}

	return s.returnMessage(sql, config, msg)
}

func (s *Starrs) UpdateInvalidItems(
	config *AppConfig,
	table string,
	newPath string,
	ids map[int64]bool,
) (*RootFolders, error) {
	s.log.Tracef("Call:UpdateDBInvalidItems(%s,%s,%d)", config.Name, table, len(ids))

	if newPath == "" {
		return nil, errors.New(s.log.Translate("No path provided."))
	}

	sql, err := s.newSQL(config)
	if err != nil {
		return nil, err
	}
	defer sql.Close()

	counts := map[string]int{table: 0}

	for _, v := range ids {
		if v {
			counts[table]++
		}
	}

	s.emit("DBitemTotals", counts)

	column, ok := AppTables(config.App)[table]
	if !ok {
		return nil, errors.New(s.log.Translate("Unknown table: %s", table))
	}

	updateFn := s.updateInvalidBasePath // column.Column == "Path"
	if column.Column == "RootFolderPath" {
		updateFn = s.updateInvalidRootFolders
	} else if column.Name != `""` {
		updateFn = s.updateInvalidMediaFiles
	}

	msg, err := updateFn(sql, &column, newPath, ids)
	if err != nil {
		return nil, errors.New(s.log.Translate("Querying Sqlite3 DB: %v", err.Error()))
	}

	return s.returnMessage(sql, config, msg)
}

func (s *Starrs) returnMessage(sql *sqlConn, config *AppConfig, msg string) (*RootFolders, error) {
	info, err := s.migratorInfo(sql, config)
	if err != nil {
		return nil, errors.New(s.log.Translate("Querying Sqlite3 DB: %v", err.Error()))
	}

	return &RootFolders{Msg: msg, Info: info}, nil
}

// updateInvalidBasePath handles one column type (Path).
func (s *Starrs) updateInvalidBasePath(
	sql *sqlConn,
	column *TableColumn,
	newPath string,
	ids map[int64]bool,
) (string, error) {
	current, err := sql.GetEntries(s.ctx, column)
	if err != nil {
		return "", err
	}

	counter := 0
	rows := int64(0)

	for _, entry := range current {
		if !ids[int64(entry.ID)] {
			continue
		}

		counter++
		s.emit("DBfileCount", map[string]int{column.Table: counter})

		updatePath := joinPath(newPath, filepath.Base(fromSlash(entry.Path)))

		res, err := sql.UpdateByID(column.Table, column.Column, updatePath, entry.ID)
		if err != nil {
			return "", err
		}

		r, _ := res.RowsAffected()
		rows += r
	}

	return s.log.Translate("Updated %d rows in table %s.", rows, column.Table), nil
}

// updateInvalidRootFolders handles the other column type (RootFolderPath).
func (s *Starrs) updateInvalidRootFolders(
	sql *sqlConn,
	column *TableColumn,
	newPath string,
	ids map[int64]bool,
) (string, error) {
	counter := 0
	rows := int64(0)

	for rowID, ok := range ids {
		if !ok {
			continue
		}

		counter++
		s.emit("DBfileCount", map[string]int{column.Table: counter})

		res, err := sql.UpdateByID(column.Table, column.Column, newPath, uint64(rowID))
		if err != nil {
			return "", err
		}

		r, _ := res.RowsAffected()
		rows += r
	}

	return s.log.Translate("Updated %d rows in table %s.", rows, column.Table), nil
}

//nolint:cyclop
func (s *Starrs) updateRootFolder(appTable AppTable, sql *sqlConn, oldPath, newPath string) (string, error) {
	counts, tables, err := s.getDBCounts(appTable, sql)
	if err != nil {
		return "", err
	}

	s.emit("DBitemTotals", counts)

	_, err = sql.UpdateWhere("RootFolders", "Path", newPath, "Path", oldPath)
	if err != nil {
		var sqlErr *sqlite.Error
		if !errors.As(err, &sqlErr) {
			return "", err
		} else if sqlErr.Code() != sqlite3.SQLITE_CONSTRAINT_UNIQUE {
			return "", sqlErr
		}

		// The root folder already exists, so user may be trying to merge them. Ask.
		question := s.log.Translate("Would you like to merge these paths?\n%s\n%s\n", newPath, oldPath)
		if !s.app.Ask(s.log.Translate("Root Folder Already Exists"), question) {
			return "", sqlErr
		}
		// Merging them. Delete the old path now.
		if _, err := sql.DeleteWhere("RootFolders", "Path", oldPath); err != nil {
			return "", err
		}
	}

	var msg strings.Builder
	msg.WriteString(s.log.Translate("Success! Changed Root Folder from '%s' to '%s'.", oldPath, newPath))

	for table, items := range tables {
		rows, err := s.updateFilesRootFolder(sql, items, table, oldPath, newPath)
		if err != nil {
			return "", err
		}

		msg.WriteString(" ")
		msg.WriteString(s.log.Translate("Updated %d rows in table %s.", rows, table.Table))
	}

	relRows, err := s.rewriteRelativePaths(sql, oldPath, newPath)
	if err != nil {
		return "", err
	}

	if relRows > 0 {
		msg.WriteString(" ")
		msg.WriteString(s.log.Translate("Updated %d rows in table %s.", relRows, "RelativePath"))
	}

	return msg.String(), nil
}

// getDBCounts returns "totals" to the UI so it can display progress bars.
// It also returns an item list so the calling function may loop the items to update them.
func (s *Starrs) getDBCounts(table AppTable, sql *sqlConn) (map[string]int, TableFileMap, error) {
	output := make(TableFileMap)
	counts := map[string]int{}

	for name := range table {
		column := table[name]
		counts[name] = 0
		output[column] = []*Entry{}

		items, err := sql.GetEntries(s.ctx, &column)
		if err != nil {
			return nil, nil, err
		}

		output[column] = items
		counts[name] = len(items)
	}

	return counts, output, nil
}

func (s *Starrs) updateFilesRootFolder(
	sql *sqlConn,
	files []*Entry,
	table TableColumn,
	oldPath, newPath string,
) (int64, error) {
	var (
		counter      int64
		rowsAffected int64
	)

	for _, entry := range files {
		counter++
		s.emit("DBfileCount", map[string]int64{table.Table: counter})

		update, ok := rewriteRootPath(entry.Path, oldPath, newPath)
		if !ok {
			s.log.Debugf("Skipping path (wrong prefix): %s", entry.Path)
			continue
		}

		rep, err := sql.UpdateByID(table.Table, table.Column, update, entry.ID)
		if err != nil {
			return 0, err
		}

		c, _ := rep.RowsAffected()
		rowsAffected += c
	}

	return rowsAffected, nil
}

func (s *Starrs) migratorInfo(sql *sqlConn, config *AppConfig) (*MigratorInfo, error) {
	table := AppTables(config.App)
	info := &MigratorInfo{
		Table:   table,
		Folders: make(TableCountMap),
		Invalid: make(map[string][]*Entry),
	}

	var err error

	files := make(TableFileMap)

	for name := range table {
		column := table[name]

		files[column], err = sql.GetEntries(s.ctx, &column)
		if err != nil {
			return nil, err
		}
	}

	if info.RootFolders, err = sql.RootFolders(s.ctx); err != nil {
		return nil, err
	}

	if info.Recycle, err = sql.Recyclebin(s.ctx); err != nil {
		return nil, err
	}

	return info.derive(files), nil
}

func (i *MigratorInfo) derive(files TableFileMap) *MigratorInfo {
	for table, items := range files {
		if i.Folders[table.Table] == nil {
			i.Folders[table.Table] = make(map[string]int)
		}

		for _, entry := range items {
			dirs, found := itemInRoot(entry.Path, i.RootFolders)
			if !found {
				i.Invalid[table.Table] = append(i.Invalid[table.Table], entry)
			}

			for _, dir := range dirs {
				i.Folders[table.Table][dir]++
			}
		}
	}

	return i
}

func itemInRoot(item string, folders []string) ([]string, bool) {
	dirs := []string{}
	found := false

	for _, folder := range folders {
		if pathInRoot(item, folder) {
			dirs = append(dirs, folder)
			found = true
		}
	}

	return dirs, found
}

func (s *Starrs) emit(event string, data any) {
	if s == nil || s.ctx == nil {
		return
	}

	wr.EventsEmit(s.ctx, event, data)
}

// rewriteRelativePaths converts RelativePath separators to the destination style.
// These values are relative, so they are not rewritten by the root-prefix pass.
// The old root is unused: a Windows root stored as F:/Films/ still needs '\'
// converted when the destination is Linux.
func (s *Starrs) rewriteRelativePaths(sql *sqlConn, _, newPath string) (int64, error) {
	newSlash := pickSlash(newPath)
	otherSlash := `/`
	if newSlash == `/` {
		otherSlash = `\`
	}

	ctx := s.ctx
	if ctx == nil {
		ctx = context.Background()
	}

	tables, err := sql.RelativePathTables(ctx)
	if err != nil {
		return 0, err
	}

	var rowsAffected int64

	for _, table := range tables {
		rows, err := sql.GetEntries(ctx, &TableColumn{Table: table, Column: "RelativePath", Name: `""`})
		if err != nil {
			return rowsAffected, err
		}

		for _, entry := range rows {
			if !strings.Contains(entry.Path, otherSlash) {
				continue
			}

			update := convertSlashes(entry.Path, newSlash)
			rep, err := sql.UpdateByID(table, "RelativePath", update, entry.ID)
			if err != nil {
				return rowsAffected, err
			}

			c, _ := rep.RowsAffected()
			rowsAffected += c
		}
	}

	return rowsAffected, nil
}

// slashNorm rewrites '\' to '/' so Windows, Linux, and mixed paths can be compared.
func slashNorm(path string) string {
	return strings.ReplaceAll(path, `\`, `/`)
}

// convertSlashes rewrites every separator in path to slash.
func convertSlashes(path, slash string) string {
	return strings.ReplaceAll(slashNorm(path), `/`, slash)
}

// rootPrefix returns a slash-normalized root without a trailing separator.
// The POSIX root stays "/", because trimming it would otherwise produce "".
func rootPrefix(path string) string {
	normalized := slashNorm(path)
	trimmed := strings.TrimRight(normalized, "/")
	if trimmed == "" && strings.HasPrefix(normalized, "/") {
		return "/"
	}

	return trimmed
}

// pathInRoot reports whether item is the root itself or a child of folder.
// Comparison ignores slash style and a trailing separator, and "/tv" does not
// match "/tv2".
func pathInRoot(item, folder string) bool {
	itemN := slashNorm(item)
	folderN := rootPrefix(folder)
	if folderN == "" {
		return false
	}

	if folderN == "/" {
		return strings.HasPrefix(itemN, "/")
	}

	return itemN == folderN || strings.HasPrefix(itemN, folderN+"/")
}

// rewriteRootPath replaces oldPath with newPath when path is inside oldPath.
// The rewritten value uses newPath's slash style. RootFolderPath rows that
// omitted a trailing slash keep that shape; child paths keep the remainder.
func rewriteRootPath(path, oldPath, newPath string) (string, bool) {
	if !pathInRoot(path, oldPath) {
		return "", false
	}

	oldN := rootPrefix(oldPath)
	pathN := slashNorm(path)
	newSlash := pickSlash(newPath)
	newPrefix := rootPrefix(newPath)
	keepSlash := strings.HasSuffix(path, "/") || strings.HasSuffix(path, `\`)

	// Exact root match, used by ImportLists and Collections RootFolderPath.
	if pathN == oldN {
		if keepSlash && newPrefix != "/" {
			return convertSlashes(newPrefix, newSlash) + newSlash, true
		}

		if newPrefix == "/" {
			return "/", true
		}

		return convertSlashes(newPrefix, newSlash), true
	}

	rest := strings.TrimPrefix(pathN, oldN)
	rest = strings.TrimPrefix(rest, "/")
	rest = strings.ReplaceAll(rest, `/`, newSlash)

	if newPrefix == "/" {
		return "/" + rest, true
	}

	return convertSlashes(newPrefix, newSlash) + newSlash + rest, true
}

// joinPath appends base to dir, inserting a separator when dir does not already end with one.
func joinPath(dir, base string) string {
	if dir == "" {
		return base
	}

	if strings.HasSuffix(dir, "/") || strings.HasSuffix(dir, `\`) {
		return dir + base
	}

	return dir + pickSlash(dir) + base
}

// pickSlash returns the separator style used by str. POSIX paths win when the
// string starts with '/', otherwise the more common slash in the string wins.
func pickSlash(str string) string {
	if len(str) == 0 || str[0] == '/' {
		return "/"
	}

	forward := strings.Count(str, `/`)
	reverse := strings.Count(str, `\`)

	if reverse > forward {
		return `\`
	}

	return "/"
}

// fromSlash returns the result of replacing each slash character in path with a separator character.
func fromSlash(path string) string {
	const sep = filepath.Separator
	return strings.ReplaceAll(strings.ReplaceAll(path, `\`, string(sep)), "/", string(sep))
}
