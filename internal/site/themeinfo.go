package site

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// ThemeInfo is exposed to templates as .Site.Theme. It is loaded from an
// optional theme.json in a custom theme directory.
type ThemeInfo struct {
	Name        string         `json:"name"`
	Version     string         `json:"version"`
	Author      string         `json:"author"`
	Description string         `json:"description"`
	Config      map[string]any `json:"config"`
}

func loadThemeInfo(cfg *Config) (ThemeInfo, error) {
	info := ThemeInfo{
		Name:        "default",
		Version:     "1",
		Author:      "Mdssg",
		Description: "Mdssg embedded theme",
	}
	path := cfg.ThemePath()
	if path == "" {
		return info, nil
	}

	info.Name = filepath.Base(path)
	if name := cfg.Theme; name != "" && !isEmbeddedTheme(name) {
		info.Name = name
	}

	data, err := os.ReadFile(filepath.Join(path, "theme.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return info, nil
		}
		return info, fmt.Errorf("read theme metadata: %w", err)
	}
	var meta ThemeInfo
	if err := json.Unmarshal(data, &meta); err != nil {
		return info, fmt.Errorf("parse %s/theme.json: %w", path, err)
	}
	if meta.Name != "" {
		info.Name = meta.Name
	}
	if meta.Version != "" {
		info.Version = meta.Version
	}
	if meta.Author != "" {
		info.Author = meta.Author
	}
	if meta.Description != "" {
		info.Description = meta.Description
	}
	info.Config = meta.Config
	return info, nil
}
