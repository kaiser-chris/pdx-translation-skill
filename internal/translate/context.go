// Package translate assembles translation batches and writes translations
// back into the mod's files.
package translate

import (
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"

	"github.com/kaiser-chris/pdx-translation-skill/internal/corpus"
	"github.com/kaiser-chris/pdx-translation-skill/internal/glossary"
	"github.com/kaiser-chris/pdx-translation-skill/internal/markup"
	"github.com/kaiser-chris/pdx-translation-skill/internal/modloc"
	"github.com/kaiser-chris/pdx-translation-skill/internal/project"
	"github.com/kaiser-chris/pdx-translation-skill/internal/state"
)

// Selection says which keys go into a batch.
type Selection struct {
	Keys []string
	// File takes the keys of files whose neutral path contains it.
	File string
	// Key takes keys matching this regular expression.
	Key *regexp.Regexp
	// Next takes up to this many keys that need work, in file order.
	Next int
	// MaxChars stops adding keys once their base texts reach this length.
	MaxChars int
	// IncludeLegacy also takes pdx-deepl translations as needing work.
	IncludeLegacy bool
	// IncludeDone takes keys regardless of their status (with File or Key).
	IncludeDone bool
}

// Options say how much context a batch gets.
type Options struct {
	Analogues int
	Similar   int
	Neighbors int
	MaxTerms  int
}

// Item is one key of a batch.
type Item struct {
	Key     string
	Kind    string
	Status  state.Status
	Source  *modloc.Entry
	Current *modloc.Entry
}

// Select picks the keys of a batch.
func Select(p *project.Project, language string, selection Selection) ([]Item, error) {
	base := p.Base()
	target := p.Mod.Language(language)

	item := func(key string) Item {
		source := base.Keys[key]
		current := target.Keys[key]

		return Item{Key: key, Kind: Kind(key), Status: state.Classify(source, current), Source: source, Current: current}
	}

	var items []Item

	if len(selection.Keys) > 0 {
		for _, key := range selection.Keys {
			if _, ok := base.Keys[key]; !ok {
				return nil, fmt.Errorf("%s has no key %s", base.Name, key)
			}

			items = append(items, item(key))
		}

		return items, nil
	}

	limit := selection.Next
	if limit <= 0 {
		limit = 25
	}

	chars := 0

	for _, key := range base.Order {
		entry := base.Keys[key]
		if selection.File != "" && !strings.Contains(entry.File.Neutral, selection.File) {
			continue
		}

		if selection.Key != nil && !selection.Key.MatchString(key) {
			continue
		}

		candidate := item(key)
		if !selection.IncludeDone && !candidate.Status.NeedsWork(selection.IncludeLegacy) {
			continue
		}

		if len(items) > 0 && (len(items) >= limit || selection.MaxChars > 0 && chars+len(entry.Text) > selection.MaxChars) {
			break
		}

		items = append(items, candidate)
		chars += len(entry.Text)
	}

	return items, nil
}

var kinds = []struct {
	pattern *regexp.Regexp
	kind    string
}{
	{regexp.MustCompile(`_desc$`), "description"},
	{regexp.MustCompile(`(_tt|_tooltip)$`), "tooltip"},
	{regexp.MustCompile(`_flavor$`), "flavor text"},
	{regexp.MustCompile(`\.t$`), "event title"},
	{regexp.MustCompile(`\.d$`), "event description"},
	{regexp.MustCompile(`\.f$`), "event flavor"},
	{regexp.MustCompile(`\.[a-z]$`), "event option (short, player voice)"},
	{regexp.MustCompile(`_(add|mult)$`), "modifier name (short, same pattern as the game's)"},
	{regexp.MustCompile(`(_name|_title|_header)$`), "name or heading"},
}

// Kind guesses what a key is from its name.
func Kind(key string) string {
	for _, k := range kinds {
		if k.pattern.MatchString(key) {
			return k.kind
		}
	}

	return "name or text"
}

// Write assembles the context of a batch as Markdown.
func Write(w io.Writer, p *project.Project, language string, items []Item, options Options) error {
	g, err := p.Glossary(language)
	if err != nil {
		return err
	}

	var c *corpus.Corpus
	if p.HasReferences() {
		c = p.Corpus(language)
	}

	base := p.Base()
	target := p.Mod.Language(language)

	var sources []string
	inBatch := map[string]bool{}
	for _, item := range items {
		sources = append(sources, item.Source.Text)
		inBatch[item.Key] = true
	}
	all := strings.Join(sources, "\n")

	fmt.Fprintf(w, "# Translation batch: %s → %s (%d keys)\n\n", base.Name, language, len(items))

	if len(g.Notes) > 0 {
		fmt.Fprintln(w, "## Style notes")
		for _, note := range g.Notes {
			fmt.Fprintf(w, "- %s\n", note)
		}
		fmt.Fprintln(w)
	}

	// Glossary: binding.
	var terms []*glossary.Term
	seen := map[*glossary.Term]bool{}
	for _, item := range items {
		for _, term := range g.Matching(markup.Strip(item.Source.Text)) {
			if !seen[term] {
				seen[term] = true
				terms = append(terms, term)
			}
		}
	}

	if len(terms) > 0 {
		fmt.Fprintln(w, "## Glossary (binding; (mod) marks the mod's own terms, the rest is the game's vocabulary)")
		for _, term := range terms {
			line := fmt.Sprintf("- %s → %s", term.Source, term.Target)
			if term.Origin == glossary.OriginMod {
				line += " (mod)"
			}
			if term.Keep {
				line += " (keep as is)"
			}
			if len(term.Forms) > 0 {
				line += " · forms: " + strings.Join(term.Forms, ", ")
			}
			if len(term.Avoid) > 0 {
				line += " · never: " + strings.Join(term.Avoid, ", ")
			}
			if term.Note != "" {
				line += " · " + term.Note
			}
			fmt.Fprintln(w, line)
		}
		fmt.Fprintln(w)
	}

	// Game terms: how the game translates names that occur in the batch.
	if c != nil {
		found := c.Terms(all)
		var lines []string
		for _, term := range found {
			if g.Matching(term.Source) != nil {
				continue
			}

			line := fmt.Sprintf("- %s → %s", term.Source, term.Targets[0])
			if len(term.Targets) > 1 {
				line += " (also: " + strings.Join(term.Targets[1:min(3, len(term.Targets))], " / ") + ")"
			}
			lines = append(lines, line)
		}

		if limit := options.MaxTerms; limit > 0 && len(lines) > limit {
			lines = lines[:limit]
		}

		if len(lines) > 0 {
			fmt.Fprintln(w, "## Game terminology (use the game's wording)")
			fmt.Fprintln(w, strings.Join(lines, "\n"))
			fmt.Fprintln(w)
		}
	}

	writeReferences(w, p, language, g, items)

	fmt.Fprintln(w, "## Keys")

	for _, item := range items {
		fmt.Fprintf(w, "\n### %s\n", item.Key)
		fmt.Fprintf(w, "kind: %s · status: %s · file: %s\n", item.Kind, item.Status, item.Source.File.Neutral)
		fmt.Fprintf(w, "source: %s\n", item.Source.Text)

		if item.Current != nil && item.Status != state.Missing && item.Status != state.Untranslated {
			label := "current"
			switch item.Status {
			case state.Legacy:
				label = "current (old machine translation, often wrong: reuse only what is right)"
			case state.Stale:
				label = "current (translation of an older source text)"
			case state.Human, state.Edited:
				label = "current (written by a person: keep unless clearly wrong)"
			}
			fmt.Fprintf(w, "%s: %s\n", label, item.Current.Text)
		}

		if c == nil {
			continue
		}

		if analogues := c.Analogues(item.Key, item.Source.Text, options.Analogues); len(analogues) > 0 {
			fmt.Fprintln(w, "same kind of key in the game:")
			for _, pair := range analogues {
				fmt.Fprintf(w, "  - %s: %s → %s\n", pair.Key, clip(pair.Source, 200), clip(pair.Target, 200))
			}
		}

		if options.Similar > 0 && len(markup.Words(item.Source.Text)) >= 3 {
			if similar := c.Similar(item.Source.Text, options.Similar, inBatch); len(similar) > 0 {
				fmt.Fprintln(w, "similar texts in the game:")
				for _, pair := range similar {
					fmt.Fprintf(w, "  - %s → %s\n", clip(pair.Source, 220), clip(pair.Target, 220))
				}
			}
		}
	}

	writeNeighbors(w, base, target, items, options.Neighbors)

	fmt.Fprintf(w, "\n## Answer\nReturn one JSON object {\"key\": \"translation\"} with every key above, save it to a file and run:\n")
	fmt.Fprintf(w, "pdx-translate apply --lang %s --input <file>\n", language)

	return nil
}

// writeReferences lists what each $key$ and concept in the batch shows in
// game, in both languages, so sentences can be built around them.
func writeReferences(w io.Writer, p *project.Project, language string, g *glossary.Glossary, items []Item) {
	var keys []string
	seen := map[string]bool{}

	for _, item := range items {
		for _, ref := range markup.Parse(item.Source.Text).References {
			if markup.IsDataReference(ref) {
				continue
			}

			if key := markup.ReferenceKey(ref); !seen[key] {
				seen[key] = true
				keys = append(keys, key)
			}
		}

		for _, key := range markup.ConceptKeys(item.Source.Text) {
			if !seen[key] {
				seen[key] = true
				keys = append(keys, key)
			}
		}
	}

	if len(keys) == 0 {
		return
	}

	fmt.Fprintln(w, "## What the references show in game")

	for _, key := range keys {
		source, _, found := p.Text(p.Config.BaseLanguage, key)
		if !found {
			fmt.Fprintf(w, "- %s: (unknown key)\n", key)

			continue
		}

		translated, _, ok := p.Text(language, key)
		if !ok {
			translated = "(no translation yet)"
		}

		line := fmt.Sprintf("- %s: %q → %q", key, clip(source, 80), clip(translated, 80))
		if placeholder, ok := g.PlaceholderFor(key); ok {
			line += " · DECLINE: may be replaced by one of: " + strings.Join(placeholder.Forms, ", ")
			if placeholder.Note != "" {
				line += " (" + placeholder.Note + ")"
			}
		} else if strings.HasPrefix(key, "concept_") {
			line += " · to decline it write [Concept('" + key + "', '<declined form>')]"
		}

		fmt.Fprintln(w, line)
	}

	fmt.Fprintln(w)
}

// writeNeighbors shows translations of nearby keys in the same files, which
// the batch should stay consistent with.
func writeNeighbors(w io.Writer, base, target *modloc.Language, items []Item, limit int) {
	if limit <= 0 {
		return
	}

	inBatch := map[string]bool{}
	files := map[*modloc.File][]int{}
	for _, item := range items {
		inBatch[item.Key] = true
		files[item.Source.File] = append(files[item.Source.File], item.Source.Line)
	}

	type neighbor struct {
		distance int
		entry    *modloc.Entry
		current  *modloc.Entry
	}

	var neighbors []neighbor
	for file, lines := range files {
		for _, entry := range file.Entries {
			if inBatch[entry.Key] {
				continue
			}

			current := target.Keys[entry.Key]
			status := state.Classify(entry, current)
			if status != state.Machine && status != state.Edited && status != state.Human {
				continue
			}

			distance := 1 << 30
			for _, line := range lines {
				distance = min(distance, abs(entry.Line-line))
			}

			neighbors = append(neighbors, neighbor{distance, entry, current})
		}
	}

	if len(neighbors) == 0 {
		return
	}

	sort.SliceStable(neighbors, func(i, j int) bool { return neighbors[i].distance < neighbors[j].distance })
	if len(neighbors) > limit {
		neighbors = neighbors[:limit]
	}

	fmt.Fprintln(w, "\n## Already translated nearby (stay consistent)")
	for _, n := range neighbors {
		fmt.Fprintf(w, "- %s: %s → %s\n", n.entry.Key, clip(n.entry.Text, 160), clip(n.current.Text, 160))
	}
}

func clip(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}

	return string(runes[:limit]) + "…"
}

func abs(value int) int {
	if value < 0 {
		return -value
	}

	return value
}
