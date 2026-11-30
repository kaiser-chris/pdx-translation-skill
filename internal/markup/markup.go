// Package markup finds the parts of a localization text the game interprets
// rather than shows: $key$ references, [scripted] expressions, @icon!s,
// #format ...#! codes and \n line breaks. A translation has to keep them.
package markup

import (
	"regexp"
	"sort"
	"strings"
)

var (
	referencePattern = regexp.MustCompile(`\$[^$\s"]+\$`)
	iconPattern      = regexp.MustCompile(`@[A-Za-z0-9_\-]+!`)
	quotedPattern    = regexp.MustCompile(`'[^']*'`)
	identifier       = regexp.MustCompile(`^[A-Za-z0-9_.:]*$`)
	wordPattern      = regexp.MustCompile(`[\p{L}][\p{L}\p{M}'’\-]*`)
)

// Tokens are the markup of a text.
type Tokens struct {
	// References are $key$ and $VALUE|format$ references, as written.
	References []string
	// Scripted are [ ... ] expressions, with quoted texts that are not
	// identifiers replaced by '…', since those get translated.
	Scripted []string
	Icons    []string
	// Formats are the opening #codes; Closes counts the #! that close them.
	Formats    []string
	Closes     int
	LineBreaks int
}

// Parse finds the markup of a text.
func Parse(text string) Tokens {
	var tokens Tokens

	for _, span := range scriptedSpans(text) {
		tokens.Scripted = append(tokens.Scripted, NormalizeScripted(text[span[0]:span[1]]))
	}

	tokens.References = referencePattern.FindAllString(text, -1)
	tokens.Icons = iconPattern.FindAllString(text, -1)
	tokens.LineBreaks = strings.Count(text, `\n`)

	for i := 0; i < len(text); i++ {
		if text[i] != '#' {
			continue
		}

		if i+1 < len(text) && text[i+1] == '!' {
			tokens.Closes++
			i++

			continue
		}

		end := i + 1
		for end < len(text) && text[end] != ' ' && text[end] != '#' && text[end] != '\\' && text[end] != '"' {
			end++
		}

		code := text[i:end]
		if len(code) > 1 && isLetter(code[1]) {
			tokens.Formats = append(tokens.Formats, code)
		}
	}

	return tokens
}

func isLetter(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// scriptedSpans finds the outermost [ ... ] expressions.
func scriptedSpans(text string) [][2]int {
	var spans [][2]int

	depth, start := 0, 0

	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '[':
			if depth == 0 {
				start = i
			}
			depth++
		case ']':
			if depth > 0 {
				depth--
				if depth == 0 {
					spans = append(spans, [2]int{start, i + 1})
				}
			}
		}
	}

	return spans
}

// formatSuffix is a trailing format such as |l, |U or |0v. It only changes
// how the value is shown, and translations add or change it for grammar
// ([X.GetAdjective|l]en), so it is not part of the comparison.
var formatSuffix = regexp.MustCompile(`\|[A-Za-z0-9+=%.-]*\]$`)

// NormalizeScripted replaces quoted texts in a [ ... ] expression that are
// not identifiers, such as the shown text of Concept('concept_x', 'text'),
// and drops a trailing format.
func NormalizeScripted(expression string) string {
	expression = formatSuffix.ReplaceAllString(expression, "]")

	return quotedPattern.ReplaceAllStringFunc(expression, func(quoted string) string {
		if identifier.MatchString(quoted[1 : len(quoted)-1]) {
			return quoted
		}

		return "'…'"
	})
}

// ReferenceKey is the key a $reference$ names, without its format: concept_x
// for $concept_x|l$.
func ReferenceKey(reference string) string {
	key := strings.Trim(reference, "$")
	if index := strings.IndexByte(key, '|'); index >= 0 {
		key = key[:index]
	}

	return key
}

// IsDataReference reports whether a reference is a value filled in by the
// game, such as $VALUE$, rather than another key.
func IsDataReference(reference string) bool {
	key := ReferenceKey(reference)

	return key == strings.ToUpper(key)
}

var conceptPattern = regexp.MustCompile(`^\[(?:concept_[A-Za-z0-9_]+)(?:\|[^\]]*)?\]$`)
var conceptCallPattern = regexp.MustCompile(`Concept\(\s*'([A-Za-z0-9_]+)'`)

// ConceptKeys returns the concept keys a text links to, from [concept_x] and
// [Concept('concept_x', ...)].
func ConceptKeys(text string) []string {
	var keys []string

	for _, span := range scriptedSpans(text) {
		expression := text[span[0]:span[1]]

		if conceptPattern.MatchString(expression) {
			key := strings.TrimSuffix(strings.TrimPrefix(expression, "["), "]")
			if index := strings.IndexByte(key, '|'); index >= 0 {
				key = key[:index]
			}
			keys = append(keys, key)
		}

		for _, match := range conceptCallPattern.FindAllStringSubmatch(expression, -1) {
			keys = append(keys, match[1])
		}
	}

	return keys
}

// Strip removes all markup, leaving the words a reader sees around it.
func Strip(text string) string {
	var builder strings.Builder

	spans := scriptedSpans(text)
	last := 0

	for _, span := range spans {
		builder.WriteString(text[last:span[0]])
		builder.WriteString(" ")
		last = span[1]
	}

	builder.WriteString(text[last:])

	stripped := builder.String()
	stripped = referencePattern.ReplaceAllString(stripped, " ")
	stripped = iconPattern.ReplaceAllString(stripped, " ")
	stripped = strings.ReplaceAll(stripped, `\n`, " ")
	stripped = strings.ReplaceAll(stripped, "#!", " ")

	var out strings.Builder
	for _, field := range strings.Fields(stripped) {
		if strings.HasPrefix(field, "#") {
			continue
		}

		if out.Len() > 0 {
			out.WriteByte(' ')
		}

		out.WriteString(field)
	}

	return out.String()
}

// Words returns the words of a text with markup removed.
func Words(text string) []string {
	return wordPattern.FindAllString(Strip(text), -1)
}

// Diff compares two lists: what is in want but not in got, and what is in
// got but not in want, counting repeats.
func Diff(want, got []string) (missing, extra []string) {
	counts := map[string]int{}

	for _, item := range want {
		counts[item]++
	}

	for _, item := range got {
		counts[item]--
	}

	for item, count := range counts {
		for ; count > 0; count-- {
			missing = append(missing, item)
		}

		for ; count < 0; count++ {
			extra = append(extra, item)
		}
	}

	sort.Strings(missing)
	sort.Strings(extra)

	return missing, extra
}

// UnescapedQuotes counts the quotes in a text that are not escaped with a
// backslash.
func UnescapedQuotes(text string) int {
	count := 0

	for i := 0; i < len(text); i++ {
		if text[i] != '"' {
			continue
		}

		backslashes := 0
		for j := i - 1; j >= 0 && text[j] == '\\'; j-- {
			backslashes++
		}

		if backslashes%2 == 0 {
			count++
		}
	}

	return count
}
