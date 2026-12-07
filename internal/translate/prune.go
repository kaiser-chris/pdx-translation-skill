package translate

import (
	"os"
	"strings"

	"github.com/kaiser-chris/pdx-translation-skill/internal/modloc"
	"github.com/kaiser-chris/pdx-translation-skill/internal/project"
)

// PruneOptions control what prune removes.
type PruneOptions struct {
	// File limits pruning to files whose path contains it.
	File   string
	DryRun bool
}

// Pruned is one orphaned key that prune removed.
type Pruned struct {
	Key  string
	Text string
	File string
	Line int
	// Marker is the kind of translation marker the line had; empty for a
	// line a person wrote.
	Marker string
}

// PruneResult is what prune removed.
type PruneResult struct {
	Keys []Pruned
	// DeletedFiles are files that held nothing but orphaned keys and have
	// no file in the base language.
	DeletedFiles []string
}

// Prune removes the orphaned keys of a language: keys the base language no
// longer has. Everything else in the files stays as it is.
func Prune(p *project.Project, language string, options PruneOptions) (*PruneResult, error) {
	base := p.Base()
	target := p.Mod.Language(language)
	result := &PruneResult{}

	for _, file := range target.Files {
		if options.File != "" && !strings.Contains(file.Neutral, options.File) {
			continue
		}

		drop := map[int]bool{}
		kept := 0

		for _, entry := range file.Entries {
			if _, ok := base.Keys[entry.Key]; ok {
				kept++

				continue
			}

			drop[entry.Line] = true
			result.Keys = append(result.Keys, Pruned{
				Key: entry.Key, Text: entry.Text, File: file.Rel, Line: entry.Line, Marker: entry.Marker.Kind,
			})
		}

		if len(drop) == 0 {
			continue
		}

		_, hasBase := base.ByNeutral[file.Neutral]
		deleteFile := kept == 0 && !hasBase

		if deleteFile {
			result.DeletedFiles = append(result.DeletedFiles, file.Rel)
		}

		if options.DryRun {
			continue
		}

		if deleteFile {
			if err := os.Remove(file.Path); err != nil {
				return nil, err
			}

			continue
		}

		if err := os.WriteFile(file.Path, []byte(without(file, drop)), 0o644); err != nil {
			return nil, err
		}
	}

	return result, nil
}

// without is the content of a file without some of its lines.
func without(file *modloc.File, drop map[int]bool) string {
	lines := make([]string, 0, len(file.Lines))

	for i, line := range file.Lines {
		if !drop[i+1] {
			lines = append(lines, line)
		}
	}

	content := strings.Join(lines, "\n")
	if crlf(file) {
		content = strings.ReplaceAll(content, "\n", "\r\n")
	}

	if file.HasBOM {
		content = "\xef\xbb\xbf" + content
	}

	return content
}
