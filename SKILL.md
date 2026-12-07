---
name: pdx-translate
description: Translate, validate and repair the localization of Victoria 3 (Paradox) mods, the l_<language> .yml files, with the game's own translations as context, a built-in glossary of the game's vocabulary and a mod glossary for consistency. Use when asked to translate a mod's localization, fix machine translations, check translations for broken markup or inconsistent terms, or produce a translation report.
---

# pdx-translate

You are the translator; `pdx-translate` gives you the context and checks your work.
It knows the game's own professional translations (about 119k lines per language),
the glossaries (the game's vocabulary and the mod's own terms) and every key's translation status, and it writes your
translations into the files without breaking them.

**Never edit localization .yml files by hand.** Always write translations through
`apply`. It validates them, keeps file layout, BOM and line endings, and records
which source text each translation was made from.

## Running the tool

Run the wrapper from this skill's folder:

```
<skill>/scripts/pdx-translate <command> [flags]       # bash / Git Bash
<skill>/scripts/pdx-translate.ps1 <command> [flags]   # PowerShell
```

The wrapper needs the `pdx-translate` binary. Get it from the
[releases page](https://github.com/kaiser-chris/pdx-translation-skill/releases):
download the archive for the system (Windows, Linux, macOS Apple silicon or
Intel) and unzip `pdx-translate` into `<skill>/bin/`, or anywhere on PATH.
Building it is optional: when Go 1.26+ is installed, the wrapper builds the
binary from source instead and rebuilds it whenever the sources change.

If the wrapper reports that `pdx-translate` is not installed, tell the user to
download it from the releases page; don't try to install Go for them.
`pdx-translate version` shows which version is in use.

Run it from anywhere in the mod's repository. It finds `pdx-translate.json` in the
working folder or a folder above it, or in their `translation/` subfolder, where
`init` puts it. `<command> -h` lists the flags.

The game folder is a setting of the computer, not of the project:
`pdx-translate settings --game <Victoria 3 folder>` saves it once for all mods.
If `validate` or `context` report no game references, ask the user for the
folder and set it this way; never write it into `pdx-translate.json`.

| Command | Use it to |
|---|---|
| `init` | create `translation/pdx-translate.json` and an empty mod glossary (once per mod) |
| `settings` | show or set the game folder for this computer (`--game <folder>`) |
| `validate` | check everything; default output is compact text for you, `--format html` writes a report for people |
| `status` | count keys per status, `--list missing,stale` to name them |
| `terms` | find mod terms and adjective placeholders that need glossary entries |
| `glossary` | `show` the glossary a batch uses, `init` the mod glossary, `add` a mod term |
| `lookup` | see how the game (and the mod) translates a word or key pattern |
| `context` | get the next batch of keys with everything needed to translate them |
| `apply` | write a JSON object `{"key": "translation"}` into the files |
| `prune` | remove orphaned keys, the translations of keys the source no longer has (`--dry-run` lists them) |

## Key status

`status`, `validate` and `context` label every key:

- `missing`: no translation. The game shows the raw key.
- `untranslated`: still the source text.
- `stale`: the source text changed since the key was translated.
- `legacy-mt`: old one-key-at-a-time DeepL output (`#deepl:` marker). Often wrong.
- `machine`: written by this tool (`#loc:` marker) and unchanged since.
- `edited`: written by this tool, then changed by a person. **Locked.**
- `human`: written by a person (no marker). **Locked.**
- `no-text`: nothing to translate, only markup.

Locked keys are never overwritten unless the user explicitly asks for it
(`apply --overwrite-locked`).

## Workflow

### 1. Get an overview

```
pdx-translate validate --lang german
pdx-translate status --lang german --by-file
```

Fix `error`s first. Markup errors break the text in game, and missing keys show
as raw keys.

### 2. Settle terminology before translating (once per language)

Consistency comes from two glossaries, which every batch and `validate` use
together. See [references/glossary.md](references/glossary.md).

- The **game glossary** ships with this skill for every language the game has (`glossaries/victoria3/<lang>.yml`,
  built into the binary). It holds the game's own words for its concepts:
  *Interest Group* → *Interessengruppe*, *Technology* → *Technik*. You don't edit
  it for a mod.
- The **mod glossary** (`translation/glossary/<lang>.yml` in the mod) holds the
  mod's own terms. It also overrides game entries where the mod uses a word
  differently: in a mod where *Party* means a dungeon party, not a political one.

Build the mod glossary before any bulk translation:

1. `pdx-translate glossary init --lang german` creates the file.
2. `pdx-translate terms --lang german` lists mod terms (Arcane Council, Magic Gate,
   …) and `$placeholders$` used as adjectives before nouns (such as `$orcish$`).
   Terms the game glossary already covers are left out.
3. For each term, run `pdx-translate lookup --lang german "<term>"`. It shows how
   the game translates similar words and how the mod translates the term today,
   which is often several different ways.
4. Choose one translation per term and add it:
   `pdx-translate glossary add --lang german --source "Arcane Council" --target "Arkaner Rat" --avoid "Geheimer Rat"`.
   Edit the file directly for notes and `placeholders`.
5. Check the game glossary against the mod: `validate --check glossary,avoid
   --severity info` lists where the mod uses a game word differently. If the mod
   means something else by it, add a mod entry for that source.
6. **Show the user the mod glossary (`glossary show --layer mod`) before bulk
   translation.** Mod-specific names are creative decisions that belong to them.

### 3. Translate in batches

Repeat until `context` reports nothing left:

```
pdx-translate context --lang german --next 20          # missing / untranslated / stale
pdx-translate context --lang german --next 20 --include-legacy   # also redo old DeepL lines
pdx-translate context --lang german --file gate_laws --all       # a whole file, any status
```

Read the whole batch, then write **one** JSON object holding every key in it, save
it to a scratch file, and apply it:

```
pdx-translate apply --lang german --input batch.json
```

`apply` rejects translations that have errors (broken markup) and names the
problem. Fix those keys and apply only them again. Warnings (`glossary`, `length`)
are written anyway, but read them and fix any that are real.

A batch's context lists, in order of authority:

1. **Glossary (binding)**: use exactly these translations. Entries marked `(mod)`
   are the mod's own terms; the rest is the game's vocabulary.
2. **Game terminology**: how the game translates names that appear in the batch.
   Use the game's word unless the glossary says otherwise.
3. **What the references show in game**: the text each `$key$` and `[concept]`
   turns into, in both languages. Build sentences around it.
4. Per key: **same kind of key in the game**. Keys of the same shape, such as
   `state_building_*_max_level_add`, must follow the game's pattern exactly.
5. Per key: **similar texts in the game**. These show the phrasing and register to
   aim for.
6. **Current**: the existing translation. For `legacy-mt` keys, keep only what is
   correct.
7. **Already translated nearby**: stay consistent with it.

### 4. Finish

```
pdx-translate validate --lang german
pdx-translate validate --format html                 # translation/translation-report.html
```

Give the user the HTML report and say what is left (counts per status).

## Translation rules

Full details are in [references/markup.md](references/markup.md) and the
language's style guide in [references/style/](references/style/).

- Keep every `$key$`, `$VALUE|format$`, `[Scripted.Expression]`, `@icon!`,
  `#format …#!` and `\n` exactly as in the source. Change only the words around them.
- Grammar beats word order. When a placeholder or concept has to be declined:
  - write `[Concept('concept_x', 'declined form')]` instead of `[concept_x]`;
  - for a `$key$` listed under `placeholders` in the glossary, write one of its
    declined forms in its place.

  Never put a placeholder in a spot where it breaks the sentence, such as
  `"$elven$ Die Vorherrschaft …"`.
- Do not translate proper names (places, characters, mod brand names) unless the
  glossary says so. Fantasy names stay as they are.
- Use typographic quotes for the language (German `„…“`, Chinese `“…”`). Escape a
  straight quote as `\"`. A real line break is not allowed; write `\n`.
- Match the length of the source. Names, buttons and modifiers have little space.
- When unsure how the game words something, run `lookup` instead of guessing.

## References

- [references/workflow.md](references/workflow.md): project setup, CI, retranslating after source changes, the marker format
- [references/glossary.md](references/glossary.md): glossary file format and how to choose terms
- [references/markup.md](references/markup.md): Paradox localization markup and what each check means
- [references/style/](references/style/): style guides per language, derived from the game's translations
