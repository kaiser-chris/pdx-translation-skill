// Package config reads the project file, pdx-translate.json, that says where
// a mod's localization is and which languages it is translated into, and the
// user's settings, which say where things are on this computer, such as the
// game.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// FileName is the name of the project file. It is looked up from the working
// directory upwards, in each folder and in its translation/ subfolder.
const FileName = "pdx-translate.json"

// Folder is the subfolder of a mod repository that holds the project file,
// the glossaries and the report.
const Folder = "translation"

// GameEnv is the environment variable that overrides the game folder.
const GameEnv = "PDX_TRANSLATE_GAME"

// Config is a translation project. The project file is shared with
// everyone working on the mod, so it holds no paths of one computer.
type Config struct {
	// Mod is the mod's root folder, the one holding localization/.
	Mod string `json:"mod"`

	// BaseLanguage is the language translations are made from.
	BaseLanguage string `json:"base_language"`

	// Languages are the languages translated by this tool.
	Languages []string `json:"languages"`

	// Game is the Victoria 3 install folder. It belongs in the user's
	// settings; a value here is only used when the settings and
	// PDX_TRANSLATE_GAME have none. It is optional: without it the tool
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

	// File is the project file.
	File string `json:"-"`

	// Dir is the mod repository: the project file's folder, or the folder
	// above it when the file is in translation/. Relative paths in the file
	// are relative to it.
	Dir string `json:"-"`
}

// Find looks for the project file from start upwards. In each folder, the
// file itself wins over one in the folder's translation/ subfolder.
func Find(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}

	for {
		for _, candidate := range []string{filepath.Join(dir, FileName), filepath.Join(dir, Folder, FileName)} {
			if _, err := os.Stat(candidate); err == nil {
				return candidate, nil
			}
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no %s found in %s or any folder above (or their %s/ folders); create one with: pdx-translate init", FileName, start, Folder)
		}

		dir = parent
	}
}

// Root is the mod repository a project file in dir belongs to: dir itself,
// or the folder above it when dir is translation/.
func Root(dir string) string {
	if filepath.Base(dir) == Folder {
		return filepath.Dir(dir)
	}

	return dir
}

// Load reads a project file, and the game folder from the environment or
// the user's settings.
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

	config.File = abs
	config.Dir = Root(filepath.Dir(abs))

	if game := GameFolder(); game != "" {
		config.Game = game
	}

	if config.BaseLanguage == "" {
		config.BaseLanguage = "english"
	}

	if config.Mod == "" {
		return nil, errors.New(path + ": \"mod\" is required")
	}

	if config.Glossary == "" {
		config.Glossary = Folder + "/glossary"
	}

	return config, nil
}

// GameFolder is the game folder from PDX_TRANSLATE_GAME or, without it, from
// the user's settings; empty when neither has one.
func GameFolder() string {
	if env := os.Getenv(GameEnv); env != "" {
		return env
	}

	settings, _, err := LoadSettings()
	if err != nil {
		return ""
	}

	return settings.Game
}

// Resolve makes a configured path absolute.
func (c *Config) Resolve(path string) string {
	if path == "" || filepath.IsAbs(path) {
		return path
	}

	return filepath.Join(c.Dir, path)
}

// Name is the name of the mod repository.
func (c *Config) Name() string {
	return filepath.Base(c.Dir)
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
		Glossary:     Folder + "/glossary",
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

// Settings are the user's own settings, the same for every project on this
// computer. They are kept outside any repository.
type Settings struct {
	// Game is the Victoria 3 install folder.
	Game string `json:"game,omitempty"`
}

// SettingsPath is the settings file: pdx-translate/settings.json in the
// user's configuration folder (%AppData% on Windows, ~/.config on Linux,
// ~/Library/Application Support on macOS).
func SettingsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(dir, "pdx-translate", "settings.json"), nil
}

// LoadSettings reads the user's settings and returns them with the file's
// path. A missing file is empty settings.
func LoadSettings() (*Settings, string, error) {
	path, err := SettingsPath()
	if err != nil {
		return nil, "", err
	}

	settings := &Settings{}

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return settings, path, nil
	}
	if err != nil {
		return nil, path, err
	}

	if err := json.Unmarshal(data, settings); err != nil {
		return nil, path, fmt.Errorf("%s: %w", path, err)
	}

	return settings, path, nil
}

// Save writes the user's settings to path.
func (s *Settings) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, append(data, '\n'), 0o644)
}
