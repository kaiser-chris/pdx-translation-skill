# pdx-translate

Context-aware translation of Victoria 3 mod localization, built as a skill for
LLM agents (see [SKILL.md](SKILL.md)).

Tools that send one localization key at a time to a machine translator get
neither the game's terminology nor the mod's own earlier choices. The result is
translations like `"$elven$ Die Vorherrschaft …"`, *Supremacy* translated three
different ways, and modifier names that don't match the game's pattern. This tool
lets a language model translate whole batches, with:

- **the game's own translations as reference**: names the game already
  translates, keys of the same shape (`state_building_*_max_level_add` →
  `$building_x$-Maximalstufe`), and similar sentences, all taken from the roughly
  119k lines the game ships per language;
- **two glossaries per language**: the game's own vocabulary, built in (about
  210 terms for each of the game's ten languages), and a mod glossary for the
  mod's own terms, which can also override game terms and allows placeholders
  like `$orcish$` to be declined;
- **resolved references**: what each `$key$` and `[concept]` shows in game, so
  sentences can be built around it;
- **a validator** for markup, glossary use, length, stale and missing keys. It
  writes compact text for LLMs or an HTML report for people;
- **safe writing**: `apply` validates every translation, keeps file layout and BOM,
  and marks lines with source and output hashes. Lines edited by people are then
  detected and never overwritten.

## Install

Download the archive for your system from the
[releases page](https://github.com/kaiser-chris/pdx-translation-skill/releases)
and unzip `pdx-translate` into this folder's `bin/` (or anywhere on PATH):

| System | Archive |
|---|---|
| Windows | `pdx-translate_<version>_windows_amd64.zip` |
| Linux | `pdx-translate_<version>_linux_amd64.zip` |
| macOS (Apple silicon) | `pdx-translate_<version>_darwin_arm64.zip` |
| macOS (Intel) | `pdx-translate_<version>_darwin_amd64.zip` |

The wrappers `scripts/pdx-translate` (bash) and `scripts/pdx-translate.ps1`
(PowerShell) use that binary.

### Building from source (optional)

With Go 1.26+ installed, the wrappers build the binary themselves on first use
and whenever the sources change. To build it by hand:

```
go build -o bin/pdx-translate.exe ./cmd/pdx-translate
```

## Releases

The `Check` workflow vets, tests and builds every push and pull request on
Linux, Windows and macOS. A release is started by hand from the Actions tab
(`Release`, choosing patch, minor or major): it builds for Windows, Linux and
macOS (arm64 and amd64), tags the version and publishes the archives.

## Use

In a mod repository:

```
pdx-translate settings --game "E:/SteamLibrary/steamapps/common/Victoria 3"   # once per computer
pdx-translate init --lang german,simp_chinese            # translation/pdx-translate.json
pdx-translate validate                                   # compact text for an LLM
pdx-translate validate --format html                     # translation/translation-report.html for people
pdx-translate glossary init --lang german                # create the mod glossary
pdx-translate terms --lang german                        # glossary candidates
pdx-translate glossary add --lang german --source Supremacy --target Vorherrschaft
pdx-translate lookup --lang german "Supremacy"           # how the game and mod translate it
pdx-translate context --lang german --next 20            # next batch with full context
pdx-translate apply --lang german --input batch.json     # write a batch back
pdx-translate prune --lang german --dry-run               # list keys the source no longer has; without --dry-run, remove them
```

The full workflow is in [SKILL.md](SKILL.md) and [references/](references/).

## As a Claude Code skill

Clone this repository into your skills folder and add the release binary to its
`bin/` folder:

```
git clone https://github.com/kaiser-chris/pdx-translation-skill "$HOME/.claude/skills/pdx-translate"
```

Or link an existing checkout there, for example on Windows:

```
New-Item -ItemType Junction -Path "$HOME\.claude\skills\pdx-translate" -Target "<path to the checkout>"
```

Parsing is done by [pdx-parser-go](https://github.com/kaiser-chris/pdx-parser-go).
