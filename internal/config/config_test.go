package config

import (
	"os"
	"path/filepath"
	"testing"
)

// isolate points the user's settings and the environment at a temporary
// folder.
func isolate(t *testing.T) {
	t.Helper()

	home := t.TempDir()
	t.Setenv("APPDATA", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("HOME", home)
	t.Setenv(GameEnv, "")
}

func TestFindInTranslationFolder(t *testing.T) {
	isolate(t)

	repo := t.TempDir()
	nested := filepath.Join(repo, "mod", "localization")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo, Folder), 0o755); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(repo, Folder, FileName)
	if err := os.WriteFile(path, []byte(`{"mod": "mod"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, start := range []string{repo, nested, filepath.Join(repo, Folder)} {
		found, err := Find(start)
		if err != nil || found != path {
			t.Errorf("from %s: %s, %v", start, found, err)
		}
	}

	// Paths are relative to the repository, not to translation/.
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Dir != repo || cfg.Name() != filepath.Base(repo) {
		t.Errorf("repository is %s (%s)", cfg.Dir, cfg.Name())
	}
	if got := cfg.Resolve(cfg.Mod); got != filepath.Join(repo, "mod") {
		t.Errorf("mod resolves to %s", got)
	}
	if got := cfg.Resolve(cfg.Glossary); got != filepath.Join(repo, Folder, "glossary") {
		t.Errorf("glossary resolves to %s", got)
	}

	// A project file in the folder itself wins.
	root := filepath.Join(repo, FileName)
	if err := os.WriteFile(root, []byte(`{"mod": "mod"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if found, _ := Find(repo); found != root {
		t.Errorf("found %s, want %s", found, root)
	}
}

func TestGameFolder(t *testing.T) {
	isolate(t)

	repo := t.TempDir()
	path := filepath.Join(repo, FileName)
	if err := os.WriteFile(path, []byte(`{"mod": "mod", "game": "from-project"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	game := func() string {
		cfg, err := Load(path)
		if err != nil {
			t.Fatal(err)
		}

		return cfg.Game
	}

	if got := game(); got != "from-project" {
		t.Errorf("without settings: %q", got)
	}

	settings, settingsPath, err := LoadSettings()
	if err != nil {
		t.Fatal(err)
	}
	settings.Game = "C:/Games/Victoria 3"
	if err := settings.Save(settingsPath); err != nil {
		t.Fatal(err)
	}

	if got := game(); got != "C:/Games/Victoria 3" {
		t.Errorf("with settings: %q", got)
	}

	t.Setenv(GameEnv, "from-env")
	if got := game(); got != "from-env" {
		t.Errorf("with %s: %q", GameEnv, got)
	}
}
