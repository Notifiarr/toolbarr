package starrs

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"golift.io/starr"
	"golift.io/starr/lidarr"
	"golift.io/starr/prowlarr"
	"golift.io/starr/radarr"
	"golift.io/starr/readarr"
	"golift.io/starr/sonarr"
)

const (
	historyIgnoredEvent = 7
	historyKeepLatest   = "keepLatest"
	historyIgnored      = "ignored"
	historyOlderThan    = "olderThan"
)

// HistoryCleanup selects which history rows to remove.
type HistoryCleanup struct {
	Mode       string `json:"mode"`
	Days       int    `json:"days"`
	KeepOnDisk bool   `json:"keepOnDisk"`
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
	sqlDB, err := s.newSQL(config)
	if err != nil {
		return 0, err
	}
	defer sqlDB.Close()

	switch cleanup.Mode {
	case historyIgnored:
		return execHistoryDelete(sqlDB, "DELETE FROM History WHERE EventType=?", historyIgnoredEvent)
	case historyOlderThan:
		if cleanup.Days < 1 {
			return 0, errors.New("days must be at least 1")
		}

		cutoff := time.Now().AddDate(0, 0, -cleanup.Days).UTC().Format(time.RFC3339)
		if !cleanup.KeepOnDisk {
			return execHistoryDelete(sqlDB, "DELETE FROM History WHERE Date<?", cutoff)
		}

		query, err := historyOlderThanKeepDiskQuery(config.App)
		if err != nil {
			return 0, err
		}

		return execHistoryDelete(sqlDB, query, cutoff)
	case historyKeepLatest:
		query, err := historyKeepLatestQuery(config.App)
		if err != nil {
			return 0, err
		}

		return execHistoryDelete(sqlDB, query)
	default:
		return 0, fmt.Errorf("unknown history cleanup mode: %s", cleanup.Mode)
	}
}

func execHistoryDelete(sqlDB *sqlConn, query string, args ...any) (int64, error) {
	result, err := sqlDB.conn.Exec(query, args...)
	if err != nil {
		return 0, fmt.Errorf("deleting history rows: %w", err)
	}

	return result.RowsAffected()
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

	return "DELETE FROM History WHERE Id NOT IN (" +
		"SELECT Id FROM (" +
		"SELECT Id, ROW_NUMBER() OVER (PARTITION BY " + column + " ORDER BY Date DESC, Id DESC) AS rn " +
		"FROM History) WHERE rn=1)", nil
}

func historyOlderThanKeepDiskQuery(app string) (string, error) {
	switch starr.App(app) {
	case starr.Lidarr:
		return "DELETE FROM History WHERE Date<? AND TrackId NOT IN (" +
			"SELECT Id FROM Tracks WHERE TrackFileId IS NOT NULL AND TrackFileId!=0)", nil
	case starr.Radarr:
		return "DELETE FROM History WHERE Date<? AND MovieId NOT IN (" +
			"SELECT Id FROM Movies WHERE MovieFileId IS NOT NULL AND MovieFileId!=0)", nil
	case starr.Readarr:
		return "DELETE FROM History WHERE Date<? AND BookId NOT IN (" +
			"SELECT BookId FROM BookFiles)", nil
	case starr.Sonarr, starr.Whisparr:
		return "DELETE FROM History WHERE Date<? AND EpisodeId NOT IN (" +
			"SELECT Id FROM Episodes WHERE EpisodeFileId IS NOT NULL AND EpisodeFileId!=0)", nil
	case starr.Prowlarr:
		return "DELETE FROM History WHERE Date<?", nil
	default:
		return "", fmt.Errorf("%w: missing app", starr.ErrRequestError)
	}
}
