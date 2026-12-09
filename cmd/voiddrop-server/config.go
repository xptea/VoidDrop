package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xptea/voiddrop/internal/receiver"
)

// config is what the server keeps: whose devices count as its owner's,
// and the other devices allowed or blocked. serve reads it again when the
// other commands change it.
type config struct {
	// Owners are logins whose devices are as the server's own: they send
	// without asking, and may choose a folder. A server logged in to your
	// account needs none; a tagged one does.
	Owners  []string         `json:"owners,omitempty"`
	Devices []receiver.Known `json:"devices,omitempty"`
}

// configPath is ~/.VoidDrop/server.json, or $VOIDDROP_CONFIG.
func configPath() (string, error) {
	if p := os.Getenv("VOIDDROP_CONFIG"); p != "" {
		return p, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".VoidDrop", "server.json"), nil
}

func loadConfig() (config, error) {
	var c config
	p, err := configPath()
	if err != nil {
		return c, err
	}
	data, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	return c, json.Unmarshal(data, &c)
}

// save writes the config whole, so serve never reads half of it.
func (c config) save() error {
	p, err := configPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(p), "server-*.json.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), p)
}

func (c config) isOwner(login string) bool {
	return slices.ContainsFunc(c.Owners, func(o string) bool { return strings.EqualFold(o, login) })
}
