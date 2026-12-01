package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/kaiser-chris/pdx-translation-skill/internal/check"
	"github.com/kaiser-chris/pdx-translation-skill/internal/output"
	"github.com/kaiser-chris/pdx-translation-skill/internal/project"
)

func runValidate(args []string) int {
	flags := flag.NewFlagSet("validate", flag.ExitOnError)
	configPath := flags.String("config", "", "project file (default: pdx-translate.json in this folder or above)")
	format := flags.String("format", "llm", "llm: compact text for language models; html: report for people; json")
	out := flags.String("out", "", "file to write to (html default: translation-report.html next to the project file)")
	language := flags.String("lang", "all", "language to check, or all")
	noBase := flags.Bool("no-base", false, "skip the checks of the base language itself")
	file := flags.String("file", "", "only files whose path contains this")
	key := flags.String("key", "", "only keys matching this regular expression")
	severity := flags.String("severity", "warning", "lowest severity to list: error, warning, info (llm/json)")
	checks := flags.String("check", "", "only list these checks, comma separated")
	limit := flags.Int("limit", 60, "issues to list at most (llm)")
	offset := flags.Int("offset", 0, "issues to skip (llm)")
	failOn := flags.String("fail-on", "error", "exit with 1 when there are issues of this severity: error, warning, never")
	flags.Parse(args)

	p, err := project.Open(*configPath)
	if err != nil {
		return fail("%v", err)
	}

	noteGame(p)

	languages, err := p.Languages(*language)
	if err != nil {
		return fail("%v", err)
	}

	options := check.Options{Languages: languages, IncludeBase: !*noBase, File: *file}
	if *key != "" {
		if options.Key, err = regexp.Compile(*key); err != nil {
			return fail("--key: %v", err)
		}
	}

	result, err := check.Run(p, options)
	if err != nil {
		return fail("%v", err)
	}

	minimum, err := check.ParseSeverity(*severity)
	if err != nil {
		return fail("%v", err)
	}

	filter := output.Filter{Severity: minimum, Limit: *limit, Offset: *offset, Checks: map[string]bool{}}
	for _, name := range splitList(*checks) {
		if _, ok := check.Checks[name]; !ok {
			return fail("unknown check %q", name)
		}
		filter.Checks[name] = true
	}

	writer := os.Stdout
	path := *out
	if *format == "html" && path == "" {
		path = filepath.Join(filepath.Dir(p.Config.File), "translation-report.html")
	}

	if path != "" {
		f, err := os.Create(path)
		if err != nil {
			return fail("%v", err)
		}
		defer f.Close()
		writer = f
	}

	buffered := bufio.NewWriter(writer)

	switch *format {
	case "llm", "text":
		output.ValidateLLM(buffered, result, filter)
	case "json":
		err = output.ValidateJSON(buffered, result, filter)
	case "html":
		err = output.ValidateHTML(buffered, result, "Translation report · "+p.Config.Name())
	default:
		return fail("unknown format %q (llm, html, json)", *format)
	}

	if err == nil {
		err = buffered.Flush()
	}

	if err != nil {
		return fail("%v", err)
	}

	if path != "" {
		abs, _ := filepath.Abs(path)
		fmt.Fprintf(os.Stderr, "wrote %s (%d errors, %d warnings)\n", abs, result.Count(check.Error), result.Count(check.Warning))
	}

	switch *failOn {
	case "never":
		return 0
	case "warning":
		if result.Count(check.Warning)+result.Count(check.Error) > 0 {
			return 1
		}
	default:
		if result.Count(check.Error) > 0 {
			return 1
		}
	}

	return 0
}
