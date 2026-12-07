# Paradox localization markup

A line is `<space>key:<optional version> "text"`. Everything between the quotes is
the text. The game reads the text up to the last quote on the line, so an
unescaped `"` inside it usually survives, but write `\"` or typographic quotes
anyway.

| Markup | Example | Translation |
|---|---|---|
| `$key$` | `$building_port$` | Keep. It is replaced by that key's text in the player's language. |
| `$key\|format$` | `$concept_pops\|l$`, `$VALUE\|+=$` | Keep, including the format. Upper-case names are values filled in by the game. |
| `[concept_x]` | `[concept_culture]` | Keep, or write `[Concept('concept_x', 'declined form')]` when grammar needs a different form. |
| `[Concept('id', 'text')]` | `[Concept('concept_unit', '$concept_units\|q$')]` | Keep `id`; translate or decline the shown text. |
| `[Scope.Function]` | `[SCOPE.sCountry('target').GetName]` | Keep exactly. Quoted identifiers inside are code. |
| `@icon!` | `@warning!`, `@money!` | Keep. |
| `#code text#!` | `#bold 10#!`, `#v 180 days#!` | Keep the code and the closing `#!`. Translate the text in between. |
| `\n` | | Keep the same number of line breaks. |

## Checks and what to do about them

| Check | Severity | Fix |
|---|---|---|
| `missing` | error | Translate the key. |
| `markup` | error | A `$key$`, `[expression]`, `@icon!` is missing or added, or `#…#!` is unbalanced. Copy it from the source. |
| `bom` / `header` | error | The file is broken. Rewrite it through `apply`; never by hand. |
| `untranslated` | warning | Translate the key. A name that really stays the same can stay. |
| `stale` | warning | The source changed. Retranslate the key. |
| `glossary` | warning | Use the glossary's translation, or one of its `forms`. |
| `avoid` | warning | Replace the avoided word with the glossary's translation. |
| `length` | warning | Much longer or shorter than the source. Shorten, or check that nothing was left out. |
| `linebreak` | warning | Match the source's `\n` count. |
| `quotes` | warning | Use `\"` or typographic quotes. |
| `orphan` | warning | The key no longer exists in the source, so the game never shows it. `prune --lang <lang> --dry-run` lists them, `prune --lang <lang>` removes them. Lines a person wrote are listed as `(person)`: ask before removing those. |
| `duplicate` | warning | The key is defined twice in the mod. Tell the user. |
| `reference` | warning | The source text references a key that doesn't exist (often a typo in the source). Tell the user; this isn't a translation problem. |
| `legacy` | info | An old DeepL line. Retranslate it with `--include-legacy`. |
| `parse` | warning | The line is malformed. Tell the user if it is in the source language. |

## Placeholders and grammar

The game inserts `$key$` texts verbatim. They are never declined. In languages
with inflection, a sentence built around a placeholder must keep the
placeholder's text in the form it already has, or avoid the problem:

- Rephrase: `$orcish$ Hegemony` → `Hegemonie der Orks`.
- Use a hyphenated compound like the game does: `$building_port$-Maximalstufe`.
- If the glossary lists the key under `placeholders`, write the declined form
  directly: `Orkische Hegemonie`.
- For concepts, use `[Concept('concept_culture', 'Kultur')]`. The validator
  treats it as the same as `[concept_culture]`.
