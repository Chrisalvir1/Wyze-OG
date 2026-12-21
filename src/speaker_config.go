package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type speakerConfig struct {
	Bind, Token, Cert, Key string
}

func (p *plugin) speakerSettings(id string) (speakerConfig, error) {
	if p.value("speakerBind") != "" {
		if p.value("speakerCamera") != id {
			return speakerConfig{}, nil
		}
		return speakerConfig{p.value("speakerBind"), p.value("speakerToken"), p.value("speakerCert"), p.value("speakerKey")}, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return speakerConfig{}, err
	}
	path := filepath.Join(home, ".wyze-og-speaker", "config.json")
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return speakerConfig{}, nil
	}
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0600 || info.Size() > 4096 {
		return speakerConfig{}, errors.New("invalid private speaker configuration")
	}
	addresses, err := p.addresses()
	if err != nil || len(addresses) != 1 || addresses[id] == "" {
		return speakerConfig{}, errors.New("file-based speaker configuration requires one configured OG")
	}
	data, err := os.ReadFile(path)
	var config speakerConfig
	if err != nil || json.Unmarshal(data, &config) != nil {
		return speakerConfig{}, errors.New("could not read private speaker configuration")
	}
	return config, nil
}
