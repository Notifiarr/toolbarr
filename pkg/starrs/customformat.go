package starrs

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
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

	failed := make([]string, 0)
	deleted := 0

	for _, formatID := range formatIDs {
		if err := s.deleteCustomFormatNow(config, formatID); err != nil {
			failed = append(failed, fmt.Sprintf("%d: %s", formatID, apiErrText(err)))
			continue
		}

		deleted++
	}

	if len(failed) > 0 {
		msg := s.log.Translate(
			"Deleting %s custom formats: deleted %d of %d: %s",
			config.Name,
			deleted,
			len(formatIDs),
			strings.Join(failed, "; "),
		)
		s.log.Wails.Error(msg)

		return nil, errors.New(msg)
	}

	return s.log.Translate("Deleted %d %s custom formats.", deleted, config.Name), nil
}

func (s *Starrs) deleteCustomFormat(config *AppConfig, formatID int64) error {
	end := time.Now().Add(waitTime)
	defer func() { time.Sleep(time.Until(end)) }()

	return s.deleteCustomFormatNow(config, formatID)
}

func (s *Starrs) CustomFormatSchema(config *AppConfig) (any, error) {
	s.log.Tracef("Call:CustomFormatSchema(%s, %s)", config.App, config.Name)

	schema, err := s.customFormatSchema(config)
	if err != nil {
		msg := s.log.Translate("Getting custom format conditions: %v", apiErrText(err))
		s.log.Wails.Error(msg)

		return nil, errors.New(msg)
	}

	return schema, nil
}

func (s *Starrs) customFormatSchema(config *AppConfig) (any, error) {
	instance, err := s.newAPIinstance(config)
	if err != nil {
		return nil, err
	}

	api, err := customFormatAPI(config.App)
	if err != nil {
		return nil, err
	}

	var schema []map[string]any
	req := starr.Request{URI: api + "/schema"}
	if err := instance.GetInto(s.ctx, req, &schema); err != nil {
		return nil, err
	}

	if schema == nil {
		return []map[string]any{}, nil
	}

	return schema, nil
}

func (s *Starrs) ParseRelease(config *AppConfig, title string) (any, error) {
	s.log.Tracef("Call:ParseRelease(%s, %s)", config.App, config.Name)

	parsed, err := s.parseRelease(config, title)
	if err != nil {
		msg := s.log.Translate("Parsing release title: %v", apiErrText(err))
		s.log.Wails.Error(msg)

		return nil, errors.New(msg)
	}

	return parsed, nil
}

func (s *Starrs) parseRelease(config *AppConfig, title string) (any, error) {
	instance, err := s.newAPIinstance(config)
	if err != nil {
		return nil, err
	}

	api, err := parseAPI(config.App)
	if err != nil {
		return nil, err
	}

	var parsed map[string]any
	req := starr.Request{
		URI:   api,
		Query: url.Values{"title": []string{title}},
	}
	if err := instance.GetInto(s.ctx, req, &parsed); err != nil {
		return nil, err
	}

	return parsed, nil
}

func customFormatAPI(app string) (string, error) {
	switch starr.App(app) {
	case starr.Lidarr:
		return lidarr.APIver + "/customFormat", nil
	case starr.Radarr:
		return radarr.APIver + "/customFormat", nil
	case starr.Sonarr, starr.Whisparr:
		return sonarr.APIver + "/customFormat", nil
	default:
		return "", fmt.Errorf("%w: missing app", starr.ErrRequestError)
	}
}

func parseAPI(app string) (string, error) {
	api, err := customFormatAPI(app)
	if err != nil {
		return "", err
	}

	return api[:len(api)-len("/customFormat")] + "/parse", nil
}

func (s *Starrs) AddCustomFormat(config *AppConfig, payload any) (*DataReply, error) {
	s.log.Tracef("Call:AddCustomFormat(%s, %s)", config.App, config.Name)

	data, err := s.saveCustomFormat(config, payload, true)
	if err != nil {
		msg := s.log.Translate("Adding %s custom format: %v", config.Name, apiErrText(err))
		s.log.Wails.Error(msg)

		return nil, errors.New(msg)
	}

	msg := s.log.Translate("Added %s custom format.", config.Name)
	s.log.Wails.Info(msg)

	return &DataReply{Msg: msg, Data: data}, nil
}

func (s *Starrs) UpdateCustomFormat(config *AppConfig, payload any) (*DataReply, error) {
	s.log.Tracef("Call:UpdateCustomFormat(%s, %s)", config.App, config.Name)

	data, err := s.saveCustomFormat(config, payload, false)
	if err != nil {
		msg := s.log.Translate("Updating %s custom format: %v", config.Name, apiErrText(err))
		s.log.Wails.Error(msg)

		return nil, errors.New(msg)
	}

	msg := s.log.Translate("Updated %s custom format.", config.Name)
	s.log.Wails.Info(msg)

	return &DataReply{Msg: msg, Data: data}, nil
}

func (s *Starrs) saveCustomFormat(config *AppConfig, payload any, add bool) (any, error) {
	instance, err := s.newAPIinstance(config)
	if err != nil {
		return nil, err
	}

	end := time.Now().Add(waitTime)
	defer func() { time.Sleep(time.Until(end)) }()

	switch starr.App(config.App) {
	case starr.Lidarr:
		return s.saveLidarrCustomFormat(instance, payload, add)
	case starr.Radarr:
		return s.saveRadarrCustomFormat(instance, payload, add)
	case starr.Sonarr, starr.Whisparr:
		return s.saveSonarrCustomFormat(instance, payload, add)
	default:
		return nil, fmt.Errorf("%w: missing app", starr.ErrRequestError)
	}
}

func (s *Starrs) saveLidarrCustomFormat(instance *instance, payload any, add bool) (any, error) {
	var format lidarr.CustomFormatInput
	if err := decodeConfig(payload, &format); err != nil {
		return nil, err
	}

	client := lidarr.New(instance.Config)
	if add {
		return client.AddCustomFormatContext(s.ctx, &format)
	}

	return client.UpdateCustomFormatContext(s.ctx, &format)
}

func (s *Starrs) saveRadarrCustomFormat(instance *instance, payload any, add bool) (any, error) {
	var format radarr.CustomFormatInput
	if err := decodeConfig(payload, &format); err != nil {
		return nil, err
	}

	client := radarr.New(instance.Config)
	if add {
		return client.AddCustomFormatContext(s.ctx, &format)
	}

	return client.UpdateCustomFormatContext(s.ctx, &format)
}

func (s *Starrs) saveSonarrCustomFormat(instance *instance, payload any, add bool) (any, error) {
	var format sonarr.CustomFormatInput
	if err := decodeConfig(payload, &format); err != nil {
		return nil, err
	}

	client := sonarr.New(instance.Config)
	if add {
		return client.AddCustomFormatContext(s.ctx, &format)
	}

	return client.UpdateCustomFormatContext(s.ctx, &format)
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
