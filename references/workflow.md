# Workflow details

## Project file

`pdx-translate init --lang german,simp_chinese --references cmf,etf`, run in
the mod repository, creates its `translation/` folder:

```
translation/
  pdx-translate.json        the project file
  glossary/<language>.yml   the mod glossaries
  translation-report.html   written by validate --format html
```

```json
{
  "mod": "mod",
  "base_language": "english",
  "languages": ["german", "simp_chinese", "korean"],
  "references": ["cmf", "etf"],
  "glossary": "translation/glossary"
}
```

The project file is tracked in git and shared with everyone working on the mod,
so it holds no paths of one computer. Paths in it are relative to the
repository: the folder holding `translation/`, or the file's own folder with
`init --root`, which puts the file in the repository root.

The tool finds the project file from the working folder upwards, checking each
folder and its `translation/` subfolder, so every command works from anywhere in
the repository. `--config <path>` names a file directly.

## Settings

The game folder differs between computers, so it is kept in your own settings,
the same for all projects:

```
pdx-translate settings --game "E:/SteamLibrary/steamapps/common/Victoria 3"
pdx-translate settings                    # show the settings and where they are
```

They are stored in `pdx-translate/settings.json` in your user configuration
folder (`%AppData%` on Windows, `~/.config` on Linux, `~/Library/Application
Support` on macOS). `init --game` saves the folder there too.
`PDX_TRANSLATE_GAME` overrides the setting, which is useful in CI. A `game`
entry in the project file still works but is only used when neither is set.

Without a game folder, `validate` still works, but `context` has no game
terminology or examples, and the base-language `reference` check is skipped.

## Project file entries

- `mod`: the folder that holds `localization/`.
- `languages`: the languages this tool maintains. Other languages, such as those
  copied from English by a script, are left alone.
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
