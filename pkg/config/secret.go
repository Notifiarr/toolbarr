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

	"github.com/Notifiarr/toolbarr/pkg/starrs"
	"golang.org/x/crypto/argon2"
)

const (
	secretPrefix  = "toolbarr:enc:v1:"
	secretKeyLen  = 32
	secretSaltLen = 16
	secretCheck   = "toolbarr-config-ok"
	minPassword   = 8
	argonTime     = 1
	argonMemory   = 64 * 1024
	argonThreads  = 4
)

var (
	ErrMissingConfigKey   = errors.New("config key file is missing")
	ErrInvalidConfigKey   = errors.New("config key file is invalid")
	ErrInvalidSecret      = errors.New("encrypted config value is invalid")
	ErrWrongPassword      = errors.New("config password is incorrect")
	ErrPasswordRequired   = errors.New("config password is required")
	ErrPasswordTooShort   = errors.New("config password must be at least 8 characters")
	ErrPasswordAlreadySet = errors.New("config password is already set")
	ErrPasswordNotSet     = errors.New("config password is not set")
	ErrConfigLocked       = errors.New("config is locked")
)

// LockState tells the frontend whether the config needs a password.
type LockState struct {
	NeedsUnlock bool
	NeedsSetup  bool
	HasPassword bool
}

func keyFile(configFile string) string {
	return configFile + ".key"
}

func deriveKey(password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, secretKeyLen)
}

func newSalt() ([]byte, error) {
	salt := make([]byte, secretSaltLen)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, fmt.Errorf("creating config salt: %w", err)
	}

	return salt, nil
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

func encryptSettings(key []byte, settings *Settings) error {
	if !settingsHaveSecrets(settings) {
		return nil
	}

	if len(key) != secretKeyLen {
		return ErrPasswordRequired
	}

	return mapSecrets(settings, func(value string) (string, error) {
		return encryptSecret(key, value)
	})
}

func decryptSettings(key []byte, settings *Settings) error {
	if !settingsHaveEncryptedSecrets(settings) {
		return nil
	}

	if len(key) != secretKeyLen {
		return ErrConfigLocked
	}

	return mapSecrets(settings, func(value string) (string, error) {
		return decryptSecret(key, value)
	})
}

func redactSecrets(settings *Settings) {
	_ = mapSecrets(settings, func(string) (string, error) {
		return "", nil
	})
}

func cloneForDisk(settings *Settings) *Settings {
	if settings == nil {
		return &Settings{Instances: starrs.Instances{}}
	}

	return settings.copy()
}

func loadMachineKey(configFile string) ([]byte, error) {
	path := keyFile(configFile)

	key, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%w: %s", ErrMissingConfigKey, path)
		}

		return nil, fmt.Errorf("reading config key: %s: %w", path, err)
	}

	if len(key) != secretKeyLen {
		return nil, fmt.Errorf("%w: %s", ErrInvalidConfigKey, path)
	}

	return key, nil
}

func passwordOK(password string) error {
	if len(password) < minPassword {
		return ErrPasswordTooShort
	}

	return nil
}
