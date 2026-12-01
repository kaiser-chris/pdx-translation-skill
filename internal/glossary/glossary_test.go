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

func TestGameGlossariesLoad(t *testing.T) {
	languages := glossaries.Languages()
	if len(languages) < 10 {
		t.Fatalf("game glossaries: %v", languages)
	}

	german := loadGame(t, "german")
	if term := german.Find("Interest Group"); term == nil || term.Target != "Interessengruppe" {
		t.Errorf("Interest Group: %+v", term)
	}

	for _, language := range languages {
		g := loadGame(t, language)
		if g.Language != language {
			t.Errorf("%s: language is %q", language, g.Language)
		}

		if inflected := language == "polish" || language == "russian" || language == "turkish"; g.Inflected != inflected {
			t.Errorf("%s: inflected is %v", language, g.Inflected)
		}

		// Every language covers the game's core vocabulary.
		for _, source := range []string{"Interest Group", "Pop", "Law", "Technology", "Diplomatic Play", "War Goal"} {
			if g.Find(source) == nil {
				t.Errorf("%s: no entry for %s", language, source)
			}
		}

		for _, term := range g.Terms {
			// A form that contains the target adds nothing; one equal to
			// it is a copy mistake.
			for _, form := range term.Forms {
				if strings.EqualFold(form, term.Target) {
					t.Errorf("%s: %s: form %q repeats the target", language, term.Source, form)
				}
			}

			// An avoided word must not be part of the term's own target, or
			// every correct translation would be reported.
			for _, avoid := range term.Avoid {
				if strings.Contains(strings.ToLower(term.Target), strings.ToLower(avoid)) {
					t.Errorf("%s: %s: avoid %q overlaps the target %q", language, term.Source, avoid, term.Target)
				}
			}
		}
	}
}

func loadGame(t *testing.T, language string) *Glossary {
	t.Helper()

	data, ok, err := glossaries.Game(language)
	if err != nil || !ok {
		t.Fatalf("no %s game glossary: %v", language, err)
	}

	g, err := Parse(data, glossaries.Name(language), language, OriginGame)
	if err != nil {
		t.Fatal(err)
	}

	return g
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

func TestInflected(t *testing.T) {
	g, err := Parse([]byte("inflected: true\nterms:\n  - {source: Interest Group, target: Заинтересованная группа}\n  - {source: Law, target: Prawo}\n"), "test", "russian", OriginGame)
	if err != nil {
		t.Fatal(err)
	}

	group, law := g.Find("Interest Group"), g.Find("Law")

	if !group.Satisfied("Поддержка заинтересованной группы растёт") {
		t.Error("declined form not accepted")
	}
	if group.Satisfied("Группа граждан") {
		t.Error("a part of the term was accepted")
	}
	if !law.Satisfied("zgodnie z prawem") {
		t.Error("declined short word not accepted")
	}
	if law.Satisfied("poprawka") {
		t.Error("stem matched inside another word")
	}

	plain, err := Parse([]byte("terms:\n  - {source: Law, target: Prawo}\n"), "test", "polish", OriginGame)
	if err != nil {
		t.Fatal(err)
	}
	if plain.Find("Law").Satisfied("zgodnie z prawem") {
		t.Error("stems used without inflected")
	}
}
