# Style guides

One file per language, named like the game's language folder (`german.md`,
`simp_chinese.md`, `korean.md`, …). Read the one for the target language before
the first batch.

For a language without a guide:

1. Look at 10–20 of the game's translations: an event (`lookup --key "^canal_events\.1\."`),
   a concept description (`lookup --key "^concept_pop_desc$"`) and a few modifiers
   (`lookup --key "_max_level_add$"`).
2. Note the voice of events and options, the register of descriptions, how
   placeholders combine with grammar, quotes and punctuation, and length.
3. Write the guide here in the same structure as the others.

Rules for one mod only (such as how its fantasy races are named) go in the mod's
glossary `notes`, not here.
