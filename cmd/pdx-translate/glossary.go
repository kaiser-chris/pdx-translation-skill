package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/kaiser-chris/pdx-translation-skill/internal/glossary"
	"github.com/kaiser-chris/pdx-translation-skill/internal/project"
)

const glossaryUsage = `usage: pdx-translate glossary <show|init|add> [flags]

  show   print the glossary a batch uses: the game glossary with the mod's
         glossary layered over it (--layer game|mod|all, --match "<text>")
  init   create the mod glossary file of a language from the template
  add    add or (--replace) change a term in the mod glossary`

func runGlossary(args []string) int {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		fmt.Println(glossaryUsage)
		return 2
	}

	switch args[0] {
	case "show":
		return runGlossaryShow(args[1:])
	case "init":
		return runGlossaryInit(args[1:])
	case "add":
		return runGlossaryAdd(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "unknown glossary command %q\n\n%s\n", args[0], glossaryUsage)
		return 2
	}
}

// glossaryLanguage opens the project and settles the language.
func glossaryLanguage(configPath, language string) (*project.Project, string, int) {
	p, code := openLanguage(configPath, language)
	if p == nil {
		return nil, "", code
	}

	if language == "" || language == "all" {
		language = p.Config.Languages[0]
	}

	return p, language, 0
}

func runGlossaryShow(args []string) int {
	flags := flag.NewFlagSet("glossary show", flag.ExitOnError)
	configPath := flags.String("config", "", "project file")
	language := flags.String("lang", "", "target language")
	layer := flags.String("layer", "all", "game, mod or all (the merged glossary batches use)")
	match := flags.String("match", "", "only the terms a source text uses")
	flags.Parse(args)

	p, lang, code := glossaryLanguage(*configPath, *language)
	if p == nil {
		return code
	}

	var (
		g   *glossary.Glossary
		err error
	)

	switch *layer {
	case "game":
		g, err = p.GameGlossary(lang)
	case "mod":
		g, err = p.ModGlossary(lang)
	case "all":
		g, err = p.Glossary(lang)
	default:
		return fail("--layer must be game, mod or all")
	}
	if err != nil {
		return fail("%v", err)
	}

	terms := g.Terms
	if *match != "" {
		terms = g.Matching(*match)
	}

	modPath := p.ModGlossaryPath(lang)
	modState := "exists"
	if _, err := os.Stat(modPath); errors.Is(err, os.ErrNotExist) {
		modState = "not created yet: pdx-translate glossary init --lang " + lang
	}

	game := "built in"
	switch p.Config.GameGlossary {
	case "":
	case "none":
		game = "off"
	default:
		game = p.Config.Resolve(p.Config.GameGlossary)
	}

	fmt.Printf("# Glossary %s (layer %s): %d terms\n", lang, *layer, len(terms))
	fmt.Printf("game glossary: %s · mod glossary: %s (%s)\n", game, modPath, modState)

	if *match == "" && len(g.Notes) > 0 {
		fmt.Println("\n## Notes")
		for _, note := range g.Notes {
			fmt.Printf("- %s\n", note)
		}
	}

	if len(terms) > 0 {
		fmt.Println("\n## Terms")
		for _, term := range terms {
			fmt.Println(termLine(term))
		}
	}

	if *match == "" && len(g.Placeholders) > 0 {
		fmt.Println("\n## Placeholders (may be declined)")
		for key, placeholder := range g.Placeholders {
			line := fmt.Sprintf("- $%s$: %s", key, strings.Join(placeholder.Forms, ", "))
			if placeholder.Note != "" {
				line += " · " + placeholder.Note
			}
			fmt.Println(line)
		}
	}

	if len(g.Overridden) > 0 && *match == "" {
		fmt.Println("\n## Game terms the mod glossary overrides")
		for _, o := range g.Overridden {
			fmt.Printf("- %s: game %q → mod %q\n", o.Game.Source, o.Game.Target, o.Mod.Target)
		}
	}

	return 0
}

func termLine(term *glossary.Term) string {
	line := fmt.Sprintf("- [%s] %s → %s", term.Origin, term.Source, term.Target)
	if term.Keep {
		line += " (keep)"
	}
	if len(term.SourceForms) > 0 {
		line += " · also: " + strings.Join(term.SourceForms, ", ")
	}
	if len(term.Forms) > 0 {
		line += " · forms: " + strings.Join(term.Forms, ", ")
	}
	if len(term.Avoid) > 0 {
		line += " · never: " + strings.Join(term.Avoid, ", ")
	}
	if term.CaseSensitive {
		line += " · case-sensitive"
	}
	if term.Note != "" {
		line += " · " + term.Note
	}

	return line
}

func runGlossaryInit(args []string) int {
	flags := flag.NewFlagSet("glossary init", flag.ExitOnError)
	configPath := flags.String("config", "", "project file")
	language := flags.String("lang", "all", "target language, or all")
	flags.Parse(args)

	p, err := project.Open(*configPath)
	if err != nil {
		return fail("%v", err)
	}

	languages, err := p.Languages(*language)
	if err != nil {
		return fail("%v", err)
	}

	for _, lang := range languages {
		path := p.ModGlossaryPath(lang)
		if _, err := os.Stat(path); err == nil {
			fmt.Printf("%s exists\n", path)
			continue
		}

		if err := os.MkdirAll(p.Config.Resolve(p.Config.Glossary), 0o755); err != nil {
			return fail("%v", err)
		}

		if err := os.WriteFile(path, []byte(glossary.Template(lang)), 0o644); err != nil {
			return fail("%v", err)
		}

		fmt.Printf("created %s\n", path)
	}

	return 0
}

func runGlossaryAdd(args []string) int {
	flags := flag.NewFlagSet("glossary add", flag.ExitOnError)
	configPath := flags.String("config", "", "project file")
	language := flags.String("lang", "", "target language")
	source := flags.String("source", "", "the term in the base language (required)")
	target := flags.String("target", "", "its translation (required unless --keep)")
	keep := flags.Bool("keep", false, "the term stays untranslated")
	sourceForms := flags.String("source-forms", "", "other spellings of the source, comma separated")
	forms := flags.String("forms", "", "inflected forms of the target that also count, comma separated")
	avoid := flags.String("avoid", "", "translations that must not be used, comma separated")
	caseSensitive := flags.Bool("case-sensitive", false, "match the source only with the same case")
	note := flags.String("note", "", "a note for translators")
	replace := flags.Bool("replace", false, "replace an existing entry with the same source")
	flags.Parse(args)

	p, lang, code := glossaryLanguage(*configPath, *language)
	if p == nil {
		return code
	}

	term := &glossary.Term{
		Source:        *source,
		SourceForms:   splitList(*sourceForms),
		Target:        *target,
		Keep:          *keep,
		Forms:         splitList(*forms),
		Avoid:         splitList(*avoid),
		CaseSensitive: *caseSensitive,
		Note:          *note,
	}

	if *keep && *target == *source {
		term.Target = ""
	}

	path := p.ModGlossaryPath(lang)

	replaced, err := glossary.Add(path, lang, term, *replace)
	if err != nil {
		return fail("%v", err)
	}

	verb := "added"
	if replaced {
		verb = "replaced"
	}

	fmt.Printf("%s %q in %s\n", verb, term.Source, path)

	if game, err := p.GameGlossary(lang); err == nil {
		if existing := game.Find(term.Source); existing != nil && !strings.EqualFold(existing.Target, term.Target) {
			fmt.Printf("note: this overrides the game glossary, which has %q → %q\n", existing.Source, existing.Target)
		}
	}

	return 0
}
