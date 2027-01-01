package starrs

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"golift.io/starr"
	"golift.io/starr/lidarr"
	"golift.io/starr/prowlarr"
	"golift.io/starr/radarr"
	"golift.io/starr/readarr"
	"golift.io/starr/sonarr"
)

const (
	historyKeepLatest = "keepLatest"
	historyIgnored    = "ignored"
	historyOlderThan  = "olderThan"
)

// HistoryCleanup selects which history rows to remove.
type HistoryCleanup struct {
	Mode       string `json:"mode"`
	Days       int    `json:"days"`
	KeepOnDisk bool   `json:"keepOnDisk"`
}

// HistoryPage is a SQLite history page for the Purge History tool.
type HistoryPage struct {
	Page         int              `json:"page"`
	PageSize     int              `json:"pageSize"`
	TotalRecords int              `json:"totalRecords"`
	Records      []*HistoryRecord `json:"records"`
}

// HistoryRecord is one SQLite history row.
type HistoryRecord struct {
	ID          int64  `json:"id"`
	Date        string `json:"date"`
	EventType   string `json:"eventType"`
	SourceTitle string `json:"sourceTitle"`
	Indexer     string `json:"indexer"`
}

func (s *Starrs) History(config *AppConfig, pageSize, page int, sortKey, sortDir string) (any, error) {
	s.log.Tracef("Call:History(%s, %s)", config.App, config.Name)

	params := &starr.PageReq{
		PageSize: pageSize,
		Page:     page,
		SortKey:  sortKey,
		SortDir:  starr.Sorting(sortDir),
	}

	list, err := s.history(config, params)
	if err != nil {
		msg := s.log.Translate("Getting history: %v", apiErrText(err))
		s.log.Wails.Error(msg)

		return nil, errors.New(msg)
	}

	return list, nil
}

func (s *Starrs) history(config *AppConfig, params *starr.PageReq) (any, error) {
	instance, err := s.newAPIinstance(config)
	if err != nil {
		return nil, err
	}

	switch starr.App(config.App) {
	case starr.Lidarr:
		return lidarr.New(instance.Config).GetHistoryPageContext(s.ctx, params)
	case starr.Prowlarr:
		return prowlarr.New(instance.Config).GetHistoryPageContext(s.ctx, params)
	case starr.Radarr:
		return radarr.New(instance.Config).GetHistoryPageContext(s.ctx, params)
	case starr.Readarr:
		return readarr.New(instance.Config).GetHistoryPageContext(s.ctx, params)
	case starr.Sonarr, starr.Whisparr:
		return sonarr.New(instance.Config).GetHistoryPageContext(s.ctx, params)
	default:
		return nil, fmt.Errorf("%w: missing app", starr.ErrRequestError)
	}
}

func (s *Starrs) DatabaseHistory(
	config *AppConfig, pageSize, page int, sortKey, sortDir string,
) (*HistoryPage, error) {
	s.log.Tracef("Call:DatabaseHistory(%s, %s)", config.App, config.Name)

	list, err := s.databaseHistory(config, pageSize, page, sortKey, sortDir)
	if err != nil {
		msg := s.log.Translate("Getting history from the database: %v", err)
		s.log.Wails.Error(msg)

		return nil, errors.New(msg)
	}

	return list, nil
}

func (s *Starrs) databaseHistory(
	config *AppConfig, pageSize, page int, sortKey, sortDir string,
) (*HistoryPage, error) {
	pageSize, page = historyPageBounds(pageSize, page)

	sqlDB, err := s.newSQL(config)
	if err != nil {
		return nil, err
	}
	defer sqlDB.Close()

	var total int
	if err = sqlDB.conn.Get(&total, "SELECT COUNT(*) FROM History"); err != nil {
		return nil, fmt.Errorf("counting history rows: %w", err)
	}

	order, err := historyOrder(sqlDB, sortKey, sortDir)
	if err != nil {
		return nil, err
	}

	columns, err := historySelectColumns(sqlDB)
	if err != nil {
		return nil, err
	}

	offset := (page - 1) * pageSize
	query := "SELECT " + columns + " FROM History ORDER BY " + order + " LIMIT ? OFFSET ?"
	rows, err := sqlDB.conn.Queryx(query, pageSize, offset)
	if err != nil {
		return nil, fmt.Errorf("reading history rows: %w", err)
	}
	defer rows.Close()

	records, err := scanHistoryRows(sqlDB, config.App, rows, pageSize)
	if err != nil {
		return nil, err
	}

	return &HistoryPage{
		Page:         page,
		PageSize:     pageSize,
		TotalRecords: total,
		Records:      records,
	}, nil
}

func historyPageBounds(pageSize, page int) (int, int) {
	if pageSize < 1 {
		pageSize = 10
	}

	if page < 1 {
		page = 1
	}

	return pageSize, page
}

func scanHistoryRows(sqlDB *sqlConn, app string, rows *sqlx.Rows, pageSize int) ([]*HistoryRecord, error) {
	records := make([]*HistoryRecord, 0, pageSize)
	indexers := historyIndexerNames(sqlDB)

	for rows.Next() {
		row := map[string]any{}
		if err := rows.MapScan(row); err != nil {
			return nil, fmt.Errorf("reading history rows: %w", err)
		}

		records = append(records, historyRecordFromRow(app, row, indexers))
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reading history rows: %w", err)
	}

	return records, nil
}

func (s *Starrs) DeleteHistory(config *AppConfig, ids []int64) (any, error) {
	s.log.Tracef("Call:DeleteHistory(%s, %s, %v)", config.App, config.Name, ids)

	deleted, err := s.deleteHistoryIDs(config, ids)
	if err != nil {
		msg := s.log.Translate("Deleting %s history: %v", config.Name, err)
		s.log.Wails.Error(msg)

		return nil, errors.New(msg)
	}

	return s.log.Translate("Deleted %d %s history items.", deleted, config.Name), nil
}

func (s *Starrs) CountHistoryCleanup(config *AppConfig, cleanup HistoryCleanup) (int64, error) {
	s.log.Tracef("Call:CountHistoryCleanup(%s, %s, %s)", config.App, config.Name, cleanup.Mode)

	count, err := s.countHistoryCleanup(config, cleanup)
	if err != nil {
		msg := s.log.Translate("Counting %s history cleanup: %v", config.Name, err)
		s.log.Wails.Error(msg)

		return 0, errors.New(msg)
	}

	return count, nil
}

func (s *Starrs) CleanupHistory(config *AppConfig, cleanup HistoryCleanup) (any, error) {
	s.log.Tracef("Call:CleanupHistory(%s, %s, %s)", config.App, config.Name, cleanup.Mode)

	deleted, err := s.cleanupHistory(config, cleanup)
	if err != nil {
		msg := s.log.Translate("Cleaning %s history: %v", config.Name, err)
		s.log.Wails.Error(msg)

		return nil, errors.New(msg)
	}

	return s.log.Translate("Deleted %d %s history items.", deleted, config.Name), nil
}

func (s *Starrs) deleteHistoryIDs(config *AppConfig, ids []int64) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}

	sqlDB, err := s.newSQL(config)
	if err != nil {
		return 0, err
	}
	defer sqlDB.Close()

	args := make([]any, len(ids))
	holders := make([]string, len(ids))

	for idx, id := range ids {
		args[idx] = id
		holders[idx] = "?"
	}

	result, err := sqlDB.conn.Exec("DELETE FROM History WHERE Id IN ("+strings.Join(holders, ",")+")", args...)
	if err != nil {
		return 0, fmt.Errorf("deleting history rows: %w", err)
	}

	return result.RowsAffected()
}

func (s *Starrs) cleanupHistory(config *AppConfig, cleanup HistoryCleanup) (int64, error) {
	return s.runHistoryCleanup(config, cleanup, false)
}

func (s *Starrs) countHistoryCleanup(config *AppConfig, cleanup HistoryCleanup) (int64, error) {
	return s.runHistoryCleanup(config, cleanup, true)
}

func (s *Starrs) runHistoryCleanup(config *AppConfig, cleanup HistoryCleanup, countOnly bool) (int64, error) {
	sqlDB, err := s.newSQL(config)
	if err != nil {
		return 0, err
	}
	defer sqlDB.Close()

	switch cleanup.Mode {
	case historyIgnored:
		return runIgnoredHistory(sqlDB, config.App, countOnly)
	case historyOlderThan:
		return runOlderHistory(sqlDB, config.App, cleanup, countOnly)
	case historyKeepLatest:
		query, err := historyKeepLatestQuery(config.App)
		if err != nil {
			return 0, err
		}

		return execHistoryChange(sqlDB, query, countOnly)
	default:
		return 0, fmt.Errorf("unknown history cleanup mode: %s", cleanup.Mode)
	}
}

func runIgnoredHistory(sqlDB *sqlConn, app string, countOnly bool) (int64, error) {
	eventType, err := historyIgnoredEvent(app)
	if err != nil {
		return 0, err
	}

	if eventType == 0 {
		return 0, nil
	}

	return execHistoryChange(sqlDB, "DELETE FROM History WHERE EventType=?", countOnly, eventType)
}

func runOlderHistory(sqlDB *sqlConn, app string, cleanup HistoryCleanup, countOnly bool) (int64, error) {
	if cleanup.Days < 1 {
		return 0, errors.New("days must be at least 1")
	}

	cutoff := time.Now().AddDate(0, 0, -cleanup.Days).UTC().Format(time.RFC3339)
	if !cleanup.KeepOnDisk {
		return execHistoryChange(
			sqlDB,
			"DELETE FROM History WHERE datetime(Date)<datetime(?)",
			countOnly,
			cutoff,
		)
	}

	query, err := historyOlderThanKeepDiskQuery(app)
	if err != nil {
		return 0, err
	}

	return execHistoryChange(sqlDB, query, countOnly, cutoff)
}

func execHistoryChange(sqlDB *sqlConn, query string, countOnly bool, args ...any) (int64, error) {
	if countOnly {
		query = strings.Replace(query, "DELETE FROM History", "SELECT COUNT(*) FROM History", 1)

		var count int64
		if err := sqlDB.conn.Get(&count, query, args...); err != nil {
			return 0, fmt.Errorf("counting history rows: %w", err)
		}

		return count, nil
	}

	result, err := sqlDB.conn.Exec(query, args...)
	if err != nil {
		return 0, fmt.Errorf("deleting history rows: %w", err)
	}

	return result.RowsAffected()
}

func historyIgnoredEvent(app string) (int, error) {
	switch starr.App(app) {
	case starr.Sonarr, starr.Whisparr:
		return 7, nil
	case starr.Radarr:
		return 9, nil
	case starr.Lidarr, starr.Readarr:
		return 10, nil
	case starr.Prowlarr:
		return 0, nil
	default:
		return 0, fmt.Errorf("%w: missing app", starr.ErrRequestError)
	}
}

func historyEntityColumn(app string) (string, error) {
	switch starr.App(app) {
	case starr.Lidarr:
		return "TrackId", nil
	case starr.Radarr:
		return "MovieId", nil
	case starr.Readarr:
		return "BookId", nil
	case starr.Sonarr, starr.Whisparr:
		return "EpisodeId", nil
	case starr.Prowlarr:
		return "Id", nil
	default:
		return "", fmt.Errorf("%w: missing app", starr.ErrRequestError)
	}
}

func historyKeepLatestQuery(app string) (string, error) {
	column, err := historyEntityColumn(app)
	if err != nil {
		return "", err
	}

	if column == "Id" {
		return "DELETE FROM History WHERE 0", nil
	}

	partition := column
	if starr.App(app) == starr.Lidarr {
		// Album grabs leave TrackId at 0, so partition those rows by album.
		partition = "CASE WHEN IFNULL(TrackId,0)=0 THEN 'album:'||IFNULL(AlbumId,0) " +
			"ELSE 'track:'||TrackId END"
	}

	return "DELETE FROM History WHERE Id NOT IN (" +
		"SELECT Id FROM (" +
		"SELECT Id, ROW_NUMBER() OVER (PARTITION BY " + partition + " ORDER BY Date DESC, Id DESC) AS rn " +
		"FROM History) WHERE rn=1)", nil
}

func historyOlderThanKeepDiskQuery(app string) (string, error) {
	switch starr.App(app) {
	case starr.Lidarr:
		return "DELETE FROM History WHERE datetime(Date)<datetime(?) AND NOT (" +
			"(IFNULL(TrackId,0)!=0 AND TrackId IN (" +
			"SELECT Id FROM Tracks WHERE TrackFileId IS NOT NULL AND TrackFileId!=0)) OR " +
			"(IFNULL(TrackId,0)=0 AND IFNULL(AlbumId,0)!=0 AND AlbumId IN (" +
			"SELECT AlbumId FROM TrackFiles WHERE AlbumId IS NOT NULL AND AlbumId!=0))" +
			")", nil
	case starr.Radarr:
		return "DELETE FROM History WHERE datetime(Date)<datetime(?) AND MovieId NOT IN (" +
			"SELECT Id FROM Movies WHERE MovieFileId IS NOT NULL AND MovieFileId!=0)", nil
	case starr.Readarr:
		return "DELETE FROM History WHERE datetime(Date)<datetime(?) AND BookId NOT IN (" +
			"SELECT Editions.BookId FROM BookFiles " +
			"INNER JOIN Editions ON Editions.Id=BookFiles.EditionId)", nil
	case starr.Sonarr, starr.Whisparr:
		return "DELETE FROM History WHERE datetime(Date)<datetime(?) AND EpisodeId NOT IN (" +
			"SELECT Id FROM Episodes WHERE EpisodeFileId IS NOT NULL AND EpisodeFileId!=0)", nil
	case starr.Prowlarr:
		return "DELETE FROM History WHERE datetime(Date)<datetime(?)", nil
	default:
		return "", fmt.Errorf("%w: missing app", starr.ErrRequestError)
	}
}

func historySelectColumns(sqlDB *sqlConn) (string, error) {
	columns := []string{"Id", "Date", "EventType", "Data"}

	for _, column := range []string{"SourceTitle", "IndexerId"} {
		hasColumn, err := sqlDB.TableHasColumn(context.Background(), "History", column)
		if err != nil {
			return "", err
		}

		if hasColumn {
			columns = append(columns, column)
		}
	}

	return strings.Join(columns, ", "), nil
}

func historyOrder(sqlDB *sqlConn, sortKey, sortDir string) (string, error) {
	column := "Date"
	if strings.EqualFold(sortKey, "sourceTitle") {
		hasTitle, err := sqlDB.TableHasColumn(context.Background(), "History", "SourceTitle")
		if err != nil {
			return "", err
		}

		if hasTitle {
			column = "SourceTitle"
		}
	}

	dir := "DESC"
	if strings.EqualFold(sortDir, "ascending") {
		dir = "ASC"
	}

	return column + " " + dir + ", Id " + dir, nil
}

func historyRecordFromRow(app string, row map[string]any, indexers map[int64]string) *HistoryRecord {
	data := historyJSONMap(rowValue(row, "Data"))

	title := historyString(rowValue(row, "SourceTitle"))
	if title == "" {
		title = historyDataValue(data, "query")
	}

	if title == "" {
		title = historyDataValue(data, "grabTitle")
	}

	indexer := historyDataValue(data, "indexer")
	if indexer == "" {
		indexer = indexers[historyInt(rowValue(row, "IndexerId"))]
	}

	return &HistoryRecord{
		ID:          historyInt(rowValue(row, "Id")),
		Date:        historyString(rowValue(row, "Date")),
		EventType:   historyEventName(app, historyInt(rowValue(row, "EventType"))),
		SourceTitle: title,
		Indexer:     indexer,
	}
}

func historyEventName(app string, eventType int64) string {
	names := historyEventNames(app)
	if name, ok := names[eventType]; ok {
		return name
	}

	return "unknown"
}

func historyEventNames(app string) map[int64]string {
	switch starr.App(app) {
	case starr.Radarr:
		return map[int64]string{
			1: "grabbed",
			3: "downloadFolderImported",
			4: "downloadFailed",
			6: "movieFileDeleted",
			7: "movieFolderImported",
			8: "movieFileRenamed",
			9: "downloadIgnored",
		}
	case starr.Sonarr, starr.Whisparr:
		return map[int64]string{
			1: "grabbed",
			2: "seriesFolderImported",
			3: "downloadFolderImported",
			4: "downloadFailed",
			5: "episodeFileDeleted",
			6: "episodeFileRenamed",
			7: "downloadIgnored",
		}
	case starr.Lidarr:
		return map[int64]string{
			1:  "grabbed",
			2:  "artistFolderImported",
			3:  "trackFileImported",
			4:  "downloadFailed",
			5:  "trackFileDeleted",
			6:  "trackFileRenamed",
			7:  "albumImportIncomplete",
			8:  "downloadImported",
			9:  "trackFileRetagged",
			10: "downloadIgnored",
		}
	case starr.Readarr:
		return map[int64]string{
			1:  "grabbed",
			3:  "bookFileImported",
			4:  "downloadFailed",
			5:  "bookFileDeleted",
			6:  "bookFileRenamed",
			7:  "bookImportIncomplete",
			8:  "downloadImported",
			9:  "bookFileRetagged",
			10: "downloadIgnored",
		}
	case starr.Prowlarr:
		return map[int64]string{
			1: "releaseGrabbed",
			2: "indexerQuery",
			3: "indexerRss",
			4: "indexerAuth",
			5: "indexerInfo",
		}
	default:
		return map[int64]string{}
	}
}

func rowValue(row map[string]any, name string) any {
	if value, ok := row[name]; ok {
		return value
	}

	for key, value := range row {
		if strings.EqualFold(key, name) {
			return value
		}
	}

	return nil
}

func historyIndexerNames(sqlDB *sqlConn) map[int64]string {
	names := map[int64]string{}

	rows, err := sqlDB.conn.Queryx("SELECT Id, Name FROM Indexers")
	if err != nil {
		return names
	}
	defer rows.Close()

	for rows.Next() {
		var (
			indexerID int64
			name      string
		)
		if err := rows.Scan(&indexerID, &name); err != nil {
			return names
		}

		names[indexerID] = name
	}

	return names
}

func historyDataValue(data map[string]any, key string) string {
	if value, ok := data[key]; ok {
		return historyString(value)
	}

	for name, value := range data {
		if strings.EqualFold(name, key) {
			return historyString(value)
		}
	}

	return ""
}

func historyJSONMap(value any) map[string]any {
	raw := historyString(value)
	if raw == "" {
		return map[string]any{}
	}

	out := map[string]any{}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return map[string]any{}
	}

	return out
}

func historyString(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	case []byte:
		return string(typed)
	case time.Time:
		return typed.UTC().Format(time.RFC3339)
	default:
		return fmt.Sprint(typed)
	}
}

func historyInt(value any) int64 {
	switch typed := value.(type) {
	case nil:
		return 0
	case int64:
		return typed
	case int:
		return int64(typed)
	case float64:
		return int64(typed)
	case []byte:
		var parsed int64
		_, _ = fmt.Sscan(string(typed), &parsed)

		return parsed
	case sql.NullInt64:
		return typed.Int64
	default:
		var parsed int64
		_, _ = fmt.Sscan(fmt.Sprint(typed), &parsed)

		return parsed
	}
}
