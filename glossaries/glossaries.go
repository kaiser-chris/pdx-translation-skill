// Package glossaries holds the game glossaries that ship with pdx-translate:
// Victoria 3's own vocabulary per language, taken from the game's
// translation, so that every mod uses the game's words for the game's
// concepts. They are built into the binary.
package glossaries

import (
	"embed"
	"errors"
	"io/fs"
	"strings"
)

//go:embed victoria3/*.yml
var files embed.FS

// Game returns the game glossary of a language, and false when there is none.
func Game(language string) ([]byte, bool, error) {
	data, err := files.ReadFile("victoria3/" + language + ".yml")
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}

	return data, true, nil
}

// Name is how a game glossary is named in messages.
func Name(language string) string {
	return "pdx-translate/glossaries/victoria3/" + language + ".yml"
}

// Languages lists the languages that have a game glossary.
func Languages() []string {
	entries, _ := files.ReadDir("victoria3")

	var languages []string
	for _, entry := range entries {
		languages = append(languages, strings.TrimSuffix(entry.Name(), ".yml"))
	}

	return languages
}
