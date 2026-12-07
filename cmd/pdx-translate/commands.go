package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strings"

	"github.com/kaiser-chris/pdx-translation-skill/internal/corpus"
	"github.com/kaiser-chris/pdx-translation-skill/internal/markup"
	"github.com/kaiser-chris/pdx-translation-skill/internal/project"
	"github.com/kaiser-chris/pdx-translation-skill/internal/state"
	"github.com/kaiser-chris/pdx-translation-skill/internal/translate"
)

// noteGame tells on stderr when the game folder is not set or not found:
// the tool then works without the game's terminology and examples.
func noteGame(p *project.Project) {
	game := p.Config.Game
	if game == "" {
		fmt.Fprintln(os.Stderr, "note: no game folder set, so there are no game references; set it with: pdx-translate settings --game <Victoria 3 folder>")

		return
	}

	if _, err := os.Stat(p.Config.Resolve(game)); err != nil {
		fmt.Fprintf(os.Stderr, "note: game folder %s not found, so there are no game references; fix it with: pdx-translate settings --game <Victoria 3 folder>\n", game)
	}
}

func openLanguage(configPath, language string) (*project.Project, int) {
	p, err := project.Open(configPath)
	if err != nil {
		return nil, fail("%v", err)
	}

	noteGame(p)

	if language == "" || language == "all" {
		if len(p.Config.Languages) != 1 {
			return nil, fail("--lang is required (one of %v)", p.Config.Languages)
		}
		language = p.Config.Languages[0]
	}

	if !p.Config.HasLanguage(language) {
		return nil, fail("language %q is not in the project's languages %v", language, p.Config.Languages)
	}

	return p, 0
}

func runContext(args []string) int {
	flags := flag.NewFlagSet("context", flag.ExitOnError)
	configPath := flags.String("config", "", "project file")
	language := flags.String("lang", "", "target language")
	keys := flags.String("keys", "", "these keys, comma separated")
	file := flags.String("file", "", "keys of files whose path contains this")
	key := flags.String("key", "", "keys matching this regular expression")
	next := flags.Int("next", 20, "take up to this many keys that need work")
	maxChars := flags.Int("max-chars", 5000, "stop adding keys once their source texts reach this many characters")
	legacy := flags.Bool("include-legacy", false, "also take pdx-deepl translations (legacy-mt) as needing work")
	all := flags.Bool("all", false, "take keys whatever their status (with --file or --key)")
	analogues := flags.Int("analogues", 3, "game keys of the same shape to show per key")
	similar := flags.Int("similar", 2, "similar game texts to show per key")
	neighbors := flags.Int("neighbors", 8, "translated keys nearby to show")
	maxTerms := flags.Int("max-terms", 40, "game terms to show at most")
	flags.Parse(args)

	p, code := openLanguage(*configPath, *language)
	if p == nil {
		return code
	}

	lang := *language
	if lang == "" {
		lang = p.Config.Languages[0]
	}

	selection := translate.Selection{
		Keys: splitList(*keys), File: *file, Next: *next, MaxChars: *maxChars,
		IncludeLegacy: *legacy, IncludeDone: *all,
	}

	if *key != "" {
		var err error
		if selection.Key, err = regexp.Compile(*key); err != nil {
			return fail("--key: %v", err)
		}
	}

	items, err := translate.Select(p, lang, selection)
	if err != nil {
		return fail("%v", err)
	}

	if len(items) == 0 {
		fmt.Println("nothing to translate: no selected key needs work. Use --include-legacy to retranslate pdx-deepl lines, or --all with --file/--key.")

		return 0
	}

	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	err = translate.Write(out, p, lang, items, translate.Options{
		Analogues: *analogues, Similar: *similar, Neighbors: *neighbors, MaxTerms: *maxTerms,
	})
	if err != nil {
		return fail("%v", err)
	}

	return 0
}

func runApply(args []string) int {
	flags := flag.NewFlagSet("apply", flag.ExitOnError)
	configPath := flags.String("config", "", "project file")
	language := flags.String("lang", "", "target language")
	input := flags.String("input", "-", "JSON file with {\"key\": \"translation\"}, or - for stdin")
	force := flags.Bool("force", false, "write translations even when they have errors")
	overwrite := flags.Bool("overwrite-locked", false, "replace translations written or edited by a person")
	dryRun := flags.Bool("dry-run", false, "check only, write nothing")
	flags.Parse(args)

	p, code := openLanguage(*configPath, *language)
	if p == nil {
		return code
	}

	lang := *language
	if lang == "" {
		lang = p.Config.Languages[0]
	}

	var data []byte
	var err error
	if *input == "-" {
		data, err = io.ReadAll(os.Stdin)
	} else {
		data, err = os.ReadFile(*input)
	}
	if err != nil {
		return fail("%v", err)
	}

	data = []byte(strings.TrimPrefix(string(data), "\xef\xbb\xbf"))

	translations := map[string]string{}
	if err := json.Unmarshal(data, &translations); err != nil {
		return fail("input must be a JSON object of strings {\"key\": \"translation\"}: %v", err)
	}

	outcomes, err := translate.Apply(p, lang, translations, translate.ApplyOptions{
		Force: *force, OverwriteLocked: *overwrite, DryRun: *dryRun,
	})
	if err != nil {
		return fail("%v", err)
	}

	written, rejected, warned := 0, 0, 0
	for _, outcome := range outcomes {
		if outcome.Written {
			written++
		} else {
			rejected++
		}

		if !outcome.Written || len(outcome.Issues) > 0 {
			verdict := "written"
			if !outcome.Written {
				verdict = "REJECTED: " + outcome.Reason
			}
			fmt.Printf("%s: %s\n", outcome.Key, verdict)

			for _, issue := range outcome.Issues {
				fmt.Printf("  %s %s - %s\n", strings.ToUpper(issue.Level[:1]), issue.Check, issue.Message)
				warned++
			}
		}
	}

	action := "wrote"
	if *dryRun {
		action = "would write"
	}

	fmt.Printf("%s %d of %d translations, rejected %d, %d issues listed above.\n", action, written, len(outcomes), rejected, warned)

	if rejected > 0 {
		fmt.Println("fix the rejected keys and apply them again; only those keys need to be in the next input.")

		return 1
	}

	return 0
}

func runLookup(args []string) int {
	flags := flag.NewFlagSet("lookup", flag.ExitOnError)
	configPath := flags.String("config", "", "project file")
	language := flags.String("lang", "", "target language")
	key := flags.String("key", "", "search keys matching this regular expression instead of text")
	inTarget := flags.Bool("target", false, "search the translations instead of the source texts")
	modOnly := flags.Bool("mod", false, "search only the mod")
	gameOnly := flags.Bool("game", false, "search only the game and references")
	limit := flags.Int("limit", 15, "results at most")
	positional := parseInterspersed(flags, args)

	query := strings.Join(positional, " ")
	if query == "" && *key == "" {
		return fail("give a text to search for, or --key <regex>")
	}

	p, code := openLanguage(*configPath, *language)
	if p == nil {
		return code
	}

	lang := *language
	if lang == "" {
		lang = p.Config.Languages[0]
	}

	var sources []*corpus.Corpus
	var names []string

	if !*modOnly && p.HasReferences() {
		sources = append(sources, p.Corpus(lang))
		names = append(names, "game")
	}

	if !*gameOnly {
		sources = append(sources, modCorpus(p, lang))
		names = append(names, "mod")
	}

	var pattern *regexp.Regexp
	if *key != "" {
		var err error
		if pattern, err = regexp.Compile(*key); err != nil {
			return fail("--key: %v", err)
		}
	}

	for i, c := range sources {
		var found []corpus.Pair
		if pattern != nil {
			for _, pair := range c.Pairs {
				if pattern.MatchString(pair.Key) && (query == "" || strings.Contains(strings.ToLower(pair.Source+pair.Target), strings.ToLower(query))) {
					found = append(found, pair)
				}
			}
			sort.SliceStable(found, func(a, b int) bool { return len(found[a].Source) < len(found[b].Source) })
			if len(found) > *limit {
				found = found[:*limit]
			}
		} else {
			found = c.Search(query, *inTarget, *limit)
		}

		fmt.Printf("## %s (%d shown)\n", names[i], len(found))
		for _, pair := range found {
			origin := ""
			if pair.Origin != "" && pair.Origin != "Victoria 3" {
				origin = " [" + pair.Origin + "]"
			}
			fmt.Printf("%s%s\n  src: %s\n  %s: %s\n", pair.Key, origin, clipText(pair.Source, 300), lang, clipText(pair.Target, 300))
		}
	}

	return 0
}

// modCorpus pairs the mod's base texts with their translations, labelling
// each with its status.
func modCorpus(p *project.Project, language string) *corpus.Corpus {
	c := corpus.New()
	base := p.Base()
	target := p.Mod.Language(language)

	for _, key := range base.Order {
		current, ok := target.Keys[key]
		if !ok {
			continue
		}

		status := state.Classify(base.Keys[key], current)
		c.Add(corpus.Pair{Key: key, Source: base.Keys[key].Text, Target: current.Text, Origin: string(status)})
	}

	return c
}

func runTerms(args []string) int {
	flags := flag.NewFlagSet("terms", flag.ExitOnError)
	configPath := flags.String("config", "", "project file")
	language := flags.String("lang", "", "target language")
	minCount := flags.Int("min", 3, "occurrences at least")
	limit := flags.Int("limit", 80, "terms at most")
	showAll := flags.Bool("all", false, "include terms that already have a glossary entry or are game terms")
	flags.Parse(args)

	p, code := openLanguage(*configPath, *language)
	if p == nil {
		return code
	}

	lang := *language
	if lang == "" {
		lang = p.Config.Languages[0]
	}

	g, err := p.Glossary(lang)
	if err != nil {
		return fail("%v", err)
	}

	var game *corpus.Corpus
	if p.HasReferences() {
		game = p.Corpus(lang)
	}

	type candidate struct {
		phrase string
		count  int
		keys   []string
	}

	counts := map[string]*candidate{}
	base := p.Base()

	for _, key := range base.Order {
		for _, phrase := range capitalizedPhrases(base.Keys[key].Text) {
			lower := strings.ToLower(phrase)
			c := counts[lower]
			if c == nil {
				c = &candidate{phrase: phrase}
				counts[lower] = c
			}
			c.count++
			if len(c.keys) < 2 {
				c.keys = append(c.keys, key)
			}
		}
	}

	var list []*candidate
	for _, c := range counts {
		if c.count < *minCount {
			continue
		}

		known := g.Matching(c.phrase) != nil
		isGame := game != nil && game.IsTerm(c.phrase)
		if !*showAll && (known || isGame) {
			continue
		}

		list = append(list, c)
	}

	sort.Slice(list, func(i, j int) bool {
		if list[i].count != list[j].count {
			return list[i].count > list[j].count
		}
		return list[i].phrase < list[j].phrase
	})

	if len(list) > *limit {
		list = list[:*limit]
	}

	fmt.Printf("## Mod terms without a glossary entry (%s), by occurrences\n", lang)
	for _, c := range list {
		fmt.Printf("- %s ×%d (e.g. %s)\n", c.phrase, c.count, strings.Join(c.keys, ", "))
	}

	// Placeholders used as adjectives before a noun need declining in many
	// languages.
	placeholders := attributivePlaceholders(p)
	fmt.Printf("\n## $placeholders$ used before nouns (candidates for glossary placeholders)\n")
	for _, ph := range placeholders {
		marker := ""
		if _, ok := g.PlaceholderFor(ph.key); ok {
			marker = " (in glossary)"
		}
		fmt.Printf("- %s = %q, ×%d before a noun%s\n", ph.key, ph.text, ph.count, marker)
	}

	fmt.Println("\nNext: look up how the mod currently renders each term (pdx-translate lookup --mod --lang " + lang + " \"<term>\"), decide one translation, add it to the glossary.")

	return 0
}

var sentenceEnd = regexp.MustCompile(`[.!?:]\s+|\\n|^`)

// capitalizedPhrases returns runs of capitalized words that do not start a
// sentence: names, mostly.
func capitalizedPhrases(text string) []string {
	var phrases []string

	for _, sentence := range sentenceEnd.Split(markup.Strip(text), -1) {
		words := strings.Fields(sentence)
		var run []string

		flush := func() {
			if len(run) > 0 && len(run) <= 3 {
				phrases = append(phrases, strings.Join(run, " "))
			}
			run = nil
		}

		for i, word := range words {
			clean := strings.Trim(word, ".,;:!?()\"'“”„")
			if i == 0 || clean == "" || !isCapitalized(clean) || corpus.IsStopWord(clean) {
				flush()
				continue
			}

			run = append(run, clean)
			if clean != word {
				flush()
			}
		}

		flush()
	}

	return phrases
}

func isCapitalized(word string) bool {
	r := []rune(word)

	return len(r) > 1 && r[0] >= 'A' && r[0] <= 'Z'
}

type placeholderUse struct {
	key   string
	text  string
	count int
}

var beforeNoun = regexp.MustCompile(`\$([a-z0-9_]+)\$ [A-Z][a-z]`)

func attributivePlaceholders(p *project.Project) []placeholderUse {
	counts := map[string]int{}
	base := p.Base()

	for _, key := range base.Order {
		for _, match := range beforeNoun.FindAllStringSubmatch(base.Keys[key].Text, -1) {
			counts[match[1]]++
		}
	}

	var uses []placeholderUse
	for key, count := range counts {
		text, _, ok := p.Text(p.Config.BaseLanguage, key)
		if !ok || len(strings.Fields(text)) > 2 || strings.ContainsAny(text, "$[") {
			continue
		}

		uses = append(uses, placeholderUse{key, text, count})
	}

	sort.Slice(uses, func(i, j int) bool {
		if uses[i].count != uses[j].count {
			return uses[i].count > uses[j].count
		}
		return uses[i].key < uses[j].key
	})

	return uses
}

func clipText(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}

	return string(runes[:limit]) + "…"
}

func runPrune(args []string) int {
	flags := flag.NewFlagSet("prune", flag.ExitOnError)
	configPath := flags.String("config", "", "project file")
	language := flags.String("lang", "", "target language")
	file := flags.String("file", "", "only files whose path contains this")
	dryRun := flags.Bool("dry-run", false, "list the keys, remove nothing")
	flags.Parse(args)

	p, code := openLanguage(*configPath, *language)
	if p == nil {
		return code
	}

	lang := *language
	if lang == "" {
		lang = p.Config.Languages[0]
	}

	if lang == p.Config.BaseLanguage {
		return fail("%s is the base language; it has no orphaned keys", lang)
	}

	result, err := translate.Prune(p, lang, translate.PruneOptions{File: *file, DryRun: *dryRun})
	if err != nil {
		return fail("%v", err)
	}

	current := ""
	for _, key := range result.Keys {
		if key.File != current {
			current = key.File
			fmt.Println(current)
		}

		by := "person"
		if key.Marker != "" {
			by = key.Marker
		}

		fmt.Printf("  :%d %s (%s) - %s\n", key.Line, key.Key, by, clipText(key.Text, 80))
	}

	removed, deleted := "removed", "deleted"
	if *dryRun {
		removed, deleted = "would remove", "would delete"
	}

	for _, name := range result.DeletedFiles {
		fmt.Printf("%s %s: nothing but orphaned keys, and no %s file\n", deleted, name, p.Config.BaseLanguage)
	}

	fmt.Printf("%s %d orphaned keys from %s (keys %s no longer has).\n", removed, len(result.Keys), lang, p.Config.BaseLanguage)

	return 0
}
