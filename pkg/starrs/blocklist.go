package starrs

import (
	"errors"
	"fmt"
	"time"

	"golift.io/starr"
	"golift.io/starr/lidarr"
	"golift.io/starr/radarr"
	"golift.io/starr/readarr"
	"golift.io/starr/sonarr"
)

// DataReply is a generic reply with a message and data.
type DataReply struct {
	Msg  string
	Data any
}

func (s *Starrs) BlockList(config *AppConfig, pageSize, page int, sortKey, sortDir string) (any, error) {
	s.log.Tracef("Call:BlockList(%s, %s)", config.App, config.Name)

	params := &starr.PageReq{
		PageSize: pageSize,
		Page:     page,
		SortKey:  sortKey,
		SortDir:  starr.Sorting(sortDir),
	}

	list, err := s.blockList(config, params)
	if err != nil {
		msg := s.log.Translate("Getting block lists: %v", apiErrText(err))
		s.log.Wails.Error(msg)

		return nil, errors.New(msg)
	}

	return list, nil
}

func (s *Starrs) blockList(config *AppConfig, params *starr.PageReq) (any, error) {
	instance, err := s.newAPIinstance(config)
	if err != nil {
		return nil, err
	}

	switch starr.App(config.App) {
	case starr.Lidarr:
		return lidarr.New(instance.Config).GetBlockListPageContext(s.ctx, params)
	case starr.Radarr:
		return radarr.New(instance.Config).GetBlockListPageContext(s.ctx, params)
	case starr.Readarr:
		return readarr.New(instance.Config).GetBlockListPageContext(s.ctx, params)
	case starr.Sonarr:
		return sonarr.New(instance.Config).GetBlockListPageContext(s.ctx, params)
	case starr.Whisparr:
		return sonarr.New(instance.Config).GetBlockListPageContext(s.ctx, params)
	default:
		return nil, fmt.Errorf("%w: missing app", starr.ErrRequestError)
	}
}

func (s *Starrs) DeleteBlockList(config *AppConfig, listID int64) (any, error) {
	s.log.Tracef("Call:DeleteBlockList(%s, %s, %v)", config.App, config.Name, listID)

	if err := s.deleteBlockList(config, listID); err != nil {
		msg := s.log.Translate("Deleting %s block list: %d: %v", config.Name, listID, apiErrText(err))
		s.log.Wails.Error(msg)

		return nil, errors.New(msg)
	}

	return s.log.Translate("Deleted %s block list with ID %d.", config.Name, listID), nil
}

func (s *Starrs) DeleteBlockLists(config *AppConfig, listIDs []int64) (any, error) {
	s.log.Tracef("Call:DeleteBlockLists(%s, %s, %v)", config.App, config.Name, listIDs)

	if err := s.deleteBlockLists(config, listIDs); err != nil {
		msg := s.log.Translate("Deleting %s block lists: %v: %v", config.Name, listIDs, apiErrText(err))
		s.log.Wails.Error(msg)

		return nil, errors.New(msg)
	}

	return s.log.Translate("Deleted %d %s block list items.", len(listIDs), config.Name), nil
}

func (s *Starrs) deleteBlockList(config *AppConfig, listID int64) error {
	instance, err := s.newAPIinstance(config)
	if err != nil {
		return err
	}

	end := time.Now().Add(waitTime)
	// We use `end` and this `defer` to make every request last at least 1 second.
	// Svelte just won't update some reactive variables if you return quickly.
	defer func() { time.Sleep(time.Until(end)) }()

	switch starr.App(config.App) {
	case starr.Lidarr:
		return lidarr.New(instance.Config).DeleteBlockListContext(s.ctx, listID)
	case starr.Radarr:
		return radarr.New(instance.Config).DeleteBlockListContext(s.ctx, listID)
	case starr.Readarr:
		return readarr.New(instance.Config).DeleteBlockListContext(s.ctx, listID)
	case starr.Sonarr:
		return sonarr.New(instance.Config).DeleteBlockListContext(s.ctx, listID)
	case starr.Whisparr:
		return sonarr.New(instance.Config).DeleteBlockListContext(s.ctx, listID)
	default:
		return fmt.Errorf("%w: missing app", starr.ErrRequestError)
	}
}

func (s *Starrs) deleteBlockLists(config *AppConfig, listIDs []int64) error {
	instance, err := s.newAPIinstance(config)
	if err != nil {
		return err
	}

	end := time.Now().Add(waitTime)
	defer func() { time.Sleep(time.Until(end)) }()

	switch starr.App(config.App) {
	case starr.Lidarr:
		return lidarr.New(instance.Config).DeleteBlockListsContext(s.ctx, listIDs)
	case starr.Radarr:
		return radarr.New(instance.Config).DeleteBlockListsContext(s.ctx, listIDs)
	case starr.Readarr:
		return readarr.New(instance.Config).DeleteBlockListsContext(s.ctx, listIDs)
	case starr.Sonarr:
		return sonarr.New(instance.Config).DeleteBlockListsContext(s.ctx, listIDs)
	case starr.Whisparr:
		return sonarr.New(instance.Config).DeleteBlockListsContext(s.ctx, listIDs)
	default:
		return fmt.Errorf("%w: missing app", starr.ErrRequestError)
	}
}
