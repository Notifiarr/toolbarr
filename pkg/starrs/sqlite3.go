package starrs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"

	"github.com/Notifiarr/toolbarr/pkg/logs"
	"github.com/jmoiron/sqlx"
)

// sqlConn is used to query a sqllite3 db.
type sqlConn struct {
	log    *logs.Logger
	config *AppConfig
	conn   *sqlx.DB
}

// Close must called when you're done with the sql.
func (s *sqlConn) Close() {
	_ = s.conn.Close()
}

// Entry is used as a return value for tables with paths.
type Entry struct {
	ID   uint64
	Name *string
	Path string
}

// newSQL provides a sql connection to make queries.
// Must call Close() when finished.
func (s *Starrs) newSQL(config *AppConfig) (*sqlConn, error) {
	if stat, err := os.Stat(config.DBPath); err != nil {
		return nil, errors.New(s.log.Translate("Unable to open or read DB file: %v", err.Error()))
	} else if stat.IsDir() {
		return nil, errors.New(s.log.Translate("You picked a folder, but you need to pick a sqlite3 database FILE."))
	}

	conn, err := sqlx.Open("sqlite", sqliteDSN(config.DBPath))
	if err != nil {
		return nil, errors.New(s.log.Translate("Unable to open or read DB file: %v", err.Error()))
	}

	return &sqlConn{
		log:    s.log,
		config: config,
		conn:   conn,
	}, nil
}

func sqliteDSN(path string) string {
	return path + "?_pragma=busy_timeout(5000)"
}

// validIdent reports whether name is a safe SQLite identifier for table or column use.
func validIdent(name string) bool {
	if name == "" {
		return false
	}

	for _, r := range name {
		if r != '_' && (r < '0' || r > '9') && (r < 'A' || r > 'Z') && (r < 'a' || r > 'z') {
			return false
		}
	}

	return true
}

// UpdateByID sets one column on the row with the given Id.
func (s *sqlConn) UpdateByID(table, column, val string, rowID uint64) (sql.Result, error) {
	if !validIdent(table) || !validIdent(column) {
		return nil, fmt.Errorf("invalid table or column: %s.%s", table, column)
	}

	query := fmt.Sprintf("UPDATE %s SET %s=? WHERE Id=?", table, column)
	s.log.Debugf("Running Query: %s", query)

	return s.conn.Exec(query, val, rowID)
}

// UpdateWhere sets one column on rows matching whereCol = whereVal.
func (s *sqlConn) UpdateWhere(table, column, val, whereCol, whereVal string) (sql.Result, error) {
	if !validIdent(table) || !validIdent(column) || !validIdent(whereCol) {
		return nil, fmt.Errorf("invalid table or column: %s.%s", table, column)
	}

	query := fmt.Sprintf("UPDATE %s SET %s=? WHERE %s=?", table, column, whereCol)
	s.log.Debugf("Running Query: %s", query)

	return s.conn.Exec(query, val, whereVal)
}

// DeleteWhere deletes rows matching whereCol = whereVal.
func (s *sqlConn) DeleteWhere(table, whereCol, whereVal string) (sql.Result, error) {
	if !validIdent(table) || !validIdent(whereCol) {
		return nil, fmt.Errorf("invalid table or column: %s.%s", table, whereCol)
	}

	query := fmt.Sprintf("DELETE FROM %s WHERE %s=?", table, whereCol)
	s.log.Debugf("Running Query: %s", query)

	return s.conn.Exec(query, whereVal)
}

// TableHasColumn reports whether table contains column.
func (s *sqlConn) TableHasColumn(ctx context.Context, table, column string) (bool, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	if !validIdent(table) {
		return false, fmt.Errorf("invalid table: %s", table)
	}

	rows, err := s.conn.QueryContext(ctx, "PRAGMA table_info("+table+")")
	if err != nil {
		return false, fmt.Errorf("%s: %w", table, err)
	}
	defer rows.Close()

	for rows.Next() {
		var (
			cid     int
			name    string
			ctype   string
			notnull int
			dflt    sql.NullString
			pk      int
		)
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return false, fmt.Errorf("%s: %w", table, err)
		}

		if name == column {
			return true, rows.Err()
		}
	}

	return false, rows.Err()
}

// RelativePathTables returns every table that has a RelativePath column.
// Older databases may omit some of those tables, so discovery is schema-based.
func (s *sqlConn) RelativePathTables(ctx context.Context) ([]string, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	tables, err := s.RowsStringSlice(ctx, "SELECT name FROM sqlite_schema WHERE type='table'")
	if err != nil {
		return nil, err
	}

	var out []string

	for _, table := range tables {
		ok, err := s.TableHasColumn(ctx, table, "RelativePath")
		if err != nil {
			return nil, err
		}

		if ok {
			out = append(out, table)
		}
	}

	return out, nil
}

// RootFolders returns the root folders.
func (s *sqlConn) RootFolders(ctx context.Context) ([]string, error) {
	return s.RowsStringSlice(ctx, "SELECT Path FROM RootFolders")
}

// Recyclebin returns the recycle bin.
func (s *sqlConn) Recyclebin(ctx context.Context) (string, error) {
	return s.RowString(ctx, "SELECT Value FROM Config WHERE Key = 'recyclebin'")
}

func (s *sqlConn) UpdateRecyclebin(ctx context.Context, path string) (int64, error) {
	query := "INSERT INTO Config (Key, Value) VALUES ('recyclebin', ?) ON CONFLICT(Key) DO UPDATE SET Value = ?"
	args := []any{path, path}

	if path == "" {
		query = "DELETE FROM Config WHERE Key='recyclebin'"
		args = nil
	}

	s.log.Debugf("Running Query: %s", query)

	rows, err := s.conn.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", query, err)
	}

	count, _ := rows.RowsAffected()

	return count, nil
}

// ItemPaths returns the ID=>Path mapping from any table.
func (s *sqlConn) ItemPaths(ctx context.Context, table, column string) (map[int64]string, error) {
	return s.RowsIDString(ctx, "SELECT Id, "+column+" FROM "+table)
}

// ItemPaths returns the ID=>Path mapping from any table.
func (s *sqlConn) GetEntries(ctx context.Context, tcd *TableColumn) ([]*Entry, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	if !validIdent(tcd.Table) || !validIdent(tcd.Column) || (tcd.Name != `""` && !validIdent(tcd.Name)) {
		return nil, fmt.Errorf("invalid table or column: %s.%s", tcd.Table, tcd.Column)
	}

	query := fmt.Sprintf("SELECT Id AS id, %s AS name, %s As path FROM %s", tcd.Name, tcd.Column, tcd.Table)
	s.log.Debugf("Running Query: %s", query)

	rows, err := s.conn.QueryxContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", query, err)
	}
	defer rows.Close()

	output := []*Entry{}

	for rows.Next() {
		var row Entry
		if err = rows.StructScan(&row); err != nil { //nolint:musttag
			return nil, fmt.Errorf("%s: %w", query, err)
		}

		output = append(output, &row)
	}

	return output, nil
}

// TableCount returns the row count for a table.
func (s *sqlConn) TableCount(ctx context.Context, table string) (int64, error) {
	return s.RowInt64(ctx, "SELECT count(1) FROM "+table)
}

// RowsIDString returns 2 columns from N rows as a map of ID (int64) => item (string).
func (s *sqlConn) RowsIDString(ctx context.Context, sql string) (map[int64]string, error) {
	output := make(map[int64]string)

	rows, err := s.conn.QueryContext(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", sql, err)
	}
	defer rows.Close()

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", sql, err)
	}

	for rows.Next() {
		row := struct {
			ID  int64
			Col string
		}{}
		if err := rows.Scan(&row.ID, &row.Col); err != nil {
			return nil, fmt.Errorf("%s: %w", sql, err)
		}

		output[row.ID] = row.Col
	}

	return output, nil
}

// RowsStringSlice returns 1 column from N rows as a string slice.
func (s *sqlConn) RowsStringSlice(ctx context.Context, sql string) ([]string, error) {
	slice := []string{}

	rows, err := s.conn.QueryContext(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", sql, err)
	}
	defer rows.Close()

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", sql, err)
	}

	for rows.Next() {
		var text string
		if err := rows.Scan(&text); err != nil {
			return nil, fmt.Errorf("%s: %w", sql, err)
		}

		slice = append(slice, text)
	}

	return slice, nil
}

// RowString returns 1 column from 1 row as a string.
func (s *sqlConn) RowString(ctx context.Context, sql string) (string, error) {
	rows, err := s.conn.QueryContext(ctx, sql)
	if err != nil {
		return "", fmt.Errorf("%s: %w", sql, err)
	}
	defer rows.Close()

	if err := rows.Err(); err != nil {
		return "", fmt.Errorf("%s: %w", sql, err)
	}

	if rows.Next() {
		var text string
		if err := rows.Scan(&text); err != nil {
			return "", fmt.Errorf("%s: %w", sql, err)
		}

		return text, nil
	}

	return "", nil
}

// RowInt64 returns 1 column from 1 row as an Int64.
func (s *sqlConn) RowInt64(ctx context.Context, sql string) (int64, error) {
	rows, err := s.conn.QueryContext(ctx, sql)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", sql, err)
	}
	defer rows.Close()

	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("%s: %w", sql, err)
	}

	if rows.Next() {
		var i int64
		if err := rows.Scan(&i); err != nil {
			return 0, fmt.Errorf("%s: %w", sql, err)
		}

		return i, nil
	}

	return 0, nil
}
