# Glossaries

Every batch and every `validate` run uses two glossaries per language, merged:

| Layer | File | Holds | Who changes it |
|---|---|---|---|
| game | `glossaries/victoria3/<language>.yml` in this skill, built into the binary | The game's own words for its concepts, taken from Paradox's translation | Improved here, for all mods |
| mod | `<glossary folder>/<language>.yml` in the mod (default `translation/glossary`, next to `translation/pdx-translate.json`) | The mod's own terms, style notes and declinable placeholders | The mod |

A mod entry with the same `source` as a game entry replaces it. Notes of both
are shown, game notes first. `pdx-translate glossary show` prints the merged
glossary with each term's layer, and lists the game terms the mod overrides.

In `pdx-translate.json`, `game_glossary` selects the game layer:

- left out: the built-in game glossary;
- `"none"`: no game glossary;
- a folder: its `<language>.yml` files replace the built-in ones.

## File format

Both layers use the same format.

```yaml
language: german
inflected: false   # true for languages whose word endings change (see Matching)

# Style rules, shown at the top of every batch.
notes:
  - Fantasy races are nouns in plural (die Elfen, die Orks); adjectives elfisch, orkisch.

# $keys$ used as adjectives in front of nouns. A translation may replace the
# reference with a declined form instead of keeping $key$.
placeholders:
  orcish:
    forms: [orkisch, orkische, orkischen, orkischer, orkisches]
    note: Decline as an adjective, or rephrase as "der Orks".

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
```

## Matching

- A source term matches as a whole word, case-insensitively unless
  `case_sensitive` is set, plus an English plural ending. Text inside
  `$references$` and `[expressions]` is ignored.
- The longest term wins: in *Interest Groups*, `Interest Group` matches and
  `Interest` does not. A mod term *Magic Technology* therefore keeps the game
  term *Technology* out of that text.
- A translation satisfies the term if it contains `target` or one of `forms`
  anywhere, compounds included: `Vorherrschaftsgesetz` contains `Vorherrschaft`.
- With `inflected: true` at the top of the file (the Polish, Russian and Turkish
  game glossaries set it), other endings of each word count too: every word of
  four letters or more loses its last one or two letters and may end in any
  letters, so *Заинтересованная группа* also matches *заинтересованной группы*.
  The setting carries over to the mod glossary of that language.
- Each `avoid` entry is reported wherever it appears in a translation whose source
  uses the term. An avoided word must never be part of the target itself.

`validate` reports a missing mod term as a `glossary` **warning** and a missing
game term as `glossary` **info**, because the game itself is not fully consistent.
Use `--severity info` to see those. An `avoid` hit is always a warning.

## Building a mod glossary

1. `pdx-translate glossary init --lang <lang>` creates the file from a template.
2. `pdx-translate terms --lang <lang>` lists candidates: capitalized phrases the
   mod uses often that neither glossary nor the game's names cover, and
   adjective placeholders.
3. For each candidate, `pdx-translate lookup --lang <lang> "<term>"`:
   - The **game** section shows whether the game already has a translation for the
     word or a close relative. Prefer it: players know the game's vocabulary.
     For example, the game uses both `Vorherrschaft` and `Überlegenheit` for
     *Supremacy*, so decide which fits the mod.
   - The **mod** section shows how the mod translates it now, usually several ways.
     The status of each line (`legacy-mt`, `human`, …) tells you how much to trust it.
4. Choose one translation and add it:

   ```
   pdx-translate glossary add --lang german --source Supremacy --target Vorherrschaft \
     --forms Vorherrschaften --avoid Vormachtstellung --note "Elven social law group."
   pdx-translate glossary add --lang german --source Manaflow --keep
   ```

   `add` keeps the file's comments and refuses to change an existing entry
   unless `--replace` is given; `--replace` writes the entry anew, so repeat
   every field you want to keep. Notes and `placeholders` are edited in the
   file directly.
5. Names of places, people and mod brands: usually `--keep`.
6. Check where the game glossary clashes with the mod:
   `pdx-translate validate --lang <lang> --check glossary,avoid --severity info`.
   When the mod uses a game word for its own thing (*Party* for a dungeon party,
   *Dominion* in a realm's name), add a mod entry for that source; `add` says
   when it overrides a game term.
7. Terms that are game concepts (`concept_*`) referenced as `[concept_x]` need no
   entry: the game's translation comes through the concept key.

After editing, run `pdx-translate validate --lang <lang> --check glossary,avoid`
to find existing translations that disagree, and retranslate those keys with
`context --keys a,b,c --all`.

## Extending the game glossary

The game glossary belongs to this skill and serves every mod. There is one for
every language the game ships: German, French, Spanish, Brazilian Portuguese,
Polish, Russian, Turkish, Japanese, Korean and Simplified Chinese. All cover
the same terms (a few are left out where the game itself uses several words
for them), so a term added to one should be added to all, with each target
taken from that language's game files. Add other words the game uses for the
same thing as forms.

Add a term only when it is the game's word (check with `lookup --game`), it
shows up in plain text in mods, and a translator without the game at hand would
likely pick another word. Leave out terms that translate to the obvious word
and English words that mostly aren't game terms. Run `go test ./internal/glossary`
after editing; it checks that every file loads, covers the core terms and that
no `avoid` entry is part of its own target.

Only the German glossary has `avoid` lists so far. Add them for another
language only for words a native speaker confirms are wrong in every context.
