package corpus

import "testing"

func sample() *Corpus {
	c := New()
	for _, pair := range []Pair{
		{Key: "state_building_port_max_level_add", Source: "$building_port$ Max Level", Target: "$building_port$-Maximalstufe"},
		{Key: "state_building_barrack_max_level_add", Source: "$building_barrack$ Max Level", Target: "$building_barrack$-Maximalstufe"},
		{Key: "concept_culture", Source: "Culture", Target: "Kultur"},
		{Key: "building_throughput", Source: "Building Throughput", Target: "Gebäudedurchsatz"},
		{Key: "concept_culture_desc", Source: "Culture is what binds a people together.", Target: "Kultur verbindet ein Volk."},
		{Key: "canal_events.1.d", Source: "Having completed our survey of the isthmus, we should explore buying land.", Target: "Nachdem wir die Landenge kartiert haben, sollten wir Land kaufen."},
	} {
		c.Add(pair)
	}

	return c
}

func TestAnalogues(t *testing.T) {
	pairs := sample().Analogues("state_building_gate_murk_ways_max_level_add", "$building_gate_murk_ways$ Max Level", 3)
	if len(pairs) != 2 {
		t.Fatalf("analogues: %+v", pairs)
	}
}

func TestTerms(t *testing.T) {
	terms := sample().Terms("Increases Building Throughput for every Culture, but culture is lower case here.")
	if len(terms) != 2 || terms[0].Source != "Building Throughput" || terms[1].Targets[0] != "Kultur" {
		t.Fatalf("terms: %+v", terms)
	}

	// Descriptions and event texts are not terms.
	if sample().IsTerm("Culture is what binds a people together.") {
		t.Error("description indexed as a term")
	}
}

func TestSimilar(t *testing.T) {
	similar := sample().Similar("After the survey of the isthmus we explore the land", 2, nil)
	if len(similar) == 0 || similar[0].Key != "canal_events.1.d" {
		t.Fatalf("similar: %+v", similar)
	}
}
