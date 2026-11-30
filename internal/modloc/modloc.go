// Package modloc reads a mod's own localization folder file by file, keeping
// what translation needs on top of the text: which file and line a key is
// on, the translation marker after it, and how files of different languages
// correspond to each other.
package modloc

import (
	"fmt"
	"hash/crc32"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/kaiser-chris/pdx-parser-go/localization"
)

// Marker kinds.
const (
	// MarkerNone is a line without a marker: written by a person.
	MarkerNone = ""
	// MarkerTool is a line this tool wrote: #loc:<source hash>:<output hash>.
	MarkerTool = "loc"
	// MarkerDeepl is a line written by pdx-deepl: #deepl:<hash>.
	MarkerDeepl = "deepl"
)

// Marker is the translation marker comment at the end of a line.
type Marker struct {
	Kind string
	// SourceHash is the hash of the base language text the line was
	// translated from, OutputHash the hash of the text the tool wrote.
	SourceHash string
	OutputHash string
}

// String writes the marker as it appears in a file.
func (m Marker) String() string {
	switch m.Kind {
	case MarkerTool:
		return "#loc:" + m.SourceHash + ":" + m.OutputHash
	case MarkerDeepl:
		return "#deepl:" + m.SourceHash
	}

	return ""
}

// Hash is the hash markers use: CRC-32 of the text, as 8 hex digits.
func Hash(text string) string {
	return fmt.Sprintf("%08x", crc32.ChecksumIEEE([]byte(text)))
}

// Entry is one key in one file.
type Entry struct {
	Key        string
	Text       string
	Version    int
	HasVersion bool
	Line       int
	File       *File

	Marker Marker
	// Comment is a trailing comment that is not a marker, # included.
	Comment string
}

// File is one localization file.
type File struct {
	Language string
	// Rel is the path below the localization folder, with forward slashes.
	Rel string
	// Path is the file on disk.
	Path string
	// Neutral is the same for a file in every language: Rel without the
	// language folder and the _l_<language> suffix.
	Neutral string

	HasBOM         bool
	HeaderLanguage string
	Entries        []*Entry
	Warnings       []localization.Warning
	// Lines are the raw lines of the file, without line endings.
	Lines []string
}

// Language is every file of one language.
type Language struct {
	Name      string
	Files     []*File
	ByNeutral map[string]*File
	Keys      map[string]*Entry
	// Order is every key in file and line order.
	Order []string
	// Duplicates are entries whose key was already defined earlier.
	Duplicates []*Entry
}

// Tree is a mod's localization folder.
type Tree struct {
	Root      string
	Languages map[string]*Language
}

// Read reads every localization file below root, the mod's localization
// folder.
func Read(root string) (*Tree, error) {
	tree := &Tree{Root: root, Languages: map[string]*Language{}}

	var paths []string

	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() && strings.EqualFold(filepath.Ext(p), ".yml") {
			paths = append(paths, p)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Strings(paths)

	for _, p := range paths {
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)

		language := FileLanguage(rel)
		if language == "" {
			continue
		}

		file, err := readFile(p, rel, language)
		if err != nil {
			return nil, err
		}

		lang := tree.Languages[language]
		if lang == nil {
			lang = &Language{Name: language, ByNeutral: map[string]*File{}, Keys: map[string]*Entry{}}
			tree.Languages[language] = lang
		}

		lang.Files = append(lang.Files, file)
		lang.ByNeutral[file.Neutral] = file

		for _, entry := range file.Entries {
			if _, exists := lang.Keys[entry.Key]; exists {
				lang.Duplicates = append(lang.Duplicates, entry)

				continue
			}

			lang.Keys[entry.Key] = entry
			lang.Order = append(lang.Order, entry.Key)
		}
	}

	return tree, nil
}

// Language returns a language, empty when the mod has no files for it.
func (t *Tree) Language(name string) *Language {
	if lang, ok := t.Languages[name]; ok {
		return lang
	}

	return &Language{Name: name, ByNeutral: map[string]*File{}, Keys: map[string]*Entry{}}
}

func readFile(p, rel, language string) (*File, error) {
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}

	parsed := localization.Parse(string(data))

	content := strings.TrimPrefix(string(data), "\xef\xbb\xbf")
	lines := strings.Split(content, "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], "\r")
	}

	file := &File{
		Language:       language,
		Rel:            rel,
		Path:           p,
		Neutral:        Neutral(rel, language),
		HasBOM:         parsed.HasByteOrderMark,
		HeaderLanguage: parsed.Language(),
		Warnings:       parsed.Warnings,
		Lines:          lines,
	}

	for _, section := range parsed.Sections {
		for _, parsedEntry := range section.Entries {
			entry := &Entry{
				Key:        parsedEntry.Key,
				Text:       parsedEntry.Text,
				Version:    parsedEntry.Version,
				HasVersion: parsedEntry.HasVersion,
				Line:       parsedEntry.Line,
				File:       file,
			}

			if parsedEntry.Line-1 < len(lines) {
				entry.Marker, entry.Comment = trailing(lines[parsedEntry.Line-1], parsedEntry.Text)
			}

			file.Entries = append(file.Entries, entry)
		}
	}

	return file, nil
}

// trailing reads the comment after the text on a line, and the marker in it.
func trailing(line, text string) (Marker, string) {
	open := strings.IndexByte(line, '"')
	if open < 0 {
		return Marker{}, ""
	}

	end := open + 1 + len(text)
	if end >= len(line) || !strings.HasPrefix(line[open+1:], text) {
		return Marker{}, ""
	}

	rest := strings.TrimSpace(line[end+1:])
	if !strings.HasPrefix(rest, "#") {
		return Marker{}, ""
	}

	var marker Marker
	var others []string

	for _, part := range strings.Fields(rest) {
		switch {
		case strings.HasPrefix(part, "#loc:"):
			fields := strings.Split(strings.TrimPrefix(part, "#loc:"), ":")
			marker.Kind = MarkerTool
			marker.SourceHash = fields[0]
			if len(fields) > 1 {
				marker.OutputHash = fields[1]
			}
		case strings.HasPrefix(part, "#deepl:"):
			marker.Kind = MarkerDeepl
			marker.SourceHash = strings.TrimPrefix(part, "#deepl:")
		default:
			others = append(others, part)
		}
	}

	comment := strings.Join(others, " ")
	if comment != "" && !strings.HasPrefix(comment, "#") {
		comment = "# " + comment
	}

	return marker, comment
}

// FileLanguage reads the language from a file name: english for
// goods_l_english.yml.
func FileLanguage(rel string) string {
	name := strings.ToLower(path.Base(rel))

	stem, found := strings.CutSuffix(name, ".yml")
	if !found {
		return ""
	}

	stem = strings.TrimSpace(stem)

	index := strings.LastIndex(stem, "l_")
	if index < 0 || index > 0 && stem[index-1] != '_' {
		return ""
	}

	return stem[index+2:]
}

// Neutral removes the language from a path below the localization folder:
// english/gui/x_l_english.yml becomes gui/x.yml.
func Neutral(rel, language string) string {
	parts := strings.Split(rel, "/")

	var kept []string

	for i, part := range parts {
		if i < len(parts)-1 && strings.EqualFold(part, language) {
			continue
		}

		kept = append(kept, part)
	}

	name := kept[len(kept)-1]
	lower := strings.ToLower(name)
	suffix := "_l_" + language + ".yml"

	if strings.HasSuffix(lower, suffix) {
		name = name[:len(name)-len(suffix)] + ".yml"
	} else if strings.HasPrefix(lower, "l_"+language) {
		name = ".yml"
	}

	kept[len(kept)-1] = name

	return strings.Join(kept, "/")
}

// Translate turns the path of a file in one language into the path of the
// same file in another.
func Translate(rel, from, to string) string {
	parts := strings.Split(rel, "/")

	for i, part := range parts[:len(parts)-1] {
		if strings.EqualFold(part, from) {
			parts[i] = to
		}
	}

	name := parts[len(parts)-1]
	lower := strings.ToLower(name)

	if index := strings.LastIndex(lower, "l_"+from); index >= 0 {
		name = name[:index] + "l_" + to + name[index+len("l_"+from):]
	}

	parts[len(parts)-1] = name

	return strings.Join(parts, "/")
}
