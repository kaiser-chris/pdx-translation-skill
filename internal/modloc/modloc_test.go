package modloc

import "testing"

func TestNeutralAndTranslate(t *testing.T) {
	cases := []struct{ rel, language, neutral string }{
		{"english/gui/x_l_english.yml", "english", "gui/x.yml"},
		{"english/replace/y_l_english.yml", "english", "replace/y.yml"},
		{"replace/german/y_l_german.yml", "german", "replace/y.yml"},
	}

	for _, c := range cases {
		if got := Neutral(c.rel, c.language); got != c.neutral {
			t.Errorf("Neutral(%q) = %q, want %q", c.rel, got, c.neutral)
		}
	}

	if got := Translate("english/gui/x_l_english.yml", "english", "german"); got != "german/gui/x_l_german.yml" {
		t.Errorf("Translate = %q", got)
	}
}

func TestTrailing(t *testing.T) {
	marker, comment := trailing(` key:0 "Text with #bold x#!" #loc:aaaa:bbbb # note`, "Text with #bold x#!")
	if marker.Kind != MarkerTool || marker.SourceHash != "aaaa" || marker.OutputHash != "bbbb" || comment != "# note" {
		t.Errorf("got %+v %q", marker, comment)
	}

	marker, _ = trailing(` key: "Text" #deepl:123`, "Text")
	if marker.Kind != MarkerDeepl || marker.SourceHash != "123" {
		t.Errorf("deepl marker: %+v", marker)
	}

	marker, comment = trailing(` key: "Text"`, "Text")
	if marker.Kind != MarkerNone || comment != "" {
		t.Errorf("no marker: %+v %q", marker, comment)
	}
}

func TestFileLanguage(t *testing.T) {
	if FileLanguage("german/a_l_german.yml") != "german" || FileLanguage("languages.yml") != "" {
		t.Error("FileLanguage")
	}
}
