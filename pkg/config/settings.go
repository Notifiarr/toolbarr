package config

import (
	"encoding/gob"
	"fmt"
	"maps"
	"os"

	"github.com/Notifiarr/toolbarr/pkg/logs"
	"github.com/Notifiarr/toolbarr/pkg/mnd"
	"github.com/Notifiarr/toolbarr/pkg/starrs"
)

// Settings is the data read and written to/from the Settings file.
// Avoid pointers and complex types.
type Settings struct {
	logs.LogConfig
	Dark        bool
	DevMode     bool
	Updates     string
	File        string // should not be changed.
	Instances   starrs.Instances
	SecretSalt  []byte
	SecretCheck string
	Default
	Hide map[string]bool
}

// Default holds items that can have default values.
type Default struct {
	// Instance is a map of app => array id. map key is app name. eg. Sonarr.
	Instance map[string]int
}

func (c *Config) Stop() {
	if c.ask != nil {
		close(c.ask)
	}
}

func (c *Config) Start() {
	if c.ask != nil {
		return
	}

	c.ask = make(chan *Settings)
	c.rep = make(chan *Settings)

	go c.watch()
}

func (c *Config) Settings() *Settings {
	c.ask <- nil
	return <-c.rep
}

// Update merges in a new config.
func (c *Config) Update(settings *Settings) *Settings {
	c.ask <- settings
	return <-c.rep
}

// Write writes the config file and updates the running settings.
func (c *Config) Write(settings *Settings) (*Settings, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.writeUnlocked(settings)
}

// Mutate applies a change to the current settings and writes the config file.
func (c *Config) Mutate(mutate func(*Settings) error) (*Settings, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	settings := c.Settings()
	if mutate != nil {
		if err := mutate(settings); err != nil {
			return nil, err
		}
	}

	return c.writeUnlocked(settings)
}

func (c *Config) writeUnlocked(settings *Settings) (*Settings, error) {
	if settings == nil {
		settings = c.Settings()
	}

	settings.File = c.file
	c.keepLockMetadata(settings)

	if c.locked && settingsHavePlainSecrets(settings) {
		return nil, ErrConfigLocked
	}

	stored, err := c.writeSecrets(settings)
	if err != nil {
		return nil, fmt.Errorf("encrypting config file: %s: %w", c.file, err)
	}

	cnfOpen, err := os.OpenFile(c.file, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mnd.Mode0600)
	if err != nil {
		return nil, fmt.Errorf("creating config file: %s: %w", c.file, err)
	}
	defer cnfOpen.Close()

	if err = gob.NewEncoder(cnfOpen).Encode(stored); err != nil {
		return nil, fmt.Errorf("encoding config file: %s: %w", c.file, err)
	}

	_ = cnfOpen.Chmod(mnd.Mode0600)
	c.disk = stored.copy()

	return c.Update(settings), nil
}

// watch for updates and settings requests.
// runs in a go routine and holds the running config.
func (c *Config) watch() {
	defer func() {
		close(c.rep)
		c.ask = nil
	}()

	for q := range c.ask {
		if q != nil {
			// new settings, replace running values.
			q.File, c.settings = c.file, q
		}
		// send a copy of running values.
		c.rep <- c.settings.copy()
	}
}

func (s *Settings) copy() *Settings {
	settings := *s
	settings.Hide = make(map[string]bool)
	settings.Instance = make(map[string]int)
	settings.Instances = s.Instances.Copy()
	settings.SecretSalt = append([]byte(nil), s.SecretSalt...)

	maps.Copy(settings.Hide, s.Hide)
	maps.Copy(settings.Instance, s.Instance)

	return &settings
}
