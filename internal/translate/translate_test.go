package translate_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kaiser-chris/pdx-translation-skill/internal/check"
	"github.com/kaiser-chris/pdx-translation-skill/internal/project"
	"github.com/kaiser-chris/pdx-translation-skill/internal/state"
	"github.com/kaiser-chris/pdx-translation-skill/internal/translate"
)

// copyProject copies the test project to a temporary folder, since apply
// writes into it.
func copyProject(t *testing.T) string {
	t.Helper()

	target := t.TempDir()
	source := filepath.Join("..", "..", "testdata", "project")

	err := filepath.Walk(source, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		rel, _ := filepath.Rel(source, path)
		dest := filepath.Join(target, rel)

		if info.IsDir() {
			return os.MkdirAll(dest, 0o755)
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		return os.WriteFile(dest, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}

	return filepath.Join(target, "pdx-translate.json")
}

func issues(result *check.Result, name string) []check.Issue {
	var found []check.Issue
	for _, issue := range result.Issues {
		if issue.Check == name {
			found = append(found, issue)
		}
	}

	return found
}

func TestValidate(t *testing.T) {
	p, err := project.Open(copyProject(t))
	if err != nil {
		t.Fatal(err)
	}

	result, err := check.Run(p, check.Options{Languages: []string{"german"}, IncludeBase: true})
	if err != nil {
		t.Fatal(err)
	}

	if got := issues(result, "missing"); len(got) != 1 || got[0].Key != "law_test_new" {
		t.Errorf("missing: %+v", got)
	}

	if got := issues(result, "orphan"); len(got) != 1 || got[0].Key != "old_key" {
		t.Errorf("orphan: %+v", got)
	}

	markup := issues(result, "markup")
	keys := map[string]bool{}
	for _, issue := range markup {
		keys[issue.Key] = true
	}

	// $orcish$ dropped without a declined form, and an extra #! closing.
	if !keys["law_test_enforced_desc"] || !keys["test_bold"] {
		t.Errorf("markup issues: %+v", markup)
	}

	if got := issues(result, "avoid"); len(got) != 1 || got[0].Key != "law_test_supremacy" {
		t.Errorf("avoid: %+v", got)
	}

	if result.Statuses["german"][state.Legacy] != 2 {
		t.Errorf("statuses: %v", result.Statuses["german"])
	}
}

func TestApply(t *testing.T) {
	configPath := copyProject(t)

	p, err := project.Open(configPath)
	if err != nil {
		t.Fatal(err)
	}

	outcomes, err := translate.Apply(p, "german", map[string]string{
		"lawgroup_test_hegemony": "Orkische Hegemonie",
		"law_test_enforced_desc": "Die soziale Hegemonie der orkischen [Concept('concept_culture', 'Kultur')] wird durchgesetzt.",
		"law_test_new":           "Ein ganz neues Gesetz",
		"law_test_supremacy":     "Elfische Vorherrschaft",
		"test_bold":              "Warte #v 10 Tage.",
	}, translate.ApplyOptions{})
	if err != nil {
		t.Fatal(err)
	}

	written := map[string]bool{}
	for _, outcome := range outcomes {
		written[outcome.Key] = outcome.Written
	}

	if !written["lawgroup_test_hegemony"] || !written["law_test_enforced_desc"] || !written["law_test_new"] {
		t.Errorf("expected writes: %+v", outcomes)
	}

	if written["law_test_supremacy"] {
		t.Error("overwrote a human translation without --overwrite-locked")
	}

	if written["test_bold"] {
		t.Error("wrote a translation with unbalanced #format")
	}

	data, err := os.ReadFile(filepath.Join(filepath.Dir(configPath), "mod", "localization", "german", "test_l_german.yml"))
	if err != nil {
		t.Fatal(err)
	}

	content := string(data)
	if !strings.HasPrefix(content, "\xef\xbb\xbf") {
		t.Error("byte order mark lost")
	}

	// The new key goes right after the key before it in the source.
	if !strings.Contains(content, "law_test_supremacy: \"Elfische Vormachtstellung\"\n law_test_new: \"Ein ganz neues Gesetz\" #loc:") {
		t.Errorf("new key not inserted in order:\n%s", content)
	}

	reopened, err := project.Open(configPath)
	if err != nil {
		t.Fatal(err)
	}

	base := reopened.Base()
	german := reopened.Mod.Language("german")
	for _, key := range []string{"lawgroup_test_hegemony", "law_test_new"} {
		if status := state.Classify(base.Keys[key], german.Keys[key]); status != state.Machine {
			t.Errorf("%s: status %s after apply", key, status)
		}
	}
}

func TestContext(t *testing.T) {
	p, err := project.Open(copyProject(t))
	if err != nil {
		t.Fatal(err)
	}

	items, err := translate.Select(p, "german", translate.Selection{Next: 10, IncludeLegacy: true})
	if err != nil {
		t.Fatal(err)
	}

	if len(items) != 3 {
		t.Fatalf("selected %d keys, want the 2 legacy and 1 missing", len(items))
	}

	var out bytes.Buffer
	if err := translate.Write(&out, p, "german", items, translate.Options{Neighbors: 5}); err != nil {
		t.Fatal(err)
	}

	text := out.String()
	for _, want := range []string{
		"- orcish: \"Orkish\" → \"Orkisch\" · DECLINE",
		"[Concept('concept_culture', '<declined form>')]",
		"### law_test_new",
		"pdx-translate apply --lang german",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("context lacks %q:\n%s", want, text)
		}
	}
}
