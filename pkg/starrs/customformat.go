package starrs

import (
	"errors"
	"fmt"
	"time"

	"golift.io/starr"
	"golift.io/starr/lidarr"
	"golift.io/starr/radarr"
	"golift.io/starr/sonarr"
)

func (s *Starrs) CustomFormats(config *AppConfig) (any, error) {
	s.log.Tracef("Call:CustomFormats(%s, %s)", config.App, config.Name)

	formats, err := s.customFormats(config)
	if err != nil {
		msg := s.log.Translate("Getting custom formats: %v", apiErrText(err))
		s.log.Wails.Error(msg)

		return nil, errors.New(msg)
	}

	return formats, nil
}

func (s *Starrs) customFormats(config *AppConfig) (any, error) {
	instance, err := s.newAPIinstance(config)
	if err != nil {
		return nil, err
	}

	switch starr.App(config.App) {
	case starr.Lidarr:
		return emptyFormats(lidarr.New(instance.Config).GetCustomFormatsContext(s.ctx))
	case starr.Radarr:
		return emptyFormats(radarr.New(instance.Config).GetCustomFormatsContext(s.ctx))
	case starr.Sonarr, starr.Whisparr:
		return emptyFormats(sonarr.New(instance.Config).GetCustomFormatsContext(s.ctx))
	default:
		return nil, fmt.Errorf("%w: missing app", starr.ErrRequestError)
	}
}

func emptyFormats[T any](formats []*T, err error) ([]*T, error) {
	if err != nil {
		return nil, err
	}

	if formats == nil {
		return []*T{}, nil
	}

	return formats, nil
}

func (s *Starrs) DeleteCustomFormat(config *AppConfig, formatID int64) (any, error) {
	s.log.Tracef("Call:DeleteCustomFormat(%s, %s, %v)", config.App, config.Name, formatID)

	if err := s.deleteCustomFormat(config, formatID); err != nil {
		msg := s.log.Translate("Deleting %s custom format: %d: %v", config.Name, formatID, apiErrText(err))
		s.log.Wails.Error(msg)

		return nil, errors.New(msg)
	}

	return s.log.Translate("Deleted %s custom format with ID %d.", config.Name, formatID), nil
}

func (s *Starrs) DeleteCustomFormats(config *AppConfig, formatIDs []int64) (any, error) {
	s.log.Tracef("Call:DeleteCustomFormats(%s, %s, %v)", config.App, config.Name, formatIDs)

	end := time.Now().Add(waitTime)
	defer func() { time.Sleep(time.Until(end)) }()

	for _, formatID := range formatIDs {
		if err := s.deleteCustomFormatNow(config, formatID); err != nil {
			msg := s.log.Translate("Deleting %s custom formats: %v: %v", config.Name, formatIDs, apiErrText(err))
			s.log.Wails.Error(msg)

			return nil, errors.New(msg)
		}
	}

	return s.log.Translate("Deleted %d %s custom formats.", len(formatIDs), config.Name), nil
}

func (s *Starrs) deleteCustomFormat(config *AppConfig, formatID int64) error {
	end := time.Now().Add(waitTime)
	defer func() { time.Sleep(time.Until(end)) }()

	return s.deleteCustomFormatNow(config, formatID)
}

func (s *Starrs) deleteCustomFormatNow(config *AppConfig, formatID int64) error {
	instance, err := s.newAPIinstance(config)
	if err != nil {
		return err
	}

	switch starr.App(config.App) {
	case starr.Lidarr:
		return lidarr.New(instance.Config).DeleteCustomFormatContext(s.ctx, formatID)
	case starr.Radarr:
		return radarr.New(instance.Config).DeleteCustomFormatContext(s.ctx, formatID)
	case starr.Sonarr:
		return sonarr.New(instance.Config).DeleteCustomFormatContext(s.ctx, formatID)
	case starr.Whisparr:
		return sonarr.New(instance.Config).DeleteCustomFormatContext(s.ctx, formatID)
	default:
		return fmt.Errorf("%w: missing app", starr.ErrRequestError)
	}
}
