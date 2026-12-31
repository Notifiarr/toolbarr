package config

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Notifiarr/toolbarr/pkg/mnd"
	"github.com/Notifiarr/toolbarr/pkg/starrs"
)

const (
	secretPrefix = "toolbarr:enc:v1:"
	secretKeyLen = 32
)

var (
	ErrMissingConfigKey = errors.New("config key file is missing")
	ErrInvalidConfigKey = errors.New("config key file is invalid")
	ErrInvalidSecret    = errors.New("encrypted config value is invalid")
)

func keyFile(configFile string) string {
	return configFile + ".key"
}

func loadOrCreateKey(configFile string, create bool) ([]byte, error) {
	path := keyFile(configFile)

	key, err := os.ReadFile(path)
	if err == nil {
		if len(key) != secretKeyLen {
			return nil, fmt.Errorf("%w: %s", ErrInvalidConfigKey, path)
		}

		_ = os.Chmod(path, mnd.Mode0600)

		return key, nil
	}

	if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("reading config key: %s: %w", path, err)
	}

	if !create {
		return nil, fmt.Errorf("%w: %s", ErrMissingConfigKey, path)
	}

	key = make([]byte, secretKeyLen)
	if _, err = io.ReadFull(rand.Reader, key); err != nil {
		return nil, fmt.Errorf("creating config key: %w", err)
	}

	if err = os.WriteFile(path, key, mnd.Mode0600); err != nil {
		return nil, fmt.Errorf("writing config key: %s: %w", path, err)
	}

	_ = os.Chmod(path, mnd.Mode0600)

	return key, nil
}

func encryptSecret(key []byte, plain string) (string, error) {
	if plain == "" || strings.HasPrefix(plain, secretPrefix) {
		return plain, nil
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("creating config cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("creating config GCM: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("creating config nonce: %w", err)
	}

	sealed := gcm.Seal(nonce, nonce, []byte(plain), nil)

	return secretPrefix + base64.RawStdEncoding.EncodeToString(sealed), nil
}

func decryptSecret(key []byte, value string) (string, error) {
	if value == "" || !strings.HasPrefix(value, secretPrefix) {
		return value, nil
	}

	raw, err := base64.RawStdEncoding.DecodeString(strings.TrimPrefix(value, secretPrefix))
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidSecret, err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("creating config cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("creating config GCM: %w", err)
	}

	if len(raw) < gcm.NonceSize() {
		return "", ErrInvalidSecret
	}

	plain, err := gcm.Open(nil, raw[:gcm.NonceSize()], raw[gcm.NonceSize():], nil)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidSecret, err)
	}

	return string(plain), nil
}

func settingsHaveSecrets(settings *Settings) bool {
	return eachSecret(settings, func(value string) bool {
		return value != ""
	})
}

func settingsHavePlainSecrets(settings *Settings) bool {
	return eachSecret(settings, func(value string) bool {
		return value != "" && !strings.HasPrefix(value, secretPrefix)
	})
}

func settingsHaveEncryptedSecrets(settings *Settings) bool {
	return eachSecret(settings, func(value string) bool {
		return strings.HasPrefix(value, secretPrefix)
	})
}

func eachSecret(settings *Settings, match func(string) bool) bool {
	if settings == nil {
		return false
	}

	for app := range settings.Instances {
		for idx := range settings.Instances[app] {
			item := settings.Instances[app][idx]
			if match(item.Key) || match(item.Pass) {
				return true
			}
		}
	}

	return false
}

func mapSecrets(settings *Settings, convert func(string) (string, error)) error {
	if settings == nil {
		return nil
	}

	for app := range settings.Instances {
		for idx := range settings.Instances[app] {
			item := &settings.Instances[app][idx]

			key, err := convert(item.Key)
			if err != nil {
				return err
			}

			pass, err := convert(item.Pass)
			if err != nil {
				return err
			}

			item.Key = key
			item.Pass = pass
		}
	}

	return nil
}

func encryptSettings(configFile string, settings *Settings) error {
	if !settingsHaveSecrets(settings) {
		return nil
	}

	key, err := loadOrCreateKey(configFile, true)
	if err != nil {
		return err
	}

	return mapSecrets(settings, func(value string) (string, error) {
		return encryptSecret(key, value)
	})
}

func decryptSettings(configFile string, settings *Settings) error {
	if !settingsHaveEncryptedSecrets(settings) {
		return nil
	}

	key, err := loadOrCreateKey(configFile, false)
	if err != nil {
		return err
	}

	return mapSecrets(settings, func(value string) (string, error) {
		return decryptSecret(key, value)
	})
}

func cloneForDisk(settings *Settings) *Settings {
	if settings == nil {
		return &Settings{Instances: starrs.Instances{}}
	}

	return settings.copy()
}
