// Package glossary reads the per-language glossaries: the agreed translation
// of terms, and the $placeholders$ a translation may decline instead of
// keeping as they are.
//
// There are two layers. The game glossary holds Victoria 3's own vocabulary
// and ships with the tool, so every mod uses the game's words. The mod
// glossary holds the mod's own terms and overrides game entries with the
// same source.
package glossary

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Origins of a term.
const (
	OriginGame = "game"
	OriginMod  = "mod"
)

// Term is the agreed translation of one source term.
type Term struct {
	// Source is the term in the base language. English plurals (s, es) are
	// matched too.
	Source string `yaml:"source"`
	// SourceForms are other spellings of the source to match.
	SourceForms []string `yaml:"source_forms,omitempty,flow"`
	// Target is the translation. Keep, when true, means the term stays as
	// it is in the source; Target may then be left out.
	Target string `yaml:"target,omitempty"`
	Keep   bool   `yaml:"keep,omitempty"`
	// Forms are inflected forms of the target that also count, such as
	// plurals and cases. Any text containing the target or a form passes.
	Forms []string `yaml:"forms,omitempty,flow"`
	// Avoid are translations that must not be used for this term.
	Avoid []string `yaml:"avoid,omitempty,flow"`
	// CaseSensitive matches the source only with the same case, for terms
	// that are common words in lower case, such as Gate.
	CaseSensitive bool   `yaml:"case_sensitive,omitempty"`
	Note          string `yaml:"note,omitempty"`

	// Origin is the glossary the term comes from: game or mod.
	Origin string `yaml:"-"`

	pattern *regexp.Regexp
	// stems matches the target and forms in any inflection; set for
	// inflected languages only.
	stems *regexp.Regexp
}

// Placeholder is a $key$ whose text has to be declined in this language. A
// translation may replace the reference with one of the forms.
type Placeholder struct {
	Forms []string `yaml:"forms,flow"`
	Note  string   `yaml:"note,omitempty"`
}

// Glossary is the glossary of one language.
type Glossary struct {
	Language string `yaml:"language"`
	// Notes are style rules for this language, shown with every
	// translation batch.
	Notes []string `yaml:"notes,omitempty"`
	// Inflected marks a language whose words change their endings (Polish,
	// Russian, Turkish). A translation then also satisfies a term when it
	// uses the term with other endings.
	Inflected    bool                   `yaml:"inflected,omitempty"`
	Terms        []*Term                `yaml:"terms"`
	Placeholders map[string]Placeholder `yaml:"placeholders,omitempty"`

	// Path is the file the glossary was read from; empty for an embedded or
	// merged glossary.
	Path string `yaml:"-"`
	// Overridden lists game terms a mod term replaced, after Merge.
	Overridden []Override `yaml:"-"`
}

// Override is a game term replaced by a mod term with the same source.
type Override struct {
	Game *Term
	Mod  *Term
}

// Empty returns an empty glossary.
func Empty(language string) *Glossary {
	return &Glossary{Language: language, Placeholders: map[string]Placeholder{}}
}

// Load reads the glossary of a language from a folder. A missing file is an
// empty glossary.
func Load(dir, language, origin string) (*Glossary, error) {
	path := filepath.Join(dir, language+".yml")

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		g := Empty(language)
		g.Path = path

		return g, nil
	}
	if err != nil {
		return nil, err
	}

	g, err := Parse(data, path, language, origin)
	if err != nil {
		return nil, err
	}

	g.Path = path

	return g, nil
}

// Parse reads a glossary from YAML. Name is used in error messages.
func Parse(data []byte, name, language, origin string) (*Glossary, error) {
	g := Empty(language)

	if err := yaml.Unmarshal(data, g); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}

	if g.Placeholders == nil {
		g.Placeholders = map[string]Placeholder{}
	}

	seen := map[string]bool{}

	for i, term := range g.Terms {
		if err := term.prepare(origin); err != nil {
			return nil, fmt.Errorf("%s: term %d: %w", name, i+1, err)
		}

		lower := strings.ToLower(term.Source)
		if seen[lower] {
			return nil, fmt.Errorf("%s: term %q is listed twice", name, term.Source)
		}
		seen[lower] = true
	}

	if g.Inflected {
		for _, term := range g.Terms {
			term.inflect()
		}
	}

	return g, nil
}

func (t *Term) prepare(origin string) error {
	t.Source = strings.TrimSpace(t.Source)
	if t.Source == "" {
		return errors.New("no source")
	}

	if t.Keep && t.Target == "" {
		t.Target = t.Source
	}

	if t.Target == "" {
		return fmt.Errorf("%q has no target (set keep: true to keep it untranslated)", t.Source)
	}

	t.Origin = origin
	t.compile()

	return nil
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

// Merge layers a mod glossary over the game glossary: mod terms replace game
// terms with the same source, notes of both are kept (game first), and mod
// placeholders replace game ones.
func Merge(game, mod *Glossary) *Glossary {
	merged := Empty(mod.Language)
	merged.Path = mod.Path
	merged.Notes = append(append([]string{}, game.Notes...), mod.Notes...)
	merged.Inflected = game.Inflected || mod.Inflected

	if merged.Inflected {
		for _, term := range mod.Terms {
			term.inflect()
		}
	}

	byMod := map[string]*Term{}
	for _, term := range mod.Terms {
		byMod[strings.ToLower(term.Source)] = term
	}

	merged.Terms = append(merged.Terms, mod.Terms...)

	for _, term := range game.Terms {
		if replacement, ok := byMod[strings.ToLower(term.Source)]; ok {
			merged.Overridden = append(merged.Overridden, Override{Game: term, Mod: replacement})
			continue
		}

		merged.Terms = append(merged.Terms, term)
	}

	for key, placeholder := range game.Placeholders {
		merged.Placeholders[key] = placeholder
	}
	for key, placeholder := range mod.Placeholders {
		merged.Placeholders[key] = placeholder
	}

	return merged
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

	return t.stems != nil && t.stems.MatchString(text)
}

// inflect lets the target and forms match with other endings: every word
// longer than three letters loses its last one or two letters and may end in
// any letters, so Заинтересованная группа also matches заинтересованной
// группы.
func (t *Term) inflect() {
	var alternatives []string

	for _, text := range append([]string{t.Target}, t.Forms...) {
		var words []string

		for _, word := range strings.Fields(text) {
			words = append(words, regexp.QuoteMeta(stem(word))+`[\p{L}\-]*`)
		}

		if len(words) > 0 {
			alternatives = append(alternatives, strings.Join(words, `[\s\-]+`))
		}
	}

	if len(alternatives) == 0 {
		return
	}

	t.stems = regexp.MustCompile(`(?i)(?:^|[^\p{L}])(?:` + strings.Join(alternatives, "|") + `)`)
}

// stem cuts the ending off a word: two letters from words of five letters
// or more, one from words of four, none from shorter ones.
func stem(word string) string {
	letters := []rune(word)

	switch {
	case len(letters) >= 5:
		return string(letters[:len(letters)-2])
	case len(letters) == 4:
		return string(letters[:3])
	default:
		return word
	}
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

// Matching returns the terms a source text uses, longest first. A term only
// found inside a longer one is left out: "Interest Group" does not also
// match "Interest".
func (g *Glossary) Matching(text string) []*Term {
	var terms []*Term

	for _, term := range g.Terms {
		if term.Matches(text) {
			terms = append(terms, term)
		}
	}

	sort.SliceStable(terms, func(i, j int) bool { return len(terms[i].Source) > len(terms[j].Source) })

	var kept []*Term

	residual := text
	for _, term := range terms {
		if term.Matches(residual) {
			kept = append(kept, term)
			residual = term.pattern.ReplaceAllString(residual, " ")
		}
	}

	return kept
}

// Find returns the term with a source, ignoring case.
func (g *Glossary) Find(source string) *Term {
	for _, term := range g.Terms {
		if strings.EqualFold(term.Source, source) {
			return term
		}
	}

	return nil
}

// PlaceholderFor returns the placeholder rule for a referenced key.
func (g *Glossary) PlaceholderFor(key string) (Placeholder, bool) {
	placeholder, ok := g.Placeholders[key]

	return placeholder, ok
}

// Template is the mod glossary file written for a language.
func Template(language string) string {
	return `# Mod glossary for ` + language + `. See references/glossary.md in the pdx-translate skill.
# The game's own vocabulary comes from the game glossary shipped with
# pdx-translate; entries here add the mod's terms and override game entries
# with the same source.
language: ` + language + `

# Style rules for this mod in this language, shown with every translation batch.
notes: []

# $keys$ whose text must be declined in this language. A translation may
# replace the reference with one of the forms instead of keeping it, e.g.
#   orcish:
#     forms: [orkisch, orkische, orkischen, orkischer, orkisches]
#     note: Adjective; decline it, or rephrase as "der Orks".
placeholders: {}

# One entry per mod term; add them with: pdx-translate glossary add. E.g.
#   - source: Supremacy
#     target: Vorherrschaft
#     forms: [Vorherrschaften]
#     avoid: [Vormachtstellung]
#     note: Used for the elven social law group.
#   - source: Manaflow
#     keep: true
terms: []
`
}

// Add writes a term into a glossary file, replacing an entry with the same
// source when replace is set. The file is created from the template when it
// does not exist; comments in it are kept.
func Add(path, language string, term *Term, replace bool) (replaced bool, err error) {
	if err := term.prepare(OriginMod); err != nil {
		return false, err
	}

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		data = []byte(Template(language))
	} else if err != nil {
		return false, err
	}

	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return false, fmt.Errorf("%s: %w", path, err)
	}

	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return false, fmt.Errorf("%s: not a glossary", path)
	}

	root := doc.Content[0]
	terms := mappingValue(root, "terms")
	if terms == nil {
		root.Content = append(root.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Value: "terms"},
			&yaml.Node{Kind: yaml.SequenceNode})
		terms = root.Content[len(root.Content)-1]
	}

	if terms.Kind != yaml.SequenceNode {
		return false, fmt.Errorf("%s: terms is not a list", path)
	}

	// An empty "terms: []" is written in flow style; entries read better
	// as blocks.
	terms.Style = 0

	// A kept term is written without its target, as it would be by hand.
	written := *term
	if written.Keep && written.Target == written.Source {
		written.Target = ""
	}

	var entry yaml.Node
	if err := entry.Encode(&written); err != nil {
		return false, err
	}

	for i, existing := range terms.Content {
		source := mappingValue(existing, "source")
		if source == nil || !strings.EqualFold(source.Value, term.Source) {
			continue
		}

		if !replace {
			return false, fmt.Errorf("%q is already in %s; pass --replace to change it", term.Source, path)
		}

		entry.HeadComment = existing.HeadComment
		terms.Content[i] = &entry
		replaced = true

		break
	}

	if !replaced {
		terms.Content = append(terms.Content, &entry)
	}

	var out bytes.Buffer
	encoder := yaml.NewEncoder(&out)
	encoder.SetIndent(2)
	if err := encoder.Encode(&doc); err != nil {
		return false, err
	}
	encoder.Close()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}

	return replaced, os.WriteFile(path, out.Bytes(), 0o644)
}

func mappingValue(node *yaml.Node, key string) *yaml.Node {
	if node.Kind != yaml.MappingNode {
		return nil
	}

	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return node.Content[i+1]
		}
	}

	return nil
}
