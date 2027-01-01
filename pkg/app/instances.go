package app

import (
	"errors"

	"github.com/Notifiarr/toolbarr/pkg/config"
	"github.com/Notifiarr/toolbarr/pkg/starrs"
)

// SavedInstance is the response to the frontend after instances changes.
type SavedInstance struct {
	Msg  string
	List []starrs.AppConfig
}

// SaveInstance saves the configuration for an instance.
func (a *App) SaveInstance(idx int, instance starrs.AppConfig, defaultInstance bool) (*SavedInstance, error) {
	a.log.Tracef("Call:SaveInstance(%d,%s,%s,%v)", idx, instance.App, instance.Name, defaultInstance)

	msg := a.log.Translate("Saved %s instance configuration!", instance.App)
	settings, err := a.config.Mutate(func(settings *config.Settings) error {
		if idx >= len(settings.Instances[instance.App]) { // new instance.
			settings.Instances[instance.App] = append(settings.Instances[instance.App], instance)
			msg = a.log.Translate("Added new %s instance!", instance.App)
			idx = len(settings.Instances[instance.App]) - 1
		} else { // updating an instance.
			settings.Instances[instance.App][idx] = instance
		}

		if defaultInstance || len(settings.Instances[instance.App]) == 1 {
			settings.Instance[instance.App] = idx
		}

		return nil
	})
	if err != nil {
		return nil, errors.New(a.log.Translate("Error writing config: %v", err.Error()))
	}

	return &SavedInstance{
		Msg:  msg,
		List: settings.Instances[instance.App],
	}, nil
}

// RemoveInstance deletes an instance from the configuration.
func (a *App) RemoveInstance(idx int, starrApp string) (*SavedInstance, error) {
	a.log.Tracef("Call:RemoveInstance(%d, %s)", idx, starrApp)

	settings := a.config.Settings()
	app := settings.Instances[starrApp]

	if idx < 0 || idx >= len(app) {
		return &SavedInstance{
			Msg:  a.log.Translate("Provided %s instance %d does not exist", starrApp, idx),
			List: app,
		}, nil
	}

	question := a.log.Translate("Really delete %s instance? Name: %s", starrApp, app[idx].Name)
	if !a.Ask(a.log.Translate("Remove Instance"), question) {
		return &SavedInstance{}, nil
	}

	settings, err := a.config.Mutate(func(settings *config.Settings) error {
		current := settings.Instances[starrApp]
		if idx < 0 || idx >= len(current) {
			return nil
		}

		settings.Instances[starrApp] = append(current[:idx], current[idx+1:]...)
		return nil
	})
	if err != nil {
		return nil, errors.New(a.log.Translate("Error writing config: %v", err.Error()))
	}

	if settings.Instance[starrApp] >= len(settings.Instances[starrApp]) {
		settings.Instance[starrApp] = 0
	}

	return &SavedInstance{
		Msg:  a.log.Translate("Removed %s Instance", starrApp),
		List: settings.Instances[starrApp],
	}, nil
}
