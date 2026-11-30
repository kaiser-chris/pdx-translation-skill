package markup

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	text := `#header [concept_x]#!\nGain $VALUE|+=$ @money! from [Concept('concept_unit', '$concept_units|q$')] and #v [GetLawGroup('lawgroup_slavery').GetName]#!`
	tokens := Parse(text)

	if want := []string{"$VALUE|+=$", "$concept_units|q$"}; !reflect.DeepEqual(tokens.References, want) {
		t.Errorf("references %v, want %v", tokens.References, want)
	}

	want := []string{"[concept_x]", "[Concept('concept_unit', '…')]", "[GetLawGroup('lawgroup_slavery').GetName]"}
	if !reflect.DeepEqual(tokens.Scripted, want) {
		t.Errorf("scripted %v, want %v", tokens.Scripted, want)
	}

	if !reflect.DeepEqual(tokens.Icons, []string{"@money!"}) {
		t.Errorf("icons %v", tokens.Icons)
	}

	if !reflect.DeepEqual(tokens.Formats, []string{"#header", "#v"}) || tokens.Closes != 2 {
		t.Errorf("formats %v closes %d", tokens.Formats, tokens.Closes)
	}

	if tokens.LineBreaks != 1 {
		t.Errorf("line breaks %d", tokens.LineBreaks)
	}
}

func TestStripAndWords(t *testing.T) {
	got := Strip(`The #bold $orcish$#! [concept_culture] is @warning! enforced.\nDone`)
	if got != "The is enforced. Done" {
		t.Errorf("strip: %q", got)
	}

	if words := Words(`$x$ Grüße, Welt`); !reflect.DeepEqual(words, []string{"Grüße", "Welt"}) {
		t.Errorf("words: %v", words)
	}
}

func TestConceptKeys(t *testing.T) {
	keys := ConceptKeys(`[concept_culture] and [Concept('concept_pop', 'Pops')] but not [GetName]`)
	if !reflect.DeepEqual(keys, []string{"concept_culture", "concept_pop"}) {
		t.Errorf("concepts: %v", keys)
	}
}

func TestDiff(t *testing.T) {
	missing, extra := Diff([]string{"a", "a", "b"}, []string{"a", "c"})
	if !reflect.DeepEqual(missing, []string{"a", "b"}) || !reflect.DeepEqual(extra, []string{"c"}) {
		t.Errorf("missing %v extra %v", missing, extra)
	}
}

func TestReferences(t *testing.T) {
	if ReferenceKey("$concept_x|l$") != "concept_x" {
		t.Error("format not removed")
	}

	if !IsDataReference("$VALUE|+=$") || IsDataReference("$building_port$") {
		t.Error("data reference detection")
	}

	if UnescapedQuotes(`say \"hi\" and "bye"`) != 2 {
		t.Error("unescaped quotes")
	}
}

func TestScriptedFormatIgnored(t *testing.T) {
	source := Parse("Unexplored in [GetPlayer.GetAdjectiveNoFlag] [Concept('concept_state','$concept_states|q$')]")
	target := Parse("Unerkundet in [GetPlayer.GetAdjectiveNoFlag|l]en [Concept('concept_state','Staaten')|U]")

	if missing, extra := Diff(source.Scripted, target.Scripted); len(missing)+len(extra) > 0 {
		t.Errorf("format suffix counted as a change: missing %v, extra %v", missing, extra)
	}
}
