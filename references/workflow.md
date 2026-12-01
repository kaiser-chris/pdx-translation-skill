# Workflow details

## Project file

`pdx-translate init --lang german,simp_chinese --game "<Victoria 3 folder>" --references cmf,etf`,
run in the mod repository, creates its `translation/` folder:

```
translation/
  pdx-translate.json        the project file
  glossary/<language>.yml   the mod glossaries
  translation-report.html   written by validate --format html
```

```json
{
  "mod": "../mod",
  "base_language": "english",
  "languages": ["german", "simp_chinese", "korean"],
  "game": "E:/SteamLibrary/steamapps/common/Victoria 3",
  "references": ["../cmf", "../etf"],
  "glossary": "glossary"
}
```

Paths in the file are relative to the file's own folder. `init` takes them
relative to the folder it runs in and converts them. With `init --root`, the
project file goes into the repository root instead, with `glossary` defaulting
to `translation/glossary`.

The tool finds the project file from the working folder upwards, checking each
folder and its `translation/` subfolder, so every command works from anywhere in
the repository. `--config <path>` names a file directly.

- `mod`: the folder that holds `localization/`.
- `languages`: the languages this tool maintains. Other languages, such as those
  copied from English by a script, are left alone.
- `game`: optional. Without it, `validate` still works, but `context` has no game
  terminology or examples, and the base-language `reference` check is skipped.
  `PDX_TRANSLATE_GAME` overrides it, which is useful in CI or on another machine.
- `references`: other mods (frameworks) whose localization is used to resolve
  `$keys$` and as additional examples.
- `glossary`: the folder of the mod glossary files (`<language>.yml`).
- `game_glossary`: optional. Left out, the game glossary built into the tool is
  used; `"none"` turns it off; a folder replaces it with that folder's
  `<language>.yml` files. See [glossary.md](glossary.md).

## Markers

`apply` ends every line it writes with `#loc:<source hash>:<output hash>`, two
CRC-32 hashes:

- If the source text no longer matches the source hash, the key is `stale` and
  needs retranslating.
- If the line's text no longer matches the output hash, a person edited it. The key
  becomes `edited` and is locked.

Lines with `#deepl:` came from pdx-deepl and count as `legacy-mt`. Lines without a
marker count as written by a person (`human`), unless they equal the source text
(`untranslated`).

Do not add, copy or "fix" markers by hand.

## After the source text changes

When the English text changes, the keys involved show up as `stale` and new keys
as `missing`. `context --next N` picks both up automatically:

```
pdx-translate status --lang german --list stale,missing
pdx-translate context --lang german --next 20
```

## Replacing the old DeepL translations

Translate `legacy-mt` keys file by file, so each file ends up consistent:

```
pdx-translate status --lang german --by-file
pdx-translate context --lang german --file gate_laws --include-legacy --next 25
```

## Validation in CI

`validate` exits with 1 when it finds errors (`--fail-on warning` to be stricter,
`--fail-on never` to only report). Without a game install, base-language
reference checks are skipped, and everything else still runs:

```
pdx-translate validate --lang all --severity error
```

## Output formats

- `--format llm` (default): compact text grouped by language and file, with texts
  only where they are needed. Use `--limit`/`--offset` to page through it, and
  `--check`, `--file` and `--key` to narrow it.
- `--format html`: a self-contained report with status bars per language and
  filterable issues. Give this one to people.
- `--format json`: for scripts.
