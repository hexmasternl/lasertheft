package game

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

type savedTurret struct {
	ID  string `json:"id"`
	MAC string `json:"mac"`
	Settings
}

type savedData struct {
	NextID  int           `json:"nextId"`
	Turrets []savedTurret `json:"turrets"`
}

func load(path string) (savedData, error) {
	data := savedData{NextID: 1}
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return data, nil
	}
	if err != nil {
		return data, err
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		return data, fmt.Errorf("read %s: %w", path, err)
	}
	return data, nil
}

// save replaces the file atomically, because the Pi can lose power at any time.
func save(path string, data savedData) error {
	raw, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".turrets-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // No effect after a successful rename.
	_, err = tmp.Write(raw)
	if err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
