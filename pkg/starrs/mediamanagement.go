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

const MediaManagement = "MediaManagement"

func (s *Starrs) GetMediaManagement(config *AppConfig) (any, error) {
	s.log.Tracef("Call:GetMediaManagement(%s, %s)", config.App, config.Name)

	media, err := s.mediaManagement(config)
	if err != nil {
		msg := s.log.Translate("Getting media management config: %v", apiErrText(err))
		s.log.Wails.Error(msg)

		return nil, errors.New(msg)
	}

	return structMap(media), nil
}

func (s *Starrs) mediaManagement(config *AppConfig) (any, error) {
	instance, err := s.newAPIinstance(config)
	if err != nil {
		return nil, err
	}

	switch starr.App(config.App) {
	case starr.Lidarr:
		return lidarr.New(instance.Config).GetMediaManagementContext(s.ctx)
	case starr.Radarr:
		return radarr.New(instance.Config).GetMediaManagementContext(s.ctx)
	case starr.Readarr:
		return readarr.New(instance.Config).GetMediaManagementContext(s.ctx)
	case starr.Sonarr:
		return sonarr.New(instance.Config).GetMediaManagementContext(s.ctx)
	case starr.Whisparr:
		return sonarr.New(instance.Config).GetMediaManagementContext(s.ctx)
	default:
		return nil, fmt.Errorf("%w: missing app", starr.ErrRequestError)
	}
}

func (s *Starrs) UpdateMediaManagement(config *AppConfig, payload any) (*DataReply, error) {
	s.log.Tracef("Call:UpdateMediaManagement(%s, %s)", config.App, config.Name)

	data, err := s.updateMediaManagement(config, payload)
	if err != nil {
		msg := s.log.Translate("Updating %s media management config: %v", config.Name, apiErrText(err))
		s.log.Wails.Error(msg)

		return nil, errors.New(msg)
	}

	msg := s.log.Translate("Updated %s media management config.", config.Name)
	s.log.Wails.Info(msg)

	return &DataReply{Msg: msg, Data: structMap(data)}, nil
}

func (s *Starrs) updateMediaManagement(config *AppConfig, payload any) (any, error) {
	instance, err := s.newAPIinstance(config)
	if err != nil {
		return nil, err
	}

	end := time.Now().Add(waitTime)
	defer func() { time.Sleep(time.Until(end)) }()

	media, err := decodeMediaManagement(config.App, payload)
	if err != nil {
		return nil, err
	}

	switch data := media.(type) {
	case *lidarr.MediaManagement:
		return lidarr.New(instance.Config).UpdateMediaManagementContext(s.ctx, data)
	case *radarr.MediaManagement:
		return radarr.New(instance.Config).UpdateMediaManagementContext(s.ctx, data)
	case *readarr.MediaManagement:
		return readarr.New(instance.Config).UpdateMediaManagementContext(s.ctx, data)
	case *sonarr.MediaManagement:
		return sonarr.New(instance.Config).UpdateMediaManagementContext(s.ctx, data)
	default:
		return nil, fmt.Errorf("%w: missing app", starr.ErrRequestError)
	}
}

func decodeMediaManagement(app string, payload any) (any, error) {
	switch starr.App(app) {
	case starr.Lidarr:
		var media lidarr.MediaManagement
		return &media, decodeConfig(payload, &media)
	case starr.Radarr:
		var media radarr.MediaManagement
		return &media, decodeConfig(payload, &media)
	case starr.Readarr:
		var media readarr.MediaManagement
		return &media, decodeConfig(payload, &media)
	case starr.Sonarr, starr.Whisparr:
		var media sonarr.MediaManagement
		return &media, decodeConfig(payload, &media)
	default:
		return nil, fmt.Errorf("%w: missing app", starr.ErrRequestError)
	}
}

func (s *Starrs) ExportMediaManagement(config *AppConfig) (string, error) {
	s.log.Tracef("Call:ExportMediaManagement(%s, %s)", config.App, config.Name)

	media, err := s.mediaManagement(config)
	if err != nil {
		return s.exportConfig(MediaManagement, config, media, err)
	}

	return s.exportConfig(MediaManagement, config, structMap(media), nil)
}

func (s *Starrs) ImportMediaManagement(config *AppConfig) (*DataReply, error) {
	switch starr.App(config.App) {
	case starr.Lidarr:
		var input lidarr.MediaManagement
		return importConfig(s, MediaManagement, config, input)
	case starr.Radarr:
		var input radarr.MediaManagement
		return importConfig(s, MediaManagement, config, input)
	case starr.Readarr:
		var input readarr.MediaManagement
		return importConfig(s, MediaManagement, config, input)
	case starr.Sonarr:
		var input sonarr.MediaManagement
		return importConfig(s, MediaManagement, config, input)
	case starr.Whisparr:
		var input sonarr.MediaManagement
		return importConfig(s, MediaManagement, config, input)
	}

	return nil, ErrInvalidApp
}
