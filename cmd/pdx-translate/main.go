// Command pdx-translate helps a language model translate the localization of
// a Victoria 3 mod: it validates translations, reports where each key
// stands, assembles context for a batch of keys and writes translations back.
package main

import (
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
)

type command struct {
	summary string
	run     func(args []string) int
}

var commands = map[string]command{
	"init":     {"create translation/pdx-translate.json and the glossary files", runInit},
	"settings": {"show or set your own settings, such as the game folder", runSettings},
	"validate": {"check translations; --format llm (default), html or json", runValidate},
	"status":   {"count and list keys by translation status", runStatus},
	"context":  {"assemble a translation batch with glossary, game terms and examples", runContext},
	"apply":    {"write translations from a JSON object {key: text} into the files", runApply},
	"lookup":   {"search the game's and the mod's texts with their translations", runLookup},
	"terms":    {"list frequent mod terms that have no glossary entry yet", runTerms},
	"prune":    {"remove orphaned keys: translations of keys the base language no longer has", runPrune},
	"glossary": {"show the game and mod glossary, create the mod glossary, add terms", runGlossary},
}

// version is set by release builds with -ldflags "-X main.version=1.2.3".
var version = "dev"

func main() {
	if len(os.Args) < 2 || os.Args[1] == "help" || os.Args[1] == "-h" || os.Args[1] == "--help" {
		usage()
		os.Exit(0)
	}

	if os.Args[1] == "version" || os.Args[1] == "--version" {
		fmt.Println("pdx-translate " + version)
		os.Exit(0)
	}

	cmd, ok := commands[os.Args[1]]
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}

	os.Exit(cmd.run(os.Args[2:]))
}

func usage() {
	fmt.Println("pdx-translate " + version + ": context-aware translation of Paradox mod localization")
	fmt.Println()
	fmt.Println("usage: pdx-translate <command> [flags]   (pdx-translate <command> -h for flags)")
	fmt.Println()

	names := make([]string, 0, len(commands))
	for name := range commands {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		fmt.Printf("  %-9s %s\n", name, commands[name].summary)
	}
}

func fail(format string, args ...any) int {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", args...)

	return 2
}

func splitList(value string) []string {
	var out []string

	for _, part := range strings.Split(value, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}

	return out
}

// parseInterspersed parses flags that come before, between or after
// positional arguments, and returns the positional ones.
func parseInterspersed(flags *flag.FlagSet, args []string) []string {
	var positional []string

	for {
		flags.Parse(args)

		rest := flags.Args()
		if len(rest) == 0 {
			return positional
		}

		positional = append(positional, rest[0])
		args = rest[1:]
	}
}
