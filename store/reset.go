package store

import (
	"errors"
	"os"
	"path/filepath"
)

// Only the session process writes settings.json. Keep a one-shot request
// beside it so an active session cannot overwrite a reset from the window.
func resetPath(path string) string { return filepath.Join(filepath.Dir(path), "reset-server.pending") }

func RequestServerReset(path string) error {
	if path == "" {
		return errors.New("путь к настройкам не задан")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	f, err := os.OpenFile(resetPath(path), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if errors.Is(err, os.ErrExist) && ServerResetPending(path) {
		return nil
	}
	if err != nil {
		return err
	}
	return f.Close()
}

func ServerResetPending(path string) bool {
	if path == "" {
		return false
	}
	info, err := os.Lstat(resetPath(path))
	return err == nil && info.Mode().IsRegular()
}

// Called under the session lock, before consulting the last candidate.
// Only acknowledge after the change is durable, including across relaunch.
func (s *Store) ApplyServerReset() error {
	if !ServerResetPending(s.path) {
		return nil
	}
	if err := s.ForgetServer(); err != nil {
		return err
	}
	return os.Remove(resetPath(s.path))
}
