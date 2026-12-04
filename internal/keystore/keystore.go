// Package keystore keeps provider API keys in the OS keychain
// (macOS Keychain, Windows Credential Manager). Keys never touch files or logs.
package keystore

import (
	"errors"

	"github.com/zalando/go-keyring"
)

const service = "interp"

var ErrNotFound = errors.New("keystore: key not found")

func Set(provider, key string) error {
	return keyring.Set(service, provider, key)
}

func Get(provider string) (string, error) {
	k, err := keyring.Get(service, provider)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", ErrNotFound
	}
	return k, err
}

func Delete(provider string) error {
	err := keyring.Delete(service, provider)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return err
}
