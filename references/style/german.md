# Style: German

Derived from the game's own German translation. When this guide and the game
disagree, the game wins: check with `pdx-translate lookup --lang german`.

## Voice

- **Event descriptions** speak as the player's nation in the first person plural:
  *"Nachdem wir unsere Kartierung … abgeschlossen haben, sollten wir …"* The game
  rarely addresses the player as *du*. Don't use *du*, and use *Sie* only where the
  game does.
- **Event options** are short. Use infinitive constructions or short statements:
  *"Anbieten, den Kanal zu bauen."*
- **Tooltips and descriptions** are impersonal: *"Ein Bonus oder Abzug auf die
  maximale Stufe von $building_port$-Gebäuden."*
- **Imperatives addressed to the player**: rephrase impersonally. Prefer *"Noch X
  warten, bevor …"* or *"Erst in X möglich"* over *"Warte noch X"*.

## Terms and compounds

- Modifier names follow the game's patterns exactly:
  - `$building_x$-Maximalstufe` (hyphenated compound with the placeholder);
  - *Bonus oder Abzug* for "bonus or penalty".
  Always check the analogues `context` shows.
- When a placeholder or concept is the first part of a compound, attach it with a
  hyphen: `$building_port$-Gebäude`, `[concept_culture]-Wechsel`.
- Placeholders are not declined. Either build the sentence so the placeholder
  fits in its basic form, or use a glossary `placeholders` form or
  `[Concept('…', 'declined form')]`. *"$orcish$ Hegemonie"* is wrong, because
  `$orcish$` = *Orkisch*, uninflected. Write *"Orkische Hegemonie"* (with a
  glossary placeholder entry) or *"Hegemonie der Orks"*.
- *Pop* stays *Pop* (plural *Pops*), as in the game.

## Typography

- Quotes: `„…“`. Inside the game's own text, `„[Culture.GetName]“` is common.
- Dash: ` – ` (en dash with spaces).
- Numbers keep the game's formatting codes. Don't localize `$VALUE$`.
- Nouns are capitalized. Concepts keep their German noun capitalization even
  inside `[Concept('…', '…')]`.

## Length

German runs about 20–35% longer than English. Names and buttons have little
room. Prefer the shorter of two equally correct options, and compounds over
genitive phrases where the game does the same.
