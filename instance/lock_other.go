//go:build !windows

package instance

import (
	"errors"
	"os"
	"path/filepath"
)

var ErrAlreadyRunning = errors.New("une autre instance est déjà en cours d'exécution")

// Acquire (hors Windows, pour le développement/tests) : fichier de verrou exclusif.
func Acquire(name string) (func(), error) {
	p := filepath.Join(os.TempDir(), name+".lock")
	f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		if os.IsExist(err) {
			return nil, ErrAlreadyRunning
		}
		return nil, err
	}
	return func() { f.Close(); os.Remove(p) }, nil
}
