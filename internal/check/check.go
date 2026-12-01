// Package check validates a mod's localization: the base language on its
// own, and every translation against it.
package check

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/kaiser-chris/pdx-translation-skill/internal/glossary"
	"github.com/kaiser-chris/pdx-translation-skill/internal/markup"
	"github.com/kaiser-chris/pdx-translation-skill/internal/modloc"
	"github.com/kaiser-chris/pdx-translation-skill/internal/project"
	"github.com/kaiser-chris/pdx-translation-skill/internal/state"
)

// Severity of an issue.
type Severity int

const (
	Info Severity = iota
	Warning
	Error
)

func (s Severity) String() string {
	switch s {
	case Error:
		return "error"
	case Warning:
		return "warning"
	}

	return "info"
}

// ParseSeverity reads a severity name.
func ParseSeverity(name string) (Severity, error) {
	switch strings.ToLower(name) {
	case "error", "e":
		return Error, nil
	case "warning", "warn", "w":
		return Warning, nil
	case "info", "i", "all":
		return Info, nil
	}

	return Info, fmt.Errorf("unknown severity %q (error, warning, info)", name)
}

// Check names, with what each one means. Reports use the descriptions.
var Checks = map[string]string{
	"parse":        "The file has a line the game reads on a best guess or not at all.",
	"bom":          "The file has no UTF-8 byte order mark; the game ignores it.",
	"header":       "The l_<language>: header does not match the language in the file name.",
	"duplicate":    "The key is defined twice in the mod; only the first is used.",
	"reference":    "A $key$ or concept the base text uses exists nowhere in the mod, the game or the references.",
	"missing":      "The key has no translation; the game shows the raw key.",
	"orphan":       "The translation has a key the base language no longer has.",
	"untranslated": "The translation is still the base language text.",
	"stale":        "The base text changed since the key was translated.",
	"legacy":       "Translated by pdx-deepl one key at a time, without context. Candidate for retranslation.",
	"markup":       "The translation does not keep the base text's $references$, [expressions], @icons! or #format codes#!.",
	"linebreak":    "The translation has a different number of \\n line breaks.",
	"quotes":       "The translation has unescaped quotes; write \\\" or typographic quotes.",
	"glossary":     "The base text uses a glossary term, but the translation does not use its agreed translation.",
	"avoid":        "The translation uses a word the glossary says to avoid.",
	"length":       "The translation is much longer or shorter than the base text, which can overflow the interface.",
}

// Issue is one problem.
type Issue struct {
	Severity Severity `json:"-"`
	Level    string   `json:"severity"`
	Check    string   `json:"check"`
	Language string   `json:"language"`
	File     string   `json:"file,omitempty"`
	Line     int      `json:"line,omitempty"`
	Key      string   `json:"key,omitempty"`
	Message  string   `json:"message"`
	Source   string   `json:"source,omitempty"`
	Target   string   `json:"target,omitempty"`
}

// Options narrow a validation.
type Options struct {
	// Languages to check; the base language is checked whenever it is
	// listed or IncludeBase is set.
	Languages   []string
	IncludeBase bool
	// File keeps only files whose neutral path contains it.
	File string
	// Key keeps only keys matching this regular expression.
	Key *regexp.Regexp
}

// Result is a validation.
type Result struct {
	Languages []string
	Keys      int
	Issues    []Issue
	// Statuses counts the translation status of every key per language.
	Statuses map[string]map[state.Status]int
}

// Count returns the number of issues of a severity.
func (r *Result) Count(severity Severity) int {
	count := 0

	for _, issue := range r.Issues {
		if issue.Severity == severity {
			count++
		}
	}

	return count
}

type checker struct {
	project *project.Project
	options Options
	result  *Result
}

// Run validates a project.
func Run(p *project.Project, options Options) (*Result, error) {
	c := &checker{project: p, options: options, result: &Result{Statuses: map[string]map[state.Status]int{}}}

	base := p.Base()
	if len(base.Files) == 0 {
		return nil, fmt.Errorf("the mod has no %s localization files", p.Config.BaseLanguage)
	}

	for _, key := range base.Order {
		if c.keepKey(base.Keys[key]) {
			c.result.Keys++
		}
	}

	if options.IncludeBase {
		c.result.Languages = append(c.result.Languages, p.Config.BaseLanguage)
		c.files(base)
		c.base(base)
	}

	for _, language := range options.Languages {
		g, err := p.Glossary(language)
		if err != nil {
			return nil, err
		}

		c.result.Languages = append(c.result.Languages, language)
		target := p.Mod.Language(language)
		c.files(target)
		c.translation(base, target, g)
	}

	sort.SliceStable(c.result.Issues, func(i, j int) bool {
		a, b := c.result.Issues[i], c.result.Issues[j]
		if a.Language != b.Language {
			return a.Language < b.Language
		}
		if a.File != b.File {
			return a.File < b.File
		}

		return a.Line < b.Line
	})

	return c.result, nil
}

func (c *checker) keepFile(file *modloc.File) bool {
	return c.options.File == "" || strings.Contains(file.Neutral, c.options.File)
}

func (c *checker) keepKey(entry *modloc.Entry) bool {
	if entry == nil || !c.keepFile(entry.File) {
		return false
	}

	return c.options.Key == nil || c.options.Key.MatchString(entry.Key)
}

func (c *checker) add(severity Severity, check string, language string, entry *modloc.Entry, format string, args ...any) *Issue {
	issue := Issue{
		Severity: severity,
		Level:    severity.String(),
		Check:    check,
		Language: language,
		Message:  fmt.Sprintf(format, args...),
	}

	if entry != nil {
		issue.File = entry.File.Rel
		issue.Line = entry.Line
		issue.Key = entry.Key
	}

	c.result.Issues = append(c.result.Issues, issue)

	return &c.result.Issues[len(c.result.Issues)-1]
}

// files checks what is wrong with the files of a language themselves.
func (c *checker) files(language *modloc.Language) {
	for _, file := range language.Files {
		if !c.keepFile(file) {
			continue
		}

		at := func(severity Severity, check string, line int, key, format string, args ...any) {
			c.result.Issues = append(c.result.Issues, Issue{
				Severity: severity, Level: severity.String(), Check: check, Language: language.Name,
				File: file.Rel, Line: line, Key: key, Message: fmt.Sprintf(format, args...),
			})
		}

		if !file.HasBOM {
			at(Error, "bom", 1, "", "no UTF-8 byte order mark; the game does not read this file")
		}

		if file.HeaderLanguage != "" && file.HeaderLanguage != language.Name {
			at(Error, "header", 1, "", "header is l_%s: but the file name says %s", file.HeaderLanguage, language.Name)
		}

		for _, warning := range file.Warnings {
			at(Warning, "parse", warning.Line, warning.Key, "%s", warning.Message)
		}
	}

	for _, entry := range language.Duplicates {
		if !c.keepKey(entry) {
			continue
		}

		first := language.Keys[entry.Key]
		c.add(Warning, "duplicate", language.Name, entry, "already defined in %s:%d", first.File.Rel, first.Line)
	}
}

// base checks the base language: references to keys that exist nowhere.
func (c *checker) base(base *modloc.Language) {
	if !c.project.HasReferences() {
		return
	}

	reference := c.project.Reference(base.Name)

	known := func(key string) bool {
		if _, ok := base.Keys[key]; ok {
			return true
		}

		_, ok := reference.Get(key)

		return ok
	}

	for _, key := range base.Order {
		entry := base.Keys[key]
		if !c.keepKey(entry) {
			continue
		}

		seen := map[string]bool{}

		for _, ref := range markup.Parse(entry.Text).References {
			if markup.IsDataReference(ref) {
				continue
			}

			name := markup.ReferenceKey(ref)
			if !seen[name] && !known(name) {
				c.add(Warning, "reference", base.Name, entry, "$%s$ is not a key in the mod, the game or the references", name)
			}
			seen[name] = true
		}

		for _, concept := range markup.ConceptKeys(entry.Text) {
			if !seen[concept] && !known(concept) {
				c.add(Warning, "reference", base.Name, entry, "concept %s is not a key in the mod, the game or the references", concept)
			}
			seen[concept] = true
		}
	}
}

var cjk = map[string]bool{"simp_chinese": true, "japanese": true, "korean": true}

// translation checks a translation against the base language.
func (c *checker) translation(base, target *modloc.Language, g *glossary.Glossary) {
	statuses := map[state.Status]int{}
	c.result.Statuses[target.Name] = statuses

	for _, key := range base.Order {
		source := base.Keys[key]
		if !c.keepKey(source) {
			continue
		}

		translated := target.Keys[key]
		status := state.Classify(source, translated)
		statuses[status]++

		switch status {
		case state.Missing:
			issue := c.add(Error, "missing", target.Name, source, "no %s translation", target.Name)
			issue.File = modloc.Translate(source.File.Rel, base.Name, target.Name)
			issue.Line = 0
			issue.Source = source.Text

			continue
		case state.Untranslated:
			c.add(Warning, "untranslated", target.Name, translated, "still the %s text", base.Name).Source = source.Text
		case state.Stale:
			issue := c.add(Warning, "stale", target.Name, translated, "the %s text changed since this was translated", base.Name)
			issue.Source, issue.Target = source.Text, translated.Text
		case state.Legacy:
			c.add(Info, "legacy", target.Name, translated, "machine translated by pdx-deepl without context")
		}

		c.compare(source, translated, target.Name, g)
	}

	for _, key := range target.Order {
		entry := target.Keys[key]
		if _, ok := base.Keys[key]; !ok && c.keepFile(entry.File) {
			c.add(Warning, "orphan", target.Name, entry, "%s has no such key any more", base.Name)
		}
	}
}

// compare checks one translation against its source.
func (c *checker) compare(source, translated *modloc.Entry, language string, g *glossary.Glossary) {
	sourceTokens := markup.Parse(source.Text)
	targetTokens := markup.Parse(translated.Text)

	issue := func(severity Severity, check, format string, args ...any) {
		i := c.add(severity, check, language, translated, format, args...)
		i.Source, i.Target = source.Text, translated.Text
	}

	// References: a declinable placeholder may be replaced by one of its forms.
	missing, extra := markup.Diff(sourceTokens.References, targetTokens.References)
	var stillMissing []string

	for _, ref := range missing {
		if placeholder, ok := g.PlaceholderFor(markup.ReferenceKey(ref)); ok && containsAny(translated.Text, placeholder.Forms) {
			continue
		}

		stillMissing = append(stillMissing, ref)
	}

	if len(stillMissing) > 0 {
		issue(Error, "markup", "missing %s", strings.Join(stillMissing, " "))
	}

	if len(extra) > 0 {
		issue(Error, "markup", "added %s, which the source does not have", strings.Join(extra, " "))
	}

	missing, extra = markup.Diff(conceptNormalized(sourceTokens.Scripted), conceptNormalized(targetTokens.Scripted))
	if len(missing) > 0 {
		issue(Error, "markup", "missing %s", strings.Join(missing, " "))
	}

	if len(extra) > 0 {
		issue(Error, "markup", "added %s, which the source does not have", strings.Join(extra, " "))
	}

	missing, extra = markup.Diff(sourceTokens.Icons, targetTokens.Icons)
	if len(missing)+len(extra) > 0 {
		issue(Error, "markup", "icons differ: missing [%s], added [%s]", strings.Join(missing, " "), strings.Join(extra, " "))
	}

	if len(targetTokens.Formats) != targetTokens.Closes && len(sourceTokens.Formats) == sourceTokens.Closes {
		issue(Error, "markup", "%d #format codes but %d #! closing them", len(targetTokens.Formats), targetTokens.Closes)
	}

	missing, extra = markup.Diff(sourceTokens.Formats, targetTokens.Formats)
	if len(missing)+len(extra) > 0 {
		issue(Warning, "markup", "#format codes differ: missing [%s], added [%s]", strings.Join(missing, " "), strings.Join(extra, " "))
	}

	if sourceTokens.LineBreaks != targetTokens.LineBreaks {
		issue(Warning, "linebreak", "%d \\n in the source, %d in the translation", sourceTokens.LineBreaks, targetTokens.LineBreaks)
	}

	if markup.UnescapedQuotes(translated.Text) > 0 && markup.UnescapedQuotes(source.Text) == 0 {
		issue(Warning, "quotes", "unescaped \" in the translation")
	}

	// The glossary is checked on the visible words only, so a term inside a
	// $reference$ does not count.
	visibleSource := markup.Strip(source.Text)

	for _, term := range g.Matching(visibleSource) {
		if !term.Satisfied(translated.Text) {
			// The game itself is not fully consistent, so its terms are hints.
			severity := Warning
			if term.Origin == glossary.OriginGame {
				severity = Info
			}

			issue(severity, "glossary", "%q should be translated as %q (%s glossary)", term.Source, term.Target, term.Origin)
		}

		// Avoided words are looked for in the visible text only: a key such as
		// $concept_magic_technologies$ must not count as the word "Technologie".
		if avoided := term.Avoided(markup.Strip(translated.Text)); len(avoided) > 0 {
			issue(Warning, "avoid", "uses %s for %q; the %s glossary says %q", strings.Join(avoided, ", "), term.Source, term.Origin, term.Target)
		}
	}

	c.length(source.Text, translated.Text, language, issue)
}

// length compares whole texts, markup included, so a declined placeholder
// written out in the translation does not count as added length.
func (c *checker) length(source, target, language string, issue func(Severity, string, string, ...any)) {
	sourceLength := utf8.RuneCountInString(source)
	targetLength := utf8.RuneCountInString(target)

	// Short names grow a lot in some languages without being a problem.
	if sourceLength < 4 || targetLength == 0 || abs(targetLength-sourceLength) <= 10 {
		return
	}

	ratio := float64(targetLength) / float64(sourceLength)
	upper, lower := 2.5, 0.4

	if sourceLength <= 40 {
		upper = 2.0
	}

	if cjk[language] {
		upper, lower = 1.5, 0
	}

	switch {
	case ratio > upper:
		issue(Warning, "length", "%.1f× as long as the source (%d vs %d characters)", ratio, targetLength, sourceLength)
	case ratio < lower:
		issue(Warning, "length", "only %.1f× as long as the source (%d vs %d characters)", ratio, targetLength, sourceLength)
	}
}

var conceptCall = regexp.MustCompile(`^\[Concept\(\s*'([A-Za-z0-9_]+)'\s*,\s*'[^']*'\s*\)\]$`)

// conceptNormalized treats [concept_x] and [Concept('concept_x', 'text')] as
// the same, since a translation may need the second to decline the concept.
func conceptNormalized(expressions []string) []string {
	out := make([]string, len(expressions))

	for i, expression := range expressions {
		if match := conceptCall.FindStringSubmatch(expression); match != nil {
			out[i] = "[" + match[1] + "]"
		} else {
			out[i] = expression
		}
	}

	return out
}

func containsAny(text string, forms []string) bool {
	lower := strings.ToLower(text)

	for _, form := range forms {
		if form != "" && strings.Contains(lower, strings.ToLower(form)) {
			return true
		}
	}

	return false
}

// CheckEntry validates one proposed translation, for apply. It returns the
// issues of severity warning and above.
func CheckEntry(p *project.Project, language string, source *modloc.Entry, text string) ([]Issue, error) {
	g, err := p.Glossary(language)
	if err != nil {
		return nil, err
	}

	c := &checker{project: p, result: &Result{}}
	file := &modloc.File{Rel: modloc.Translate(source.File.Rel, p.Config.BaseLanguage, language), Language: language}
	c.compare(source, &modloc.Entry{Key: source.Key, Text: text, File: file, Line: source.Line}, language, g)

	return c.result.Issues, nil
}

func abs(value int) int {
	if value < 0 {
		return -value
	}

	return value
}
