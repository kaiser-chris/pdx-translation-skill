package glossary

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kaiser-chris/pdx-translation-skill/glossaries"
)

func parse(t *testing.T, text, origin string) *Glossary {
	t.Helper()

	g, err := Parse([]byte(text), "test", "german", origin)
	if err != nil {
		t.Fatal(err)
	}

	return g
}

func TestMergeAndMatching(t *testing.T) {
	game := parse(t, `
notes: [game note]
terms:
  - {source: Party, target: Partei, case_sensitive: true}
  - {source: Interest, target: Interesse}
  - {source: Interest Group, target: Interessengruppe}
`, OriginGame)
	mod := parse(t, `
notes: [mod note]
terms:
  - {source: Party, target: Gruppe}
placeholders:
  orcish: {forms: [orkisch]}
`, OriginMod)

	g := Merge(game, mod)

	if len(g.Notes) != 2 || g.Notes[0] != "game note" {
		t.Errorf("notes: %v", g.Notes)
	}

	if party := g.Find("party"); party == nil || party.Target != "Gruppe" || party.Origin != OriginMod {
		t.Errorf("mod term does not override: %+v", party)
	}

	if len(g.Overridden) != 1 {
		t.Errorf("overridden: %+v", g.Overridden)
	}

	// Interest Group covers Interest; a separate Interest still counts.
	got := g.Matching("Interest Groups gain interest")
	if len(got) != 2 || got[0].Source != "Interest Group" {
		t.Errorf("matching: %+v", got)
	}

	if got := g.Matching("Interest Groups"); len(got) != 1 {
		t.Errorf("Interest matched inside Interest Group: %+v", got)
	}
}

func TestDuplicateTerm(t *testing.T) {
	if _, err := Parse([]byte("terms:\n  - {source: A, target: B}\n  - {source: a, target: C}\n"), "test", "german", OriginMod); err == nil {
		t.Error("duplicate source accepted")
	}
}

func TestGameGlossaryLoads(t *testing.T) {
	data, ok, err := glossaries.Game("german")
	if err != nil || !ok {
		t.Fatalf("no German game glossary: %v", err)
	}

	g, err := Parse(data, glossaries.Name("german"), "german", OriginGame)
	if err != nil {
		t.Fatal(err)
	}

	if term := g.Find("Interest Group"); term == nil || term.Target != "Interessengruppe" {
		t.Errorf("Interest Group: %+v", term)
	}

	// An avoided word must not be part of the term's own target, or every
	// correct translation would be reported.
	for _, term := range g.Terms {
		for _, avoid := range term.Avoid {
			if strings.Contains(strings.ToLower(term.Target), strings.ToLower(avoid)) {
				t.Errorf("%s: avoid %q overlaps the target %q", term.Source, avoid, term.Target)
			}
		}
	}
}

func TestAdd(t *testing.T) {
	path := filepath.Join(t.TempDir(), "german.yml")

	if _, err := Add(path, "german", &Term{Source: "Supremacy", Target: "Vorherrschaft", Avoid: []string{"Vormachtstellung"}}, false); err != nil {
		t.Fatal(err)
	}

	if _, err := Add(path, "german", &Term{Source: "Manaflow", Keep: true}, false); err != nil {
		t.Fatal(err)
	}

	if _, err := Add(path, "german", &Term{Source: "supremacy", Target: "Überlegenheit"}, false); err == nil {
		t.Error("added a duplicate without replace")
	}

	replaced, err := Add(path, "german", &Term{Source: "Supremacy", Target: "Überlegenheit"}, true)
	if err != nil || !replaced {
		t.Fatalf("replace: %v %v", replaced, err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(data), "# Mod glossary for german") {
		t.Error("template comments lost")
	}

	g, err := Load(filepath.Dir(path), "german", OriginMod)
	if err != nil {
		t.Fatal(err)
	}

	if len(g.Terms) != 2 || g.Find("Supremacy").Target != "Überlegenheit" || g.Find("Manaflow").Target != "Manaflow" {
		t.Errorf("terms after add:\n%s", data)
	}
}
