// Package corpus indexes texts that exist in both the base and the target
// language, mostly the game's own professional translations, so a batch can
// be shown how the game words the same terms, the same kinds of keys and
// similar sentences.
package corpus

import (
	"math"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/kaiser-chris/pdx-parser-go/localization"

	"github.com/kaiser-chris/pdx-translation-skill/internal/markup"
)

// Pair is one key in both languages.
type Pair struct {
	Key    string
	Source string
	Target string
	Origin string
}

// Corpus is an index over pairs.
type Corpus struct {
	Pairs []Pair

	byKey    map[string]int
	shapes   map[string][]int
	postings map[string][]int
	lengths  []int
	terms    map[string]*termEntry
}

type termEntry struct {
	source  string
	targets map[string]int
	keys    []string
	concept bool
}

// New returns an empty corpus.
func New() *Corpus {
	return &Corpus{
		byKey:    map[string]int{},
		shapes:   map[string][]int{},
		postings: map[string][]int{},
		terms:    map[string]*termEntry{},
	}
}

// Build indexes the keys a base and target localization share.
func Build(base, target *localization.Localization) *Corpus {
	c := New()

	for _, key := range base.Keys() {
		source, _ := base.Get(key)
		translated, ok := target.Get(key)

		if !ok || translated.Text == "" || source.Text == "" {
			continue
		}

		c.Add(Pair{Key: key, Source: source.Text, Target: translated.Text, Origin: source.Source})
	}

	return c
}

// Add indexes one pair.
func (c *Corpus) Add(pair Pair) {
	index := len(c.Pairs)
	c.Pairs = append(c.Pairs, pair)
	c.byKey[pair.Key] = index

	tokens := keyTokens(pair.Key)
	for k := 1; k < len(tokens) && k <= 5; k++ {
		shape := tokens[0] + "|" + strings.Join(tokens[len(tokens)-k:], "_")
		c.shapes[shape] = append(c.shapes[shape], index)
	}

	words := contentWords(pair.Source)
	c.lengths = append(c.lengths, len(words))

	if len(pair.Source) <= 500 {
		seen := map[string]bool{}
		for _, word := range words {
			if !seen[word] {
				seen[word] = true
				c.postings[word] = append(c.postings[word], index)
			}
		}
	}

	c.addTerm(pair)
}

// Get returns the pair of a key.
func (c *Corpus) Get(key string) (Pair, bool) {
	index, ok := c.byKey[key]
	if !ok {
		return Pair{}, false
	}

	return c.Pairs[index], true
}

func keyTokens(key string) []string {
	return strings.FieldsFunc(strings.ToLower(key), func(r rune) bool { return r == '_' || r == '.' })
}

// Analogues returns pairs whose keys have the same shape as key: the same
// first part and the same ending, such as state_building_*_max_level_add.
// The game words such keys the same way, and so should the mod.
func (c *Corpus) Analogues(key, source string, limit int) []Pair {
	tokens := keyTokens(key)

	for k := min(5, len(tokens)-1); k >= 1; k-- {
		if k == 1 && len(tokens) > 3 {
			break
		}

		candidates := c.shapes[tokens[0]+"|"+strings.Join(tokens[len(tokens)-k:], "_")]
		if len(candidates) == 0 {
			continue
		}

		var pairs []Pair
		for _, index := range candidates {
			if c.Pairs[index].Key != key {
				pairs = append(pairs, c.Pairs[index])
			}
		}

		if len(pairs) == 0 {
			continue
		}

		length := len(source)
		sort.SliceStable(pairs, func(i, j int) bool {
			return abs(len(pairs[i].Source)-length) < abs(len(pairs[j].Source)-length)
		})

		if len(pairs) > limit {
			pairs = pairs[:limit]
		}

		return pairs
	}

	return nil
}

// Similar returns the pairs whose source shares the most rare words with a
// text.
func (c *Corpus) Similar(text string, limit int, exclude map[string]bool) []Pair {
	words := contentWords(text)
	if len(words) == 0 {
		return nil
	}

	total := float64(len(c.Pairs) + 1)
	scores := map[int]float64{}
	hits := map[int]int{}
	seen := map[string]bool{}

	for _, word := range words {
		if seen[word] {
			continue
		}
		seen[word] = true

		posting := c.postings[word]
		if len(posting) == 0 || len(posting) > 4000 {
			continue
		}

		idf := math.Log(total / float64(len(posting)))
		for _, index := range posting {
			scores[index] += idf
			hits[index]++
		}
	}

	type scored struct {
		index int
		score float64
	}

	var ranked []scored
	for index, score := range scores {
		if exclude[c.Pairs[index].Key] || hits[index] < max(min(2, len(seen)), (len(seen)+3)/4) {
			continue
		}

		ranked = append(ranked, scored{index, score / math.Sqrt(float64(max(c.lengths[index], 3)))})
	}

	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].score != ranked[j].score {
			return ranked[i].score > ranked[j].score
		}

		return c.Pairs[ranked[i].index].Key < c.Pairs[ranked[j].index].Key
	})

	// Below this a match is mostly common words. It grows with the corpus,
	// as the weight of a rare word does: about 3.5 for the game's texts.
	threshold := 0.3 * math.Log(total)

	var pairs []Pair
	for _, r := range ranked {
		if len(pairs) == limit || r.score < threshold {
			break
		}

		pairs = append(pairs, c.Pairs[r.index])
	}

	return pairs
}

// Search returns pairs whose source (or target) contains a text, shortest
// first, so names come before sentences that mention them.
func (c *Corpus) Search(query string, inTarget bool, limit int) []Pair {
	query = strings.ToLower(query)

	var found []Pair
	for _, pair := range c.Pairs {
		text := pair.Source
		if inTarget {
			text = pair.Target
		}

		if strings.Contains(strings.ToLower(text), query) {
			found = append(found, pair)
		}
	}

	sort.SliceStable(found, func(i, j int) bool { return len(found[i].Source) < len(found[j].Source) })

	if len(found) > limit {
		found = found[:limit]
	}

	return found
}

// Term is a name the game translates, found in a text.
type Term struct {
	Source string
	// Targets are the game's translations, most used first.
	Targets []string
	Count   int
	Key     string
	Concept bool
}

var nonTermSuffixes = []string{"_desc", "_tt", "_tooltip", "_flavor", "_effect", "_text", "_title", "_header", "_reason", "_long"}

func (c *Corpus) addTerm(pair Pair) {
	key := strings.ToLower(pair.Key)
	for _, suffix := range nonTermSuffixes {
		if strings.HasSuffix(key, suffix) {
			return
		}
	}

	if strings.Contains(key, ".") {
		return
	}

	source := strings.TrimSpace(pair.Source)
	if source == "" || markup.Strip(source) != source || markup.Strip(pair.Target) != strings.TrimSpace(pair.Target) {
		return
	}

	words := strings.Fields(source)
	if len(words) > 4 || utf8.RuneCountInString(source) > 40 || strings.ContainsAny(source, ".!?:;,()\"") {
		return
	}

	first, _ := utf8.DecodeRuneInString(source)
	if !unicode.IsUpper(first) {
		return
	}

	lower := strings.ToLower(source)
	entry := c.terms[lower]
	if entry == nil {
		entry = &termEntry{source: source, targets: map[string]int{}}
		c.terms[lower] = entry
	}

	entry.targets[strings.TrimSpace(pair.Target)]++
	if len(entry.keys) < 3 {
		entry.keys = append(entry.keys, pair.Key)
	}

	if strings.HasPrefix(key, "concept_") {
		entry.concept = true
	}
}

// IsTerm reports whether the game has a name with this text.
func (c *Corpus) IsTerm(text string) bool {
	_, ok := c.terms[strings.ToLower(text)]

	return ok
}

// Terms finds the game's names in a text, longest first: in "Building
// Throughput" the two words together, not each of them.
func (c *Corpus) Terms(text string) []Term {
	words := strings.Fields(markup.Strip(text))
	for i := range words {
		words[i] = strings.Trim(words[i], ".,;:!?()\"'“”„")
	}

	used := make([]bool, len(words))
	var found []Term
	seen := map[string]bool{}

	for n := 4; n >= 1; n-- {
		for i := 0; i+n <= len(words); i++ {
			if anyUsed(used[i : i+n]) {
				continue
			}

			phrase := strings.ToLower(strings.Join(words[i:i+n], " "))
			// A single word only counts when written like a name: "Enforced
			// Hegemony", not "power and hierarchy".
			if n == 1 && (len(phrase) < 4 || stopWords[phrase] || !startsUpper(words[i])) {
				continue
			}

			entry, ok := c.terms[phrase]
			if !ok || entry.untranslated() {
				continue
			}

			for j := i; j < i+n; j++ {
				used[j] = true
			}

			if seen[phrase] {
				continue
			}
			seen[phrase] = true

			found = append(found, entry.term())
		}
	}

	return found
}

// untranslated reports whether the game always keeps the text as it is.
// Those are mostly proper names, such as ship names ("Research"), and say
// nothing about how to translate the word.
func (e *termEntry) untranslated() bool {
	for target := range e.targets {
		if !strings.EqualFold(target, e.source) {
			return false
		}
	}

	return true
}

func (e *termEntry) term() Term {
	targets := make([]string, 0, len(e.targets))
	total := 0
	for target, count := range e.targets {
		targets = append(targets, target)
		total += count
	}

	sort.Slice(targets, func(i, j int) bool {
		if e.targets[targets[i]] != e.targets[targets[j]] {
			return e.targets[targets[i]] > e.targets[targets[j]]
		}

		return targets[i] < targets[j]
	})

	key := ""
	if len(e.keys) > 0 {
		key = e.keys[0]
	}

	return Term{Source: e.source, Targets: targets, Count: total, Key: key, Concept: e.concept}
}

func anyUsed(flags []bool) bool {
	for _, flag := range flags {
		if flag {
			return true
		}
	}

	return false
}

func abs(value int) int {
	if value < 0 {
		return -value
	}

	return value
}

// contentWords are the lower case words of a text worth matching on.
func contentWords(text string) []string {
	var words []string

	for _, word := range markup.Words(text) {
		word = strings.ToLower(word)
		if utf8.RuneCountInString(word) >= 3 && !stopWords[word] {
			words = append(words, word)
		}
	}

	return words
}

var stopWords = toSet(`a about above after again against all also am an and any are as at be because been before
being below between both but by can could did do does doing down during each few for from further had has have having
he her here hers herself him himself his how i if in into is it its itself just let me more most my myself no nor not
now of off on once only or other our ours ourselves out over own same she should so some such than that the their
theirs them themselves then there these they this those through to too under until up very was we were what when where
which while who whom why will with would you your yours yourself yourselves new one two may many much must upon
within without among however thus even still yet ever every`)

func toSet(words string) map[string]bool {
	set := map[string]bool{}
	for _, word := range strings.Fields(words) {
		set[word] = true
	}

	return set
}

// IsStopWord reports whether a word is too common to be a term.
func IsStopWord(word string) bool {
	return stopWords[strings.ToLower(word)]
}

func startsUpper(word string) bool {
	first, _ := utf8.DecodeRuneInString(word)

	return unicode.IsUpper(first)
}
