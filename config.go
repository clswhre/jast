package main

import (
	"os"

	"go.yaml.in/yaml/v3"
)

type Config struct {
	Packages     []string `yaml:"packages"`
	WallpaperURL string   `yaml:"wallpaper_url"`
}

func loadConfig(path string) (Config, error) {
	var cfg Config
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	err = yaml.Unmarshal(data, &cfg)
	return cfg, err
}
