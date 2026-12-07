// Package logger écrit les logs dans un fichier (avec rotation simple)
// et, si une console est disponible, à l'écran.
package logger

import (
	"io"
	"log"
	"os"
	"path/filepath"
)

const maxSize = 5 * 1024 * 1024 // 5 Mo

// New ouvre <dir>/notifications.log. Le fichier précédent est archivé en .1 au-delà de 5 Mo.
func New(dir string) (*log.Logger, io.Closer, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, nil, err
	}
	path := filepath.Join(dir, "notifications.log")
	if st, err := os.Stat(path); err == nil && st.Size() > maxSize {
		_ = os.Remove(path + ".1")
		_ = os.Rename(path, path+".1")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, nil, err
	}
	// Le fichier est en premier : une erreur d'écriture sur la console
	// (application sans fenêtre) n'empêche jamais l'écriture dans le fichier.
	w := io.MultiWriter(f, os.Stdout)
	return log.New(w, "", log.Ldate|log.Ltime), f, nil
}
