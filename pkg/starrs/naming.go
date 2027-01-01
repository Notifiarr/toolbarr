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

const Naming = "Naming"

func (s *Starrs) GetNaming(config *AppConfig) (any, error) {
	s.log.Tracef("Call:GetNaming(%s, %s)", config.App, config.Name)

	naming, err := s.naming(config)
	if err != nil {
		msg := s.log.Translate("Getting naming config: %v", apiErrText(err))
		s.log.Wails.Error(msg)

		return nil, errors.New(msg)
	}

	return structMap(naming), nil
}

func (s *Starrs) naming(config *AppConfig) (any, error) {
	instance, err := s.newAPIinstance(config)
	if err != nil {
		return nil, err
	}

	switch starr.App(config.App) {
	case starr.Lidarr:
		return lidarr.New(instance.Config).GetNamingContext(s.ctx)
	case starr.Radarr:
		return radarr.New(instance.Config).GetNamingContext(s.ctx)
	case starr.Readarr:
		return readarr.New(instance.Config).GetNamingContext(s.ctx)
	case starr.Sonarr:
		return sonarr.New(instance.Config).GetNamingContext(s.ctx)
	case starr.Whisparr:
		return sonarr.New(instance.Config).GetNamingContext(s.ctx)
	default:
		return nil, fmt.Errorf("%w: missing app", starr.ErrRequestError)
	}
}

func (s *Starrs) UpdateNaming(config *AppConfig, payload any) (*DataReply, error) {
	s.log.Tracef("Call:UpdateNaming(%s, %s)", config.App, config.Name)

	data, err := s.updateNaming(config, payload)
	if err != nil {
		msg := s.log.Translate("Updating %s naming config: %v", config.Name, apiErrText(err))
		s.log.Wails.Error(msg)

		return nil, errors.New(msg)
	}

	msg := s.log.Translate("Updated %s naming config.", config.Name)
	s.log.Wails.Info(msg)

	return &DataReply{Msg: msg, Data: structMap(data)}, nil
}

func (s *Starrs) updateNaming(config *AppConfig, payload any) (any, error) {
	instance, err := s.newAPIinstance(config)
	if err != nil {
		return nil, err
	}

	end := time.Now().Add(waitTime)
	defer func() { time.Sleep(time.Until(end)) }()

	naming, err := decodeNaming(config.App, payload)
	if err != nil {
		return nil, err
	}

	switch data := naming.(type) {
	case *lidarr.Naming:
		return lidarr.New(instance.Config).UpdateNamingContext(s.ctx, data)
	case *radarr.Naming:
		return radarr.New(instance.Config).UpdateNamingContext(s.ctx, data)
	case *readarr.Naming:
		return readarr.New(instance.Config).UpdateNamingContext(s.ctx, data)
	case *sonarr.Naming:
		return sonarr.New(instance.Config).UpdateNamingContext(s.ctx, data)
	default:
		return nil, fmt.Errorf("%w: missing app", starr.ErrRequestError)
	}
}

func decodeNaming(app string, payload any) (any, error) {
	switch starr.App(app) {
	case starr.Lidarr:
		var naming lidarr.Naming
		return &naming, decodeConfig(payload, &naming)
	case starr.Radarr:
		var naming radarr.Naming
		return &naming, decodeConfig(payload, &naming)
	case starr.Readarr:
		var naming readarr.Naming
		return &naming, decodeConfig(payload, &naming)
	case starr.Sonarr, starr.Whisparr:
		var naming sonarr.Naming
		return &naming, decodeConfig(payload, &naming)
	default:
		return nil, fmt.Errorf("%w: missing app", starr.ErrRequestError)
	}
}

func (s *Starrs) ExportNaming(config *AppConfig) (string, error) {
	s.log.Tracef("Call:ExportNaming(%s, %s)", config.App, config.Name)

	naming, err := s.naming(config)
	if err != nil {
		return s.exportConfig(Naming, config, naming, err)
	}

	return s.exportConfig(Naming, config, structMap(naming), nil)
}

func (s *Starrs) ImportNaming(config *AppConfig) (*DataReply, error) {
	switch starr.App(config.App) {
	case starr.Lidarr:
		var input lidarr.Naming
		return importConfig(s, Naming, config, input)
	case starr.Radarr:
		var input radarr.Naming
		return importConfig(s, Naming, config, input)
	case starr.Readarr:
		var input readarr.Naming
		return importConfig(s, Naming, config, input)
	case starr.Sonarr:
		var input sonarr.Naming
		return importConfig(s, Naming, config, input)
	case starr.Whisparr:
		var input sonarr.Naming
		return importConfig(s, Naming, config, input)
	}

	return nil, ErrInvalidApp
}
