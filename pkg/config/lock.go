package config

import (
	"fmt"
	"os"
)

type lockSnapshot struct {
	settings   *Settings
	disk       *Settings
	derived    []byte
	locked     bool
	needsSetup bool
}

func (c *Config) prepareLoaded(settings *Settings) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.disk = settings.copy()

	switch {
	case len(settings.SecretSalt) > 0 && settings.SecretCheck != "":
		redactSecrets(settings)
		c.settings = settings
		c.locked = true
		c.needsSetup = false
	case settingsHaveEncryptedSecrets(settings):
		key, err := loadMachineKey(c.file)
		if err != nil {
			redactSecrets(settings)
			c.settings = settings
			c.locked = true
			c.needsSetup = false
		} else {
			if err = decryptSettings(key, settings); err != nil {
				return fmt.Errorf("decrypting config file: %s: %w", c.file, err)
			}

			c.settings = settings
			c.locked = false
			c.needsSetup = false
		}
	default:
		c.settings = settings
		c.locked = false
		c.needsSetup = false
	}

	c.Update(c.settings)

	return nil
}

// LockState reports whether the UI must unlock or create a password.
func (c *Config) LockState() LockState {
	c.mu.Lock()
	defer c.mu.Unlock()

	return LockState{
		NeedsUnlock: c.locked,
		NeedsSetup:  c.needsSetup,
		HasPassword: c.hasPassword(),
	}
}

func (c *Config) hasPassword() bool {
	if c.locked {
		return true
	}

	settings := c.Settings()

	return settings != nil && len(settings.SecretSalt) > 0 && settings.SecretCheck != ""
}

// Unlock decrypts API keys and instance passwords with the user password.
func (c *Config) Unlock(password string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.locked {
		return nil
	}

	settings := c.disk.copy()
	if len(settings.SecretSalt) == 0 || settings.SecretCheck == "" {
		return ErrConfigLocked
	}

	key := deriveKey(password, settings.SecretSalt)
	check, err := decryptSecret(key, settings.SecretCheck)
	if err != nil || check != secretCheck {
		return ErrWrongPassword
	}

	if err = decryptSettings(key, settings); err != nil {
		return ErrWrongPassword
	}

	c.derived = key
	c.locked = false
	c.needsSetup = false
	c.Update(settings)

	return nil
}

// SetPassword encrypts the current secrets with a new user password.
func (c *Config) SetPassword(password string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.locked {
		return ErrConfigLocked
	}

	if c.hasPassword() {
		return ErrPasswordAlreadySet
	}

	return c.setPasswordUnlocked(password)
}

func (c *Config) setPasswordUnlocked(password string) error {
	if err := passwordOK(password); err != nil {
		return err
	}

	salt, err := newSalt()
	if err != nil {
		return err
	}

	key := deriveKey(password, salt)
	check, err := encryptSecret(key, secretCheck)
	if err != nil {
		return err
	}

	snap := c.snapshot()
	settings := c.Settings()
	settings.SecretSalt = salt
	settings.SecretCheck = check
	c.derived = key
	c.needsSetup = false

	if _, err = c.writeUnlocked(settings); err != nil {
		c.restore(snap)
		return err
	}

	_ = os.Remove(keyFile(c.file))

	return nil
}

// ResetSecrets wipes API keys and instance passwords, then sets a new password.
func (c *Config) ResetSecrets(password string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if err := passwordOK(password); err != nil {
		return err
	}

	snap := c.snapshot()
	settings := c.disk.copy()
	if settings.Instances == nil {
		settings = c.Settings()
	}

	redactSecrets(settings)
	settings.SecretSalt = nil
	settings.SecretCheck = ""
	c.locked = false
	c.needsSetup = false
	c.derived = nil
	c.Update(settings)

	if err := c.setPasswordUnlocked(password); err != nil {
		c.restore(snap)
		return err
	}

	return nil
}

// ChangePassword replaces the current config password.
func (c *Config) ChangePassword(current, next string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if err := passwordOK(next); err != nil {
		return err
	}

	if err := c.verifyPassword(current); err != nil {
		return err
	}

	snap := c.snapshot()
	c.derived = nil
	settings := c.Settings()
	settings.SecretSalt = nil
	settings.SecretCheck = ""
	c.Update(settings)

	if err := c.setPasswordUnlocked(next); err != nil {
		c.restore(snap)
		return err
	}

	return nil
}

// RemovePassword decrypts saved secrets and stores them without a password.
func (c *Config) RemovePassword(password string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.verifyPassword(password); err != nil {
		return err
	}

	snap := c.snapshot()
	settings := c.Settings()
	settings.SecretSalt = nil
	settings.SecretCheck = ""
	c.derived = nil
	c.needsSetup = false

	if _, err := c.writeUnlocked(settings); err != nil {
		c.restore(snap)
		return err
	}

	return nil
}

func (c *Config) verifyPassword(password string) error {
	if c.locked {
		return ErrConfigLocked
	}

	settings := c.Settings()
	if settings == nil || len(settings.SecretSalt) == 0 || settings.SecretCheck == "" {
		return ErrPasswordNotSet
	}

	key := deriveKey(password, settings.SecretSalt)
	check, err := decryptSecret(key, settings.SecretCheck)
	if err != nil || check != secretCheck {
		return ErrWrongPassword
	}

	return nil
}

func (c *Config) keepLockMetadata(settings *Settings) {
	if settings == nil || (!c.locked && len(c.derived) == 0) {
		return
	}

	current := c.Settings()
	if len(settings.SecretSalt) == 0 && current != nil && len(current.SecretSalt) > 0 {
		settings.SecretSalt = append([]byte(nil), current.SecretSalt...)
		settings.SecretCheck = current.SecretCheck
	}

	if len(settings.SecretSalt) == 0 && c.disk != nil && len(c.disk.SecretSalt) > 0 {
		settings.SecretSalt = append([]byte(nil), c.disk.SecretSalt...)
		settings.SecretCheck = c.disk.SecretCheck
	}
}

func (c *Config) writeSecrets(settings *Settings) (*Settings, error) {
	stored := cloneForDisk(settings)

	switch {
	case c.locked:
		if c.disk == nil {
			return nil, ErrConfigLocked
		}

		stored.SecretSalt = append([]byte(nil), c.disk.SecretSalt...)
		stored.SecretCheck = c.disk.SecretCheck
		restoreEncryptedSecrets(stored, c.disk)
	case len(c.derived) > 0:
		if err := encryptSettings(c.derived, stored); err != nil {
			return nil, err
		}
	}

	return stored, nil
}

func (c *Config) snapshot() lockSnapshot {
	snap := lockSnapshot{
		settings:   c.Settings(),
		derived:    append([]byte(nil), c.derived...),
		locked:     c.locked,
		needsSetup: c.needsSetup,
	}
	if c.disk != nil {
		snap.disk = c.disk.copy()
	}

	return snap
}

func (c *Config) restore(snap lockSnapshot) {
	c.derived = append([]byte(nil), snap.derived...)
	c.locked = snap.locked
	c.needsSetup = snap.needsSetup
	if snap.disk != nil {
		c.disk = snap.disk.copy()
	}
	if snap.settings != nil {
		c.Update(snap.settings)
	}
}

func restoreEncryptedSecrets(dst, src *Settings) {
	if dst == nil || src == nil {
		return
	}

	for app, list := range dst.Instances {
		srcList := src.Instances[app]
		for idx := range list {
			if idx >= len(srcList) {
				dst.Instances[app][idx].Key = ""
				dst.Instances[app][idx].Pass = ""
				continue
			}

			dst.Instances[app][idx].Key = srcList[idx].Key
			dst.Instances[app][idx].Pass = srcList[idx].Pass
		}
	}
}
