// Package project ties the configuration, the mod's localization, the game's
// and reference mods' localization and the glossaries together.
package project

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/localization"

	"github.com/kaiser-chris/pdx-translation-skill/glossaries"
	"github.com/kaiser-chris/pdx-translation-skill/internal/config"
	"github.com/kaiser-chris/pdx-translation-skill/internal/corpus"
	"github.com/kaiser-chris/pdx-translation-skill/internal/glossary"
	"github.com/kaiser-chris/pdx-translation-skill/internal/modloc"
)

// Project is a loaded translation project.
type Project struct {
	Config *config.Config
	Mod    *modloc.Tree

	references *folders.Set
	refLoc     map[string]*localization.Localization
	glossaries map[string]*glossary.Glossary
	corpora    map[string]*corpus.Corpus
}

// Open loads a project from its configuration file; an empty path looks for
// it from the working directory upwards.
func Open(path string) (*Project, error) {
	if path == "" {
		found, err := config.Find(".")
		if err != nil {
			return nil, err
		}
		path = found
	}

	cfg, err := config.Load(path)
	if err != nil {
		return nil, err
	}

	root := filepath.Join(cfg.Resolve(cfg.Mod), "localization")
	if _, err := os.Stat(root); err != nil {
		return nil, fmt.Errorf("mod localization folder %s: %w", root, err)
	}

	tree, err := modloc.Read(root)
	if err != nil {
		return nil, err
	}

	return &Project{
		Config:     cfg,
		Mod:        tree,
		refLoc:     map[string]*localization.Localization{},
		glossaries: map[string]*glossary.Glossary{},
		corpora:    map[string]*corpus.Corpus{},
	}, nil
}

// Base is the mod's base language.
func (p *Project) Base() *modloc.Language {
	return p.Mod.Language(p.Config.BaseLanguage)
}

// HasReferences reports whether the game or a reference mod is configured
// and found.
func (p *Project) HasReferences() bool {
	return len(p.referenceSet().Roots()) > 0
}

func (p *Project) referenceSet() *folders.Set {
	if p.references != nil {
		return p.references
	}

	var sources []folders.Source

	if game := p.Config.Resolve(p.Config.Game); game != "" {
		if _, err := os.Stat(game); err == nil {
			sources = append(sources, folders.Source{Name: "Victoria 3", Path: game})
		}
	}

	for _, reference := range p.Config.References {
		path := p.Config.Resolve(reference)
		if _, err := os.Stat(path); err == nil {
			sources = append(sources, folders.Source{Path: path})
		}
	}

	p.references = folders.Open(sources)

	return p.references
}

// Reference returns the game's and reference mods' localization of a
// language. It is empty when none are configured.
func (p *Project) Reference(language string) *localization.Localization {
	if loc, ok := p.refLoc[language]; ok {
		return loc
	}

	loc := localization.Load(p.referenceSet(), language)
	p.refLoc[language] = loc

	return loc
}

// Corpus returns the index of the game's and reference mods' texts that
// exist in both the base language and a target language.
func (p *Project) Corpus(language string) *corpus.Corpus {
	if c, ok := p.corpora[language]; ok {
		return c
	}

	c := corpus.Build(p.Reference(p.Config.BaseLanguage), p.Reference(language))
	p.corpora[language] = c

	return c
}

// Glossary returns the glossary of a language: the mod glossary layered over
// the game glossary.
func (p *Project) Glossary(language string) (*glossary.Glossary, error) {
	if g, ok := p.glossaries[language]; ok {
		return g, nil
	}

	game, err := p.GameGlossary(language)
	if err != nil {
		return nil, err
	}

	mod, err := p.ModGlossary(language)
	if err != nil {
		return nil, err
	}

	g := glossary.Merge(game, mod)
	p.glossaries[language] = g

	return g, nil
}

// ModGlossary returns the mod's own glossary of a language; empty when the
// file does not exist yet.
func (p *Project) ModGlossary(language string) (*glossary.Glossary, error) {
	return glossary.Load(p.Config.Resolve(p.Config.Glossary), language, glossary.OriginMod)
}

// ModGlossaryPath is the file of the mod glossary of a language.
func (p *Project) ModGlossaryPath(language string) string {
	return filepath.Join(p.Config.Resolve(p.Config.Glossary), language+".yml")
}

// GameGlossary returns the game glossary of a language, as configured.
func (p *Project) GameGlossary(language string) (*glossary.Glossary, error) {
	switch source := p.Config.GameGlossary; source {
	case "none":
		return glossary.Empty(language), nil
	case "":
		data, ok, err := glossaries.Game(language)
		if err != nil {
			return nil, err
		}
		if !ok {
			return glossary.Empty(language), nil
		}

		return glossary.Parse(data, glossaries.Name(language), language, glossary.OriginGame)
	default:
		return glossary.Load(p.Config.Resolve(source), language, glossary.OriginGame)
	}
}

// Text looks a key up in the mod first and then the references.
func (p *Project) Text(language, key string) (string, string, bool) {
	if entry, ok := p.Mod.Language(language).Keys[key]; ok {
		return entry.Text, "mod", true
	}

	if text, ok := p.Reference(language).Get(key); ok {
		return text.Text, text.Source, true
	}

	return "", "", false
}

// Languages returns the configured target languages, or the one asked for.
func (p *Project) Languages(only string) ([]string, error) {
	if only == "" || only == "all" {
		return p.Config.Languages, nil
	}

	if !p.Config.HasLanguage(only) {
		return nil, fmt.Errorf("language %q is not in the project's languages %v", only, p.Config.Languages)
	}

	return []string{only}, nil
}
