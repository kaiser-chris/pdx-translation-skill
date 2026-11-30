# Style: Simplified Chinese

Derived from the game's own Simplified Chinese translation. When in doubt, run
`pdx-translate lookup --lang simp_chinese`.

## Voice

- **Event descriptions** speak as the player's nation, *我们*: *"在完成了对地峡的调查之后，我们现在应该探讨…"*
- **Event options** are short imperative or declarative phrases ending in `。`:
  *"提议修建运河。"*
- **Descriptions and tooltips** are neutral and written in a formal register.

## Placeholders and concepts

- Chinese doesn't inflect, so `$key$` and `[concept_x]` can almost always stay
  as they are. Don't put spaces around them: *"…为$concept_pops$，即[concept_culture]与[concept_religion]相同…"*
- Modifier names follow the game's pattern, usually without a separator:
  `$building_port$最大等级`.
- Measure words and particles go around the placeholder, never inside it.

## Typography

- Full-width punctuation: `，。：；！？（）`. Quotes: `“…”`.
- No spaces between Chinese characters and placeholders, numbers or concepts.
- Western proper names: use the established transliteration if the game has one
  (check with `lookup`). Otherwise keep the mod's glossary entry.

## Length

Chinese is about 30–50% of the English character count. A translation longer
than the English is probably padded.
