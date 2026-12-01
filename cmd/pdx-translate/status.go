package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/kaiser-chris/pdx-translation-skill/internal/config"
	"github.com/kaiser-chris/pdx-translation-skill/internal/glossary"
	"github.com/kaiser-chris/pdx-translation-skill/internal/project"
	"github.com/kaiser-chris/pdx-translation-skill/internal/state"
)

func runInit(args []string) int {
	flags := flag.NewFlagSet("init", flag.ExitOnError)
	mod := flags.String("mod", "mod", "the mod's root folder, holding localization/")
	languages := flags.String("lang", "german", "target languages, comma separated")
	game := flags.String("game", "", "the Victoria 3 install folder")
	references := flags.String("references", "", "reference mod folders, comma separated")
	root := flags.Bool("root", false, "write "+config.FileName+" into this folder instead of "+config.Folder+"/")
	flags.Parse(args)

	for _, existing := range []string{config.FileName, filepath.Join(config.Folder, config.FileName)} {
		if _, err := os.Stat(existing); err == nil {
			return fail("%s already exists", existing)
		}
	}

	dir := config.Folder
	if *root {
		dir = "."
	}

	// Paths in the project file are relative to its folder; the flags are
	// relative to this one.
	relative := func(path string) string {
		if path == "" || filepath.IsAbs(path) || *root {
			return path
		}

		return filepath.ToSlash(filepath.Join("..", path))
	}

	absDir, err := filepath.Abs(dir)
	if err != nil {
		return fail("%v", err)
	}

	cfg := config.Default()
	cfg.Mod = relative(*mod)
	cfg.Languages = splitList(*languages)
	cfg.Game = relative(*game)
	cfg.Glossary = config.DefaultGlossary(absDir)
	for _, reference := range splitList(*references) {
		cfg.References = append(cfg.References, relative(reference))
	}

	glossaryDir := filepath.Join(dir, cfg.Glossary)
	if err := os.MkdirAll(glossaryDir, 0o755); err != nil {
		return fail("%v", err)
	}

	path := filepath.Join(dir, config.FileName)
	if err := cfg.Write(path); err != nil {
		return fail("%v", err)
	}

	for _, language := range cfg.Languages {
		file := filepath.Join(glossaryDir, language+".yml")
		if _, err := os.Stat(file); errors.Is(err, os.ErrNotExist) {
			if err := os.WriteFile(file, []byte(glossary.Template(language)), 0o644); err != nil {
				return fail("%v", err)
			}
		}
	}

	fmt.Printf("created %s and glossaries in %s\n", filepath.ToSlash(path), filepath.ToSlash(glossaryDir))

	return 0
}

func runStatus(args []string) int {
	flags := flag.NewFlagSet("status", flag.ExitOnError)
	configPath := flags.String("config", "", "project file")
	language := flags.String("lang", "all", "language, or all")
	list := flags.String("list", "", "list the keys with these statuses, comma separated: "+statusNames())
	file := flags.String("file", "", "only files whose path contains this")
	byFile := flags.Bool("by-file", false, "show the counts per file")
	asJSON := flags.Bool("json", false, "write JSON")
	limit := flags.Int("limit", 200, "keys to list at most")
	flags.Parse(args)

	p, err := project.Open(*configPath)
	if err != nil {
		return fail("%v", err)
	}

	languages, err := p.Languages(*language)
	if err != nil {
		return fail("%v", err)
	}

	wanted := map[state.Status]bool{}
	for _, name := range splitList(*list) {
		wanted[state.Status(name)] = true
	}

	type fileCounts struct {
		File   string               `json:"file"`
		Counts map[state.Status]int `json:"counts"`
	}

	type languageStatus struct {
		Language string                    `json:"language"`
		Counts   map[state.Status]int      `json:"counts"`
		Files    []fileCounts              `json:"files,omitempty"`
		Keys     map[state.Status][]string `json:"keys,omitempty"`
	}

	base := p.Base()
	var results []languageStatus

	for _, lang := range languages {
		target := p.Mod.Language(lang)
		result := languageStatus{Language: lang, Counts: map[state.Status]int{}, Keys: map[state.Status][]string{}}
		perFile := map[string]map[state.Status]int{}
		var fileOrder []string

		for _, key := range base.Order {
			entry := base.Keys[key]
			if *file != "" && !strings.Contains(entry.File.Neutral, *file) {
				continue
			}

			status := state.Classify(entry, target.Keys[key])
			result.Counts[status]++

			if perFile[entry.File.Neutral] == nil {
				perFile[entry.File.Neutral] = map[state.Status]int{}
				fileOrder = append(fileOrder, entry.File.Neutral)
			}
			perFile[entry.File.Neutral][status]++

			if wanted[status] {
				result.Keys[status] = append(result.Keys[status], key)
			}
		}

		if *byFile {
			for _, name := range fileOrder {
				result.Files = append(result.Files, fileCounts{File: name, Counts: perFile[name]})
			}
		}

		results = append(results, result)
	}

	if *asJSON {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(results); err != nil {
			return fail("%v", err)
		}

		return 0
	}

	for _, result := range results {
		fmt.Printf("%s: %s\n", result.Language, countsLine(result.Counts))

		for _, f := range result.Files {
			fmt.Printf("  %s: %s\n", f.File, countsLine(f.Counts))
		}

		for _, status := range state.All {
			keys := result.Keys[status]
			if len(keys) == 0 {
				continue
			}

			fmt.Printf("  %s (%d):\n", status, len(keys))

			for i, key := range keys {
				if i == *limit {
					fmt.Printf("    … %d more (--limit)\n", len(keys)-*limit)

					break
				}

				fmt.Printf("    %s\n", key)
			}
		}
	}

	fmt.Println("needs work: missing, untranslated, stale (and legacy-mt when retranslating). Locked: human, edited.")

	return 0
}

func statusNames() string {
	names := make([]string, len(state.All))
	for i, status := range state.All {
		names[i] = string(status)
	}

	return strings.Join(names, ", ")
}

func countsLine(counts map[state.Status]int) string {
	var parts []string

	for _, status := range state.All {
		if counts[status] > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", status, counts[status]))
		}
	}

	return strings.Join(parts, ", ")
}
