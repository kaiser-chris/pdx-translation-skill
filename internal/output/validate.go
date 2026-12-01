// Package output writes results for people (HTML) and for language models
// (compact text) and programs (JSON).
package output

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/kaiser-chris/pdx-translation-skill/internal/check"
	"github.com/kaiser-chris/pdx-translation-skill/internal/state"
)

// Filter narrows the issues a report lists. Summaries count everything.
type Filter struct {
	Severity check.Severity
	Checks   map[string]bool
	Limit    int
	Offset   int
}

// Keep reports whether an issue is listed.
func (f Filter) Keep(issue check.Issue) bool {
	if issue.Severity < f.Severity {
		return false
	}

	return len(f.Checks) == 0 || f.Checks[issue.Check]
}

// withText are the checks whose issues need the texts to be understood.
var withText = map[string]bool{
	"markup": true, "linebreak": true, "quotes": true, "glossary": true,
	"avoid": true, "length": true, "stale": true,
}

// ValidateLLM writes a validation compactly, grouped by language and file,
// with the texts only where they are needed to fix an issue.
func ValidateLLM(w io.Writer, result *check.Result, filter Filter) {
	fmt.Fprintf(w, "pdx-translate validate: %s, %d keys\n", strings.Join(result.Languages, ", "), result.Keys)
	fmt.Fprintf(w, "result: %d errors, %d warnings, %d info\n",
		result.Count(check.Error), result.Count(check.Warning), result.Count(check.Info))

	for _, language := range sortedLanguages(result.Statuses) {
		fmt.Fprintf(w, "status %s: %s\n", language, statusLine(result.Statuses[language]))
	}

	if counts := checkCounts(result.Issues); counts != "" {
		fmt.Fprintf(w, "by check: %s\n", counts)
	}

	var listed []check.Issue
	for _, issue := range result.Issues {
		if filter.Keep(issue) {
			listed = append(listed, issue)
		}
	}

	total := len(listed)
	if filter.Offset > 0 {
		if filter.Offset >= len(listed) {
			listed = nil
		} else {
			listed = listed[filter.Offset:]
		}
	}

	if filter.Limit > 0 && len(listed) > filter.Limit {
		listed = listed[:filter.Limit]
	}

	language, file := "", ""

	for _, issue := range listed {
		if issue.Language != language {
			language, file = issue.Language, ""
			fmt.Fprintf(w, "\n## %s\n", language)
		}

		if issue.File != file {
			file = issue.File
			fmt.Fprintf(w, "%s\n", orDash(file))
		}

		location := ""
		if issue.Line > 0 {
			location = fmt.Sprintf(":%d ", issue.Line)
		}

		key := issue.Key
		if key != "" {
			key += " "
		}

		fmt.Fprintf(w, "  %s %s %s%s- %s\n", strings.ToUpper(issue.Level[:1]), issue.Check, location, key, issue.Message)

		if withText[issue.Check] {
			if issue.Source != "" {
				fmt.Fprintf(w, "    src: %s\n", shorten(issue.Source, 240))
			}

			if issue.Target != "" {
				fmt.Fprintf(w, "    now: %s\n", shorten(issue.Target, 240))
			}
		}
	}

	shown := len(listed)
	fmt.Fprintln(w)

	switch {
	case total == 0:
		fmt.Fprintf(w, "nothing to list at severity %s and above.\n", filter.Severity)
	case shown < total:
		fmt.Fprintf(w, "listed %d-%d of %d issues (severity >= %s). More: --offset %d. Narrow: --check <name> --file <part> --key <regex>.\n",
			filter.Offset+1, filter.Offset+shown, total, filter.Severity, filter.Offset+shown)
	default:
		fmt.Fprintf(w, "listed all %d issues (severity >= %s).\n", total, filter.Severity)
	}

	if result.Count(check.Error) > 0 {
		fmt.Fprintln(w, "fix errors first: markup errors break the text in game, missing keys show as raw keys.")
	}
}

// ValidateJSON writes a validation as JSON.
func ValidateJSON(w io.Writer, result *check.Result, filter Filter) error {
	var issues []check.Issue
	for _, issue := range result.Issues {
		if filter.Keep(issue) {
			issues = append(issues, issue)
		}
	}

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")

	return encoder.Encode(map[string]any{
		"languages": result.Languages,
		"keys":      result.Keys,
		"errors":    result.Count(check.Error),
		"warnings":  result.Count(check.Warning),
		"info":      result.Count(check.Info),
		"statuses":  result.Statuses,
		"issues":    issues,
	})
}

func statusLine(counts map[state.Status]int) string {
	var parts []string

	for _, status := range state.All {
		if counts[status] > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", status, counts[status]))
		}
	}

	return strings.Join(parts, ", ")
}

func checkCounts(issues []check.Issue) string {
	counts := map[string]map[check.Severity]int{}

	for _, issue := range issues {
		if counts[issue.Check] == nil {
			counts[issue.Check] = map[check.Severity]int{}
		}
		counts[issue.Check][issue.Severity]++
	}

	names := make([]string, 0, len(counts))
	for name := range counts {
		names = append(names, name)
	}
	sort.Strings(names)

	var parts []string
	for _, name := range names {
		for _, severity := range []check.Severity{check.Error, check.Warning, check.Info} {
			if count := counts[name][severity]; count > 0 {
				parts = append(parts, fmt.Sprintf("%s %d%s", name, count, strings.ToUpper(severity.String()[:1])))
			}
		}
	}

	return strings.Join(parts, ", ")
}

func sortedLanguages(statuses map[string]map[state.Status]int) []string {
	languages := make([]string, 0, len(statuses))
	for language := range statuses {
		languages = append(languages, language)
	}
	sort.Strings(languages)

	return languages
}

func orDash(text string) string {
	if text == "" {
		return "-"
	}

	return text
}

func shorten(text string, limit int) string {
	if utf8.RuneCountInString(text) <= limit {
		return text
	}

	runes := []rune(text)

	return string(runes[:limit]) + "…"
}
