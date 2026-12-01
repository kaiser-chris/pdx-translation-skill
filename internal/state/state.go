// Package state works out where the translation of a key stands.
package state

import (
	"github.com/kaiser-chris/pdx-translation-skill/internal/markup"
	"github.com/kaiser-chris/pdx-translation-skill/internal/modloc"
)

// Status is where the translation of a key stands.
type Status string

const (
	// Missing: the key has no translation at all.
	Missing Status = "missing"
	// Untranslated: the translation is the base language text.
	Untranslated Status = "untranslated"
	// Stale: the base text changed since this tool translated the key.
	Stale Status = "stale"
	// Legacy: translated by pdx-deepl, one key at a time without context.
	Legacy Status = "legacy-mt"
	// Machine: translated by this tool and unchanged since.
	Machine Status = "machine"
	// Edited: translated by this tool, then changed by a person. Locked.
	Edited Status = "edited"
	// Human: written by a person (no marker). Locked.
	Human Status = "human"
	// NoText: the text has no words to translate, only markup.
	NoText Status = "no-text"
)

// All lists every status in the order reports show them.
var All = []Status{Missing, Untranslated, Stale, Legacy, Machine, Edited, Human, NoText}

// NeedsWork reports whether a key should be (re)translated. Legacy machine
// translations count only when asked for.
func (s Status) NeedsWork(includeLegacy bool) bool {
	switch s {
	case Missing, Untranslated, Stale:
		return true
	case Legacy:
		return includeLegacy
	}

	return false
}

// Locked reports whether a person wrote or changed the text, so a tool must
// not overwrite it without being told to.
func (s Status) Locked() bool {
	return s == Human || s == Edited
}

// Classify works out the status of a key from its base text and its
// translation, which is nil when the key has none.
func Classify(base, target *modloc.Entry) Status {
	if target == nil {
		return Missing
	}

	if len(markup.Words(base.Text)) == 0 {
		if target.Marker.Kind == modloc.MarkerTool && target.Marker.SourceHash != modloc.Hash(base.Text) {
			return Stale
		}

		return NoText
	}

	switch target.Marker.Kind {
	case modloc.MarkerTool:
		if target.Marker.SourceHash != modloc.Hash(base.Text) {
			return Stale
		}

		if target.Marker.OutputHash != "" && target.Marker.OutputHash != modloc.Hash(target.Text) {
			return Edited
		}

		return Machine

	case modloc.MarkerDeepl:
		return Legacy
	}

	if target.Text == base.Text {
		return Untranslated
	}

	return Human
}
