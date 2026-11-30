# Glossary

One file per language: `<glossary folder>/<language>.yml`. It makes every batch use
the same words for the mod's own terms, and `validate` checks translations
against it (`glossary` and `avoid` checks).

```yaml
language: german

# Style rules for this mod and language, shown at the top of every batch.
notes:
  - Fantasy races are nouns in plural (die Elfen, die Orks); adjectives elfisch, orkisch.

terms:
  - source: Supremacy           # English; plurals (s/es) match automatically
    target: Vorherrschaft
    forms: [Vorherrschaften]    # other forms that also count as correct
    avoid: [Vormachtstellung, Überlegenheit]  # never use these for this term
    note: Elven social law group.
  - source: Manaflow
    keep: true                  # stays untranslated
  - source: Gate
    target: Tor
    case_sensitive: true        # only "Gate", not the word "gate" inside a sentence
  - source: Arcanist
    source_forms: [Arcanists]
    target: Arkanist
    forms: [Arkanisten]

# $keys$ used as adjectives in front of nouns. A translation may replace the
# reference with a declined form instead of keeping $key$.
placeholders:
  orcish:
    forms: [orkisch, orkische, orkischen, orkischer, orkisches]
    note: Decline as an adjective, or rephrase as "der Orks".
```

## Matching

- A source term matches as a whole word, case-insensitively unless
  `case_sensitive` is set, plus an English plural ending. Text inside
  `$references$` and `[expressions]` is ignored.
- A translation satisfies the term if it contains `target` or one of `forms`
  anywhere, compounds included: `Vorherrschaftsgesetz` contains `Vorherrschaft`.
- Each `avoid` entry is reported wherever it appears in a translation whose source
  uses the term.

## Choosing terms

1. Run `pdx-translate terms --lang <lang>` to get candidates: capitalized phrases
   the mod uses often that the game does not define, and adjective placeholders.
2. For each candidate, run `pdx-translate lookup --lang <lang> "<term>"`:
   - The **game** section shows whether the game already has a translation for the
     word or a close relative. Prefer it: players know the game's vocabulary.
     For example, the game uses both `Vorherrschaft` and `Überlegenheit` for
     *Supremacy*, so decide which fits the mod.
   - The **mod** section shows how the mod translates it now, usually several ways.
     The status of each line (`legacy-mt`, `human`, …) tells you how much to trust it.
3. Choose one translation. Put the variants that are wrong under `avoid`.
4. Names of places, people and mod brands: usually `keep: true`.
5. Terms that are game concepts (`concept_*`) need no entry, because the game's
   translation is used through the concept key.

After editing the glossary, run `pdx-translate validate --lang <lang> --check glossary,avoid`
to find existing translations that disagree with it. Retranslate those keys with
`context --keys a,b,c --all`.
