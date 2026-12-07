//go:build windows

// Package instance empêche l'exécution simultanée de deux instances.
package instance

import (
	"errors"
	"syscall"
	"unsafe"
)

const errorAlreadyExists = 183

// Acquire crée un mutex Windows nommé. Il est libéré automatiquement par le
// système à la fin du processus (même en cas de plantage).
func Acquire(name string) (release func(), err error) {
	k32 := syscall.NewLazyDLL("kernel32.dll")
	createMutex := k32.NewProc("CreateMutexW")
	closeHandle := k32.NewProc("CloseHandle")

	namePtr, err := syscall.UTF16PtrFromString(`Local\` + name)
	if err != nil {
		return nil, err
	}
	h, _, callErr := createMutex.Call(0, 0, uintptr(unsafe.Pointer(namePtr)))
	if h == 0 {
		return nil, callErr
	}
	if en, ok := callErr.(syscall.Errno); ok && en == errorAlreadyExists {
		closeHandle.Call(h)
		return nil, ErrAlreadyRunning
	}
	return func() { closeHandle.Call(h) }, nil
}

// ErrAlreadyRunning est renvoyée si une autre instance tourne déjà.
var ErrAlreadyRunning = errors.New("une autre instance est déjà en cours d'exécution")
