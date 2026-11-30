# Style: Korean

Derived from the game's own Korean translation. When in doubt, run
`pdx-translate lookup --lang korean`.

## Voice

- **Event descriptions** use the plain declarative style (해라체, `-다`):
  *"지협 측량 작업이 끝났다. 이제 … 문의할 차례다."*
- **Event options** use the same plain style: *"운하 건설을 제안한다."*
- **Concept descriptions and tooltips** use the formal polite style (합니다체):
  *"어떤 인간도 다른 인간을 소유할 수 없습니다."* Check the analogues for the kind
  of key you are translating.

## Placeholders and particles

- Placeholders are not inflected, but **particles** depend on the last syllable
  (은/는, 이/가, 을/를, 와/과, 으로/로). The game writes the particle directly after
  the placeholder: `[concept_culture]와`, `$concept_pops$으로`. Pick the particle
  that fits the placeholder's Korean text as shown under "What the references
  show in game".
- If that text can change (scripted names), prefer phrasings that need no
  particle right after the placeholder.
- Modifier names: `$building_port$ 최고 단계` (with a space, as in the game).

## Typography

- Standard Korean spacing (띄어쓰기). Quotes: `'…'` or `“…”`, following the game's
  usage in similar texts.

## Length

Korean is usually somewhat shorter than English in characters. Names and buttons
must stay short.
