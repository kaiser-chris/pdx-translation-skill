package translate

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/kaiser-chris/pdx-translation-skill/internal/check"
	"github.com/kaiser-chris/pdx-translation-skill/internal/modloc"
	"github.com/kaiser-chris/pdx-translation-skill/internal/project"
	"github.com/kaiser-chris/pdx-translation-skill/internal/state"
)

// ApplyOptions control what apply may do.
type ApplyOptions struct {
	// Force writes translations that have errors.
	Force bool
	// OverwriteLocked replaces translations a person wrote or edited.
	OverwriteLocked bool
	DryRun          bool
}

// Outcome is what happened to one key.
type Outcome struct {
	Key     string
	Written bool
	Reason  string
	Issues  []check.Issue
	File    string
}

// Apply writes translations into the files of a language.
func Apply(p *project.Project, language string, translations map[string]string, options ApplyOptions) ([]Outcome, error) {
	base := p.Base()
	target := p.Mod.Language(language)

	keys := make([]string, 0, len(translations))
	for key := range translations {
		keys = append(keys, key)
	}

	order := map[string]int{}
	for i, key := range base.Order {
		order[key] = i
	}

	sort.Slice(keys, func(i, j int) bool { return order[keys[i]] < order[keys[j]] })

	var outcomes []Outcome
	accepted := map[string]string{}

	for _, key := range keys {
		text := strings.TrimSpace(translations[key])
		outcome := Outcome{Key: key}

		source, ok := base.Keys[key]
		if ok && text != "" {
			text = withEdgeSpace(source.Text, text)
		}

		switch {
		case !ok:
			outcome.Reason = "not a key of " + base.Name
		case text == "":
			outcome.Reason = "empty translation"
		case strings.ContainsAny(text, "\r\n"):
			outcome.Reason = `contains a real line break; write \n instead`
		}

		if outcome.Reason != "" {
			outcomes = append(outcomes, outcome)

			continue
		}

		if status := state.Classify(source, target.Keys[key]); status.Locked() && !options.OverwriteLocked {
			if target.Keys[key].Text != text {
				outcome.Reason = "translation is " + string(status) + " (by a person); pass --overwrite-locked to replace it"
				outcomes = append(outcomes, outcome)

				continue
			}
		}

		issues, err := check.CheckEntry(p, language, source, text)
		if err != nil {
			return nil, err
		}

		outcome.Issues = issues

		hasError := false
		for _, issue := range issues {
			if issue.Severity == check.Error {
				hasError = true
			}
		}

		if hasError && !options.Force {
			outcome.Reason = "has errors; fix them or pass --force"
			outcomes = append(outcomes, outcome)

			continue
		}

		outcome.Written = true
		accepted[key] = text
		outcomes = append(outcomes, outcome)
	}

	files, err := plan(p, language, accepted)
	if err != nil {
		return nil, err
	}

	for i := range outcomes {
		if outcomes[i].Written {
			outcomes[i].File = files.fileOf[outcomes[i].Key]
		}
	}

	if options.DryRun {
		return outcomes, nil
	}

	for path, content := range files.content {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, err
		}

		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return nil, err
		}
	}

	return outcomes, nil
}

type planned struct {
	content map[string]string
	fileOf  map[string]string
}

// plan works out the new content of every file a set of translations
// touches. A key that already has a translation is replaced on its line; a
// new key goes into the file matching its base file, after the key before it.
func plan(p *project.Project, language string, accepted map[string]string) (*planned, error) {
	base := p.Base()
	target := p.Mod.Language(language)
	result := &planned{content: map[string]string{}, fileOf: map[string]string{}}

	replaceIn := map[*modloc.File]map[string]string{}
	insertFor := map[*modloc.File]map[string]string{}

	for key, text := range accepted {
		if existing, ok := target.Keys[key]; ok {
			if replaceIn[existing.File] == nil {
				replaceIn[existing.File] = map[string]string{}
			}
			replaceIn[existing.File][key] = text
			result.fileOf[key] = existing.File.Rel

			continue
		}

		baseFile := base.Keys[key].File
		if insertFor[baseFile] == nil {
			insertFor[baseFile] = map[string]string{}
		}
		insertFor[baseFile][key] = text
	}

	// Files that get new keys: the existing file for that base file, or a
	// new one made from the base file.
	targetFiles := map[*modloc.File]*modloc.File{}
	newFiles := map[*modloc.File]*modloc.File{}

	for baseFile, inserts := range insertFor {
		targetFile, ok := target.ByNeutral[baseFile.Neutral]
		if !ok {
			targetFile = newFileFrom(baseFile, p, language)
			newFiles[targetFile] = baseFile
		}

		targetFiles[baseFile] = targetFile
		for key := range inserts {
			result.fileOf[key] = targetFile.Rel
		}
	}

	touched := map[*modloc.File]bool{}
	for file := range replaceIn {
		touched[file] = true
	}
	for _, file := range targetFiles {
		touched[file] = true
	}

	for file := range touched {
		var baseFile *modloc.File
		var inserts map[string]string

		for b, t := range targetFiles {
			if t == file {
				baseFile, inserts = b, insertFor[b]
			}
		}

		result.content[file.Path] = render(file, baseFile, base, replaceIn[file], inserts)
	}

	return result, nil
}

// newFileFrom makes a target file from a base file: the same lines with the
// base texts, which count as untranslated until they are translated.
func newFileFrom(baseFile *modloc.File, p *project.Project, language string) *modloc.File {
	rel := modloc.Translate(baseFile.Rel, p.Config.BaseLanguage, language)
	file := &modloc.File{
		Language: language,
		Rel:      rel,
		Path:     filepath.Join(p.Mod.Root, filepath.FromSlash(rel)),
		Neutral:  baseFile.Neutral,
		HasBOM:   true,
	}

	for _, line := range baseFile.Lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "l_"+p.Config.BaseLanguage+":") {
			line = strings.Replace(line, "l_"+p.Config.BaseLanguage+":", "l_"+language+":", 1)
		}
		file.Lines = append(file.Lines, line)
	}

	for _, entry := range baseFile.Entries {
		copied := *entry
		copied.File = file
		copied.Marker = modloc.Marker{}
		file.Entries = append(file.Entries, &copied)
	}

	return file
}

// render writes a file with replaced and inserted keys.
func render(file, baseFile *modloc.File, base *modloc.Language, replace, inserts map[string]string) string {
	byLine := map[int]*modloc.Entry{}
	present := map[string]bool{}
	for _, entry := range file.Entries {
		byLine[entry.Line] = entry
		present[entry.Key] = true
	}

	// Each new key goes after the nearest key before it in the base file
	// that the target file has, or after the header.
	after := map[string][]string{}
	if baseFile != nil {
		anchor := ""
		for _, entry := range baseFile.Entries {
			if present[entry.Key] {
				anchor = entry.Key

				continue
			}

			if _, ok := inserts[entry.Key]; ok {
				after[anchor] = append(after[anchor], entry.Key)
			}
		}
	}

	newLine := func(key, text string, like *modloc.Entry) string {
		source := base.Keys[key]
		indent := " "
		version := ""
		comment := ""

		if like != nil {
			if raw := file.Lines[like.Line-1]; len(raw) > 0 {
				indent = raw[:len(raw)-len(strings.TrimLeft(raw, " \t"))]
			}
			if like.HasVersion {
				version = strconv.Itoa(like.Version)
			}
			comment = like.Comment
		} else if source.HasVersion {
			version = strconv.Itoa(source.Version)
		}

		marker := modloc.Marker{Kind: modloc.MarkerTool, SourceHash: modloc.Hash(source.Text), OutputHash: modloc.Hash(text)}
		line := fmt.Sprintf("%s%s:%s \"%s\" %s", indent, key, version, text, marker)
		if comment != "" {
			line += " " + comment
		}

		return line
	}

	var out []string
	headerDone := false

	emitAfter := func(anchor string) {
		for _, key := range after[anchor] {
			out = append(out, newLine(key, inserts[key], nil))
		}
	}

	for i, line := range file.Lines {
		number := i + 1

		if entry, ok := byLine[number]; ok {
			if text, replaced := replace[entry.Key]; replaced {
				line = newLine(entry.Key, text, entry)
			} else if text, inserted := inserts[entry.Key]; inserted {
				// A new file made from the base file has the key already.
				line = newLine(entry.Key, text, entry)
			}

			out = append(out, line)
			emitAfter(entry.Key)

			continue
		}

		out = append(out, line)

		if !headerDone && strings.HasPrefix(strings.TrimSpace(line), "l_") && strings.HasSuffix(strings.TrimSpace(line), ":") {
			headerDone = true
			emitAfter("")
		}
	}

	if !headerDone && len(after[""]) > 0 {
		emitAfter("")
	}

	content := strings.Join(out, "\n")
	lineEndingsOf := file
	if _, err := os.Stat(file.Path); err != nil && baseFile != nil {
		lineEndingsOf = baseFile
	}

	if crlf(lineEndingsOf) {
		content = strings.ReplaceAll(content, "\n", "\r\n")
	}

	return "\xef\xbb\xbf" + content
}

func crlf(file *modloc.File) bool {
	if file.Path == "" {
		return false
	}

	data, err := os.ReadFile(file.Path)
	if err != nil {
		return false
	}

	return strings.Contains(string(data), "\r\n")
}

// withEdgeSpace gives a trimmed translation the spaces its source text starts
// and ends with. Texts that are joined to others in game, such as
// " in [State]", rely on them, and they are easily lost on the way here.
func withEdgeSpace(source, text string) string {
	const space = " 	"

	leading := source[:len(source)-len(strings.TrimLeft(source, space))]
	trailing := source[len(strings.TrimRight(source, space)):]

	if strings.Trim(source, space) == "" {
		return text
	}

	return leading + text + trailing
}
