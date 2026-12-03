package config

import (
	"errors"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v2"
)

type config struct {
	Follower map[string]any `yaml:"follower"`
	Leader   map[string]any `yaml:"leader"`
}

func loadConfiguration(path string) (*config, error) {
	fileBytes, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg config

	if err = yaml.UnmarshalStrict(fileBytes, &cfg); err != nil {
		return nil, err
	}

	if cfg.Follower == nil {
		return nil, errors.New("missing follower configuration")
	}

	return &cfg, nil
}

func writeConfiguration(path string, cfg map[string]any) error {
	b, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}

	defer func() { _ = os.Remove(tmp.Name()) }()
	defer func() { _ = tmp.Close() }()

	if _, err := tmp.Write(b); err != nil {
		return err
	}

	if err := tmp.Chmod(0640); err != nil {
		return err
	}

	if err := tmp.Close(); err != nil {
		return err
	}

	return os.Rename(tmp.Name(), path)
}
