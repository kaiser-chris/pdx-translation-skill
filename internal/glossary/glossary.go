// Package glossary reads the per-language glossary: the agreed translation
// of the mod's own terms, and the $placeholders$ a translation may decline
// instead of keeping as they are.
package glossary

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// Term is the agreed translation of one source term.
type Term struct {
	// Source is the term in the base language. English plurals (s, es) are
	// matched too.
	Source string `yaml:"source"`
	// SourceForms are other spellings of the source to match.
	SourceForms []string `yaml:"source_forms,omitempty"`
	// Target is the translation. Keep, when true, means the term stays as
	// it is in the source; Target may then be left out.
	Target string `yaml:"target,omitempty"`
	Keep   bool   `yaml:"keep,omitempty"`
	// Forms are inflected forms of the target that also count, such as
	// plurals and cases. Any text containing the target or a form passes.
	Forms []string `yaml:"forms,omitempty"`
	// Avoid are translations that must not be used for this term.
	Avoid []string `yaml:"avoid,omitempty"`
	// CaseSensitive matches the source only with the same case, for terms
	// that are common words in lower case, such as Gate.
	CaseSensitive bool   `yaml:"case_sensitive,omitempty"`
	Note          string `yaml:"note,omitempty"`

	pattern *regexp.Regexp
}

// Placeholder is a $key$ whose text has to be declined in this language. A
// translation may replace the reference with one of the forms.
type Placeholder struct {
	Forms []string `yaml:"forms"`
	Note  string   `yaml:"note,omitempty"`
}

// Glossary is the glossary of one language.
type Glossary struct {
	Language string `yaml:"language"`
	// Notes are style rules for this mod in this language, shown with every
	// translation batch.
	Notes        []string               `yaml:"notes,omitempty"`
	Terms        []*Term                `yaml:"terms"`
	Placeholders map[string]Placeholder `yaml:"placeholders,omitempty"`

	Path string `yaml:"-"`
}

// Load reads the glossary of a language from a folder. A missing file is an
// empty glossary.
func Load(dir, language string) (*Glossary, error) {
	path := filepath.Join(dir, language+".yml")
	glossary := &Glossary{Language: language, Path: path, Placeholders: map[string]Placeholder{}}

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return glossary, nil
	}
	if err != nil {
		return nil, err
	}

	if err := yaml.Unmarshal(data, glossary); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	if glossary.Placeholders == nil {
		glossary.Placeholders = map[string]Placeholder{}
	}

	for i, term := range glossary.Terms {
		if term.Source == "" {
			return nil, fmt.Errorf("%s: term %d has no source", path, i+1)
		}

		if term.Keep && term.Target == "" {
			term.Target = term.Source
		}

		if term.Target == "" {
			return nil, fmt.Errorf("%s: term %q has no target (set keep: true to keep it untranslated)", path, term.Source)
		}

		term.compile()
	}

	return glossary, nil
}

func (t *Term) compile() {
	alternatives := []string{regexp.QuoteMeta(t.Source)}
	for _, form := range t.SourceForms {
		alternatives = append(alternatives, regexp.QuoteMeta(form))
	}

	expression := `\b(?:` + strings.Join(alternatives, "|") + `)(?:s|es)?\b`
	if !t.CaseSensitive {
		expression = "(?i)" + expression
	}

	t.pattern = regexp.MustCompile(expression)
}

// Matches reports whether a source text uses the term.
func (t *Term) Matches(text string) bool {
	return t.pattern.MatchString(text)
}

// Satisfied reports whether a translation uses the agreed target or one of
// its forms. Compounds count: Vorherrschaftsgesetz contains Vorherrschaft.
func (t *Term) Satisfied(text string) bool {
	lower := strings.ToLower(text)

	if strings.Contains(lower, strings.ToLower(t.Target)) {
		return true
	}

	for _, form := range t.Forms {
		if strings.Contains(lower, strings.ToLower(form)) {
			return true
		}
	}

	return false
}

// Avoided returns the avoided translations a text uses.
func (t *Term) Avoided(text string) []string {
	lower := strings.ToLower(text)

	var found []string

	for _, avoid := range t.Avoid {
		if strings.Contains(lower, strings.ToLower(avoid)) {
			found = append(found, avoid)
		}
	}

	return found
}

// Matching returns the terms a source text uses.
func (g *Glossary) Matching(text string) []*Term {
	var terms []*Term

	for _, term := range g.Terms {
		if term.Matches(text) {
			terms = append(terms, term)
		}
	}

	return terms
}

// PlaceholderFor returns the placeholder rule for a referenced key.
func (g *Glossary) PlaceholderFor(key string) (Placeholder, bool) {
	placeholder, ok := g.Placeholders[key]

	return placeholder, ok
}

// Template is the glossary file init writes for a language.
func Template(language string) string {
	return `# Glossary for ` + language + `. See references/glossary.md in the pdx-translate skill.
language: ` + language + `

# Style rules for this mod in this language, shown with every translation batch.
notes: []

# One entry per mod term. Vanilla terms come from the game and need no entry.
terms: []
#  - source: Supremacy
#    target: Vorherrschaft
#    forms: [Vorherrschaften]
#    avoid: [Vormachtstellung]
#    note: Used for the elven social law group.
#  - source: Manaflow
#    keep: true

# $keys$ whose text must be declined in this language. A translation may
# replace the reference with one of the forms instead of keeping it.
placeholders: {}
#  orcish:
#    forms: [orkisch, orkische, orkischen, orkischer, orkisches]
#    note: Adjective; decline it, or rephrase as "der Orks".
`
}
