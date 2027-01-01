package starrs

import (
	"errors"
	"fmt"

	"golift.io/starr"
	"golift.io/starr/lidarr"
	"golift.io/starr/prowlarr"
	"golift.io/starr/radarr"
	"golift.io/starr/readarr"
	"golift.io/starr/sonarr"
)

func (s *Starrs) SystemStatus(config *AppConfig) (any, error) {
	s.log.Tracef("Call:SystemStatus(%s, %s)", config.App, config.Name)

	status, err := s.systemStatus(config)
	if err != nil {
		msg := s.log.Translate("Getting system status: %v", apiErrText(err))
		s.log.Wails.Error(msg)

		return nil, errors.New(msg)
	}

	return status, nil
}

func (s *Starrs) systemStatus(config *AppConfig) (any, error) {
	instance, err := s.newAPIinstance(config)
	if err != nil {
		return nil, err
	}

	switch starr.App(config.App) {
	case starr.Lidarr:
		return lidarr.New(instance.Config).GetSystemStatusContext(s.ctx)
	case starr.Prowlarr:
		return prowlarr.New(instance.Config).GetSystemStatusContext(s.ctx)
	case starr.Radarr:
		return radarr.New(instance.Config).GetSystemStatusContext(s.ctx)
	case starr.Readarr:
		return readarr.New(instance.Config).GetSystemStatusContext(s.ctx)
	case starr.Sonarr:
		return sonarr.New(instance.Config).GetSystemStatusContext(s.ctx)
	case starr.Whisparr:
		return sonarr.New(instance.Config).GetSystemStatusContext(s.ctx)
	default:
		return nil, fmt.Errorf("%w: missing app", starr.ErrRequestError)
	}
}
