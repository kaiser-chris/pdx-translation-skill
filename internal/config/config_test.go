package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindInTranslationFolder(t *testing.T) {
	repo := t.TempDir()
	nested := filepath.Join(repo, "mod", "localization")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo, Folder), 0o755); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(repo, Folder, FileName)
	if err := os.WriteFile(path, []byte(`{"mod": "../mod"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, start := range []string{repo, nested, filepath.Join(repo, Folder)} {
		found, err := Find(start)
		if err != nil || found != path {
			t.Errorf("from %s: %s, %v", start, found, err)
		}
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Resolve(cfg.Mod); got != filepath.Join(repo, "mod") {
		t.Errorf("mod resolves to %s", got)
	}
	if got := cfg.Name(); got != filepath.Base(repo) {
		t.Errorf("name is %s", got)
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
