// Package config reads the project file, pdx-translate.json, that says where
// a mod's localization is, which languages it is translated into and where
// the game and reference mods are.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// FileName is the name of the project file, looked up from the working
// directory upwards.
const FileName = "pdx-translate.json"

// Config is a translation project.
type Config struct {
	// Mod is the mod's root folder, the one holding localization/.
	Mod string `json:"mod"`

	// BaseLanguage is the language translations are made from.
	BaseLanguage string `json:"base_language"`

	// Languages are the languages translated by this tool.
	Languages []string `json:"languages"`

	// Game is the Victoria 3 install folder. The environment variable
	// PDX_TRANSLATE_GAME overrides it. It is optional: without it the tool
	// still validates, but has no vanilla terminology to offer.
	Game string `json:"game,omitempty"`

	// References are other mod folders whose localization is used as
	// reference and for resolving keys, such as frameworks the mod uses.
	References []string `json:"references,omitempty"`

	// Glossary is the folder holding the mod's <language>.yml glossary files.
	Glossary string `json:"glossary"`

	// GameGlossary selects the game glossary layered under the mod's: empty
	// for the one built into pdx-translate, "none" for no game glossary, or
	// a folder holding <language>.yml files to use instead.
	GameGlossary string `json:"game_glossary,omitempty"`

	// Dir is the folder the project file is in; relative paths are relative
	// to it.
	Dir string `json:"-"`
}

// Find looks for the project file from start upwards.
func Find(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}

	for {
		candidate := filepath.Join(dir, FileName)
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no %s found in %s or any folder above; create one with: pdx-translate init", FileName, start)
		}

		dir = parent
	}
}

// Load reads a project file.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	config := &Config{}
	if err := json.Unmarshal(data, config); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	config.Dir = filepath.Dir(abs)

	if env := os.Getenv("PDX_TRANSLATE_GAME"); env != "" {
		config.Game = env
	}

	if config.BaseLanguage == "" {
		config.BaseLanguage = "english"
	}

	if config.Mod == "" {
		return nil, errors.New(path + ": \"mod\" is required")
	}

	if config.Glossary == "" {
		config.Glossary = "translation/glossary"
	}

	return config, nil
}

// Resolve makes a configured path absolute.
func (c *Config) Resolve(path string) string {
	if path == "" || filepath.IsAbs(path) {
		return path
	}

	return filepath.Join(c.Dir, path)
}

// HasLanguage reports whether a language is translated by the project.
func (c *Config) HasLanguage(language string) bool {
	for _, candidate := range c.Languages {
		if candidate == language {
			return true
		}
	}

	return false
}

// Default is the project file init writes.
func Default() *Config {
	return &Config{
		Mod:          "mod",
		BaseLanguage: "english",
		Languages:    []string{"german"},
		Game:         "",
		References:   nil,
		Glossary:     "translation/glossary",
	}
}

// Write saves a project file.
func (c *Config) Write(path string) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, append(data, '\n'), 0o644)
}
