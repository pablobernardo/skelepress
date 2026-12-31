# Usage — Skelepress

This guide explains how to consume the toolkit from any repository.

> Before you start: see `docs/user/install.md` to get `skelepress` on your PATH.

## Minimum requirements

- `pandoc`
- a TeX engine compatible with your template (for example `xelatex`)
- `python3`
- a YAML parser available (`PyYAML` or Ruby's stdlib YAML)
- `curl`
- `mmdc` (if you use the Mermaid filter)

> Recommendation: always run `skelepress doctor` before `render`.

## Examples in this repository

Each example is runnable and demonstrates a different corner of the contract, so
together they cover it instead of repeating it:

| Example | What it shows |
| --- | --- |
| `examples/ohmyfake/` | Defaults: `glob` plus `order: natural`, `toc_depth: 2`, a cover built from `document.*`, merged Markdown kept, the name as a slug of the title |
| `examples/manual/` | Explicit reading order, an original SVG from `media/`, a consumer-owned Lua filter with a visible **CHECK:** marker, and a sample [HTML branding stylesheet](#reader-presets-and-custom-css); also `toc_depth: 3`, `keep_merged_markdown: false`, an explicit `file_prefix` and `document.metadata` |
| `examples/no-titlepage/` | The smallest valid configuration, rendered in both formats, with `titlepage: false`: the document opens on the table of contents instead of a typeset title page |
| `examples/documentation/` | The toolkit's own documentation: an explicit reading order over every top-level guide in `docs/` (the navigation `README.md` and `brand/README.md` are deliberately excluded), with `base_dir` at the repository root, no filters and a numbered table of contents |
| `examples/book-kit/` | One tool, two book shapes: a single-volume project without `series.yaml` and a two-volume series with it, sharing series defaults with per-volume overrides, a `chapter_start` that continues the chapter numbering across volumes, and generated mode files (`\mainmatter`, `\appendix`) so the content files carry no LaTeX markers. Built by the shipped tool `scripts/tools/bookkit/build.py` through the `skelepress book` subcommand |

`examples/render-all.sh` renders every example: the four configuration-driven ones
(`ohmyfake`, `manual`, `no-titlepage` and `documentation`) through
`skelepress render`,
and the book example through `skelepress book`, because its volumes are declared
as manifests rather than as a configuration. The
content examples (`ohmyfake`, `manual`, `no-titlepage` and `book-kit`) are
original and released under CC0: they exercise the toolkit rather than serve
as product documentation. The `documentation` example renders the repository
documentation, which is MIT licensed.

### Consumer-owned media and filters

The manual's visual check in `examples/manual/chapters/05a-visual-check.md`
shows both extension points without changing the toolkit:

- The image basename `indicator.svg` resolves the authored SVG through the
  manual's declared `media` resource path, relative to `project.base_dir`.
- `filters.extra_lua_filters` registers the consumer's
  `examples/manual/filters/mark-check.lua`, with its registration relative
  to that base. It adds a bold **CHECK:** prefix only to an `operator-check`
  span; ordinary text is untouched. Consumer filters run after built-in filters.

Run `skelepress doctor -c examples/manual/skelepress.config.yaml`, then
`skelepress render -c examples/manual/skelepress.config.yaml` from the repository
root (or pass an absolute configuration path from elsewhere). In the visual-check
chapter, inspect the three labelled indicator positions and the prefixed
instruction. Removing the extra-filter registration preserves the original
instruction without the prefix. Lua filters execute consumer code: review them
before rendering an unfamiliar project.

### Command help

`skelepress help`, `skelepress -h` and `skelepress --help` show the command
summary, purpose descriptions and how to discover more detail. For book inputs,
options and examples, run `skelepress book --help` (or `skelepress book -h`).
Book help follows `SKELEPRESS_LANG` or the process locale; its existing options
and argument forwarding are unchanged. Other command details are documented in
this guide; not every command accepts its own `--help` flag.

Book inputs can be one or more volume directories with `manifest.yaml` or series
directories with `series.yaml`. `--check` validates and emits configurations
without rendering. By default, output goes to `.skelepress` relative to the
working directory and the template is the builtin `book`; `--out` and
`--template` override them.

### Books

A book is the same renderer with a `book`-class template and, when the volumes
are declared as manifests, one configuration per volume. The whole story —
manifests, the volume layout, `skelepress book`, the fields that shape a book,
the cover image and how the contents is separated — is
[`books.md`](books.md).

In short:

```bash
skelepress book --check examples/book-kit/single   # validate and emit the configurations
skelepress book --out ../.output examples/book-kit/single examples/book-kit/series
```

A volume's manifest can also declare what it produces (`formats: [pdf, epub]`)
and which book template it uses (`template`). A series shares both through
`series.yaml`, a volume overrides them, and the `--template` flag still outranks
the declared value. See
[Producing a PDF, an EPUB, or both](books.md#producing-a-pdf-an-epub-or-both)
and [Choosing the template](books.md#choosing-the-template).

The field reference for a manifest lives with the tool, in
[`scripts/tools/bookkit/README.md`](https://github.com/pablobernardo/skelepress/blob/main/scripts/tools/bookkit/README.md).

## Configuration contract

Each consumer repository defines its own `skelepress.config.yaml`.

There is no hidden baseline: the contract is exactly what `schemas/skelepress-config.schema.json` validates. The toolkit does not merge any defaults file, so everything the render needs is declared in your `skelepress.config.yaml`. Use `examples/ohmyfake/skelepress.config.yaml` as a starting template.

The only values the renderer applies on its own are historical in-code fallbacks for missing keys (engine `xelatex`, TOC enabled, template `templates/default.tex`); a valid config does not depend on them because the schema forces those keys to be declared.

Expected minimum fields:

- `version`
- `project`
- `document`
- `input`
- `output`
- `pandoc`
- `filters`
- `runtime`

`compat` is optional; its default is listed below.

### Semantics of the declarative fields

These fields are required in `schemas/skelepress-config.schema.json` and the runtime actually applies them. When they are missing, the renderer and the preflight use the defaults listed below (which match `examples/ohmyfake/skelepress.config.yaml`).

`input.order` — chapter ordering:

- `natural`: compares numeric runs as numbers, so `chapter-2.md` comes before `chapter-10.md`.
- `alphabetical`: lexicographic order by file name.
- Any other value is rejected in `render` with a localized message listing the accepted values (`natural`, `alphabetical`); it does not sort silently.
- It only applies when `input.explicit_files` is empty: an explicit list is respected as-is.

Cross-references between chapters — `[migration](migration.md)`:

- Chapters become sections of one document, so a link to another selected chapter file is rewritten to an internal anchor instead of pointing at a file the publication does not contain. It works in the PDF and in the EPUB, where the link resolves to the right spine document.
- A fragment selects the section, not the chapter: `[migration](migration.md#version-1-to-2)` lands on the `Version 1 to 2` heading of `migration.md`, in the PDF and in the EPUB. The target heading receives an explicit id derived from the chapter file and the heading text, so the link does not depend on how Pandoc names generated ids. Repeated headings in the target chapter are deduplicated (`ch-<file>-<heading>-1`, `-2`, …), and a heading that already carries an author-written `{#id}` keeps it.
- A fragment that names no heading in the target chapter falls back to the chapter anchor followed by a visible localized note — `section not found` in the default English catalog — instead of failing the render or pointing at nothing.
- Only the chapters something actually links to get an anchor, and a project with no cross-references produces exactly the same merged Markdown as before.
- A link to a file that is not part of the selection is left as written, and a fenced code block is never rewritten, so a chapter documenting the link syntax keeps its example.

`output.keep_merged_markdown` — fate of the merged Markdown:

- `true` (default): keeps the intermediate `.md` next to the PDF.
- `false`: deletes it only after all requested formats succeed. If any format fails, the `.md` is kept for diagnosis.

`output.formats` — what the renderer produces:

```yaml
output:
  # Keep your other output fields.
  formats: [pdf, epub]
```

- Omitted, or `[pdf]`: the typeset PDF described in the rest of this guide.
- `[epub]`: an EPUB3 publication with the same base name and an `.epub` suffix.
- `[pdf, epub]` (or the reverse order): both files in one invocation. Formats run in declared order; repeated formats run only once.
- A configuration generated by `skelepress book` declares the volume's `formats` list — from its `manifest.yaml` or inherited from `series.yaml` — as this field, so the book manifest is a book-level surface, not a second renderer. See [Books](#books).
- The list must be nonempty and contain only `pdf` and `epub`. The unreleased singular `format` field is rejected; replace `format: epub` with `formats: [epub]`.
- Preflight checks the union of requirements before rendering: any selection containing PDF requires its TeX engine. Explicit `runtime.required_commands` always apply.
- After preflight, all formats are attempted even if one fails. Successful files are retained; any failure returns exit 1 and identifies the failed format. This is not an atomic multi-file transaction.
- EPUB is assembled by pandoc, not typeset, so **no TeX engine is required**: `doctor` stops demanding one for these configurations, while every command declared in `runtime.required_commands` is still enforced. `pandoc.pdf_engine` and `pandoc.template` are PDF-only and are not applied.
- `--dry-run --json` keeps the existing version-1 plan for one unique format. Multiple formats use `{"plan_version": 2, "jobs": [...]}` with ordered version-1 jobs. Each job names its own artifact (`pdf` or `epub`); an EPUB command carries no engine, template, LaTeX-only variable or generated `\clearpage`.
- EPUB keeps Pandoc's default content styling and split chapters, but overrides the forced page break on each document's initial heading (including title and navigation). This targets redundant blank pages in Apple Books; reader acceptance remains a manual check.
- The internal EPUB title page has a centered, reflowable typographic layout: title/subtitle, separated credits, and smaller rights text. Spacing scales with text size; reader fonts and colors remain selectable. This is not an image cover and does not change PDF styling.
- EPUB tables use normal table layout, not horizontal scroll containers, so readers can paginate them. Long cell text and code keys may wrap within columns. PDF tables are unchanged; actual reader pagination still requires manual acceptance.
- EPUB uses real metadata: title, author and the other document text fields reach the publication, or `pandoc.metadata_file` takes precedence when configured. `document.language` remains authoritative in either case. PDF template variables and the cover switch remain PDF-only.
- An **existing** cover image is supported through `cover-image` in the metadata file, or through `document.metadata` when no file is configured. Nothing generates a cover. In the EPUB, Pandoc writes the image cover first and keeps its typographic title page after it, so a reader opens on the image and then shows the text page. The PDF prints the same image page; see `cover-image` under `document.*` below.
- Relative assets resolve from `project.base_dir`, which every render appends **last** to the resource path: a declared `pandoc.resource_path` keeps its priority, and a project-relative image resolves no matter which directory you run the command from. A relative `cover-image` is resolved by the renderer against `base_dir` for **both** formats, because neither Pandoc's EPUB writer nor LaTeX's `\includegraphics` reads the pandoc resource path.
- The emoji filter works in EPUB with one deliberate difference: an emoji inside a **heading** stays a character, while emoji in paragraph text still becomes an SVG image. The navigation document reuses headings, and EPUB requires a link to contain text, so an image there is invalid; Pandoc also writes its path relative to the text directory, which escapes the package from the navigation root. A reader renders emoji natively, so nothing is lost, and PDF output keeps its images. Mermaid diagrams are embedded as PNG resources either way.
- Ballot-box emojis come from the versioned `filters/emoji/` directory; other emojis are fetched once by the emoji preparation step.
- A diagram is embedded with the configured `filters.mermaid.background`. The PNG is cached by diagram content and effective background, not by the setting alone, so changing that setting only affects diagrams that were not rendered before. With the default `transparent`, EPUB and HTML output bakes a white background into the diagram PNG, because the transparent PNG alone can leave dark strokes hard to read in a reader's dark mode and readers such as Apple Books override the document stylesheet there; PDF output keeps the transparent PNG. A diagram whose Mermaid theme is designed for dark backgrounds needs `filters.mermaid.background` set explicitly, and the explicit choice is honoured in every format.
- No EPUB carries LaTeX-only markup: the `\clearpage` inserted between chapters for the PDF is never added to an EPUB, whatever `compat.legacy_clearpage_between_h1` says.
- Page breaks at heading boundaries are controlled by `compat.clearpage_between_heading_level` and the `{.page-break}` heading class; see [Page breaks at heading boundaries](#page-breaks-at-heading-boundaries).

`document.*` — metadata and cover page:

- With `pandoc.metadata_file` empty, the non-empty `title`, `subtitle`, `publisher`, `author`, `date` and `rights` fields are passed to pandoc as template variables (`-V field=value`) and fill the cover page of `templates/default.tex`.
- With `pandoc.metadata_file` set, they are **not** passed: the metadata file takes precedence (see 'Contract rules' in `docs/dev/architecture.md`).
- The output file name is a **slug**: `output.file_prefix` when declared, otherwise `document.title`. Lowercase, ASCII, dashes; accents are transliterated (`Informe Ñandú` becomes `informe-nandu`), so a name never needs quoting and can never escape the output directory. A volume built by `skelepress book` from a series composes its prefix as `<series-slug>-vol-<n>-<title-slug>`, so one series's files sort together (`scripts/tools/bookkit/README.md` holds the rule); a single-volume project keeps the title-only prefix.
- `pandoc.metadata_file` is **optional**: without it, `document.*` is what reaches the template, so a project needs no side YAML file.
- `document.language` (`en`, `es`, `pt`, `gl`, `fr`, `de`, `it`, `ca`, `nl`, `da`, `nb`, `sv`) selects the babel language and applies even when a metadata file provides the cover. The default is **English**.
- `document.titlepage` enables or disables the **typeset title page**. It is a typesetting decision, so it also applies with a metadata file. It does not affect the image cover page: a cover is not a title page, and a document that suppresses the typeset page usually still wants its cover.
- `cover-image` declares an **image cover page** for the PDF. Write it in the metadata file or in `document.metadata` (the same key the EPUB already reads — no new configuration field): `cover-image: "assets/cover.png"`. The shipped templates print the image on a full-bleed page **before** the typographic title page, scaled to fit the sheet with `keepaspectratio` through a `\newgeometry`/`\restoregeometry` pair, and the page prints even with `titlepage: false`. A relative path resolves against `project.base_dir`; an absolute path is left as declared. Without the key, nothing changes.
- `document.metadata` is a free-form map of scalar keys (`keywords`, `subject`, any template variable), passed only when no metadata file wins.

**Native Go PDF page layout (macOS ARM64).** Example for a bound A5 print
edition using `version: 1`:

```yaml
page:
  size: a5
  layout: two-sided
  margins: {top: 18, bottom: 18, inner: 15, outer: 13}
  binding_offset: 4
```

Choose `a4` (210 × 297 mm, the default), `a5` (148 × 210 mm), or `6x9`
(152.4 × 228.6 mm). This sets the physical size of every page, including covers.
Omit `margins` to use 20 mm on all sides; otherwise supply all four. Measurements
are numbers in millimeters, in whole or exact tenths. Top and bottom must each
be at least 16 mm, and inner and outer at least 10 mm. `binding_offset` defaults
to zero and adds nonnegative space to the inner edge in either layout. It is
subtracted once from the available width: the body after margins and binding
must be at least 106 mm wide and 140 mm high, excluding running heads and feet.

With `one-sided` (the default), inner is always left. With `two-sided`, inner
is left on odd physical pages and right on even ones. A graphical front
cover is physical page 1, so a body folio numbered 1 can be on the left-hand
page of the spread. Numbering resets do not change this, no blank pages are
inserted, and covers still fill the sheet.

Two-sided rendering requires XeLaTeX with a LaTeX kernel that provides the
`build/page/before` hook and `ReadonlyShipoutCounter`. Without either
capability the render fails without publishing; update your TeX distribution
or choose `one-sided`. One-sided layout does not require these capabilities.
Legacy rendering keeps each template's geometry and does not apply these fields.

**Native Go PDF covers (macOS ARM64).** Set either or both image paths under
`document.metadata`:

```yaml
document:
  title: My book
  titlepage: false
  metadata:
    cover-image: assets/front.png
    back-cover-image: assets/back.jpg
```

Paths are relative to `project.base_dir`. Use local PNG or JPEG files; absolute
paths, traversal, symlinks, metadata files and other metadata keys are not
supported. Covers and chapter illustrations share the same image limits: 20 MiB
and 24 megapixels per image, 128 distinct paths, 128 MiB and 96 megapixels total.

Export each image at the chosen page's aspect ratio: for example, 2100 × 2970
pixels for A4, 1480 × 2100 for A5, or 1800 × 2700 for 6 × 9 inches. An image may
round by up to half a pixel per dimension, provided fitting it inside the sheet
would leave at most 0.10 mm uncovered. A ratio error names the affected key and
page size, reports the actual pixel dimensions, and suggests an exact export
size. Covers are centered
and scaled proportionally just past the page edges to prevent white slivers,
clipping a fraction of a source pixel per edge without stretching the image.
They occupy the first and/or last physical page, without folios. They do not
change interior numbering or require the typeset title page. An invalid cover
prevents publication of both the PDF and its merged Markdown.

`filters.emoji.include_ballot_icons` — Markdown task checkboxes:

- `true` (default): `☐` (U+2610), `☑` (U+2611) and `☒` (U+2612) are replaced with their image from the emoji set.
- `false`: they are left as characters, without replacement.

`runtime.strict` — preflight severity:

- `true` (default): `doctor` fails with exit 1 if a command from `runtime.required_commands` or the TeX engine is missing.
- `false`: it reports them as warnings and exits with exit 0, **except the TeX engine**: without it there is no PDF, so its absence always fails even when `strict` is `false`.

### Optional settings and their defaults

A setting is required only when something reads it. These are optional, and the
renderer applies the value in the middle column when they are absent:

| Setting | Default | Matters when |
| --- | --- | --- |
| `compat` (whole section) | `legacy_clearpage_between_h1: true` | you want different page-break behaviour |
| `compat.clearpage_between_heading_level` | `1` (the legacy H1 rule) | you want chapters that start at `##` or deeper on a fresh page |
| `filters.emoji.emoji_dir` | `output/emoji` under `project.base_dir` | the emoji filter is enabled |
| `filters.emoji.include_ballot_icons` | `true` | the emoji filter is enabled |
| `filters.mermaid.output_dir` | `output/mermaid` under `project.base_dir` | the mermaid filter is enabled |
| `filters.mermaid.background` | `transparent` | the emoji filter is enabled. With `transparent`, EPUB and HTML renders bake a white background into the generated diagram PNGs, for dark-mode readers; an explicit background is honoured in every format ([details](#semantics-of-the-declarative-fields)) |
| `pandoc.metadata_file` | absent: `document.*` reaches the template | always |
| `pandoc.top_level_division` | absent: Pandoc's own choice | the template typesets top-level headings differently from Pandoc's default |
| `pandoc.running_headers` | `false` (no argument emitted) | a PDF template opts into book/chapter running headers |
| `output.file_prefix` | a slug of `document.title` | always |
| `output.formats` | `[pdf]` | you want EPUB, HTML or multiple formats |
| `output.html` (whole section) | the reader shell applied | you want to configure HTML output |
| `output.html.reader` | `true` | you want a bare HTML file with Pandoc's default template instead of the toolkit reader |
| `output.html.theme` | `default` | you want a different [reader layout preset](#reader-presets-and-custom-css) |
| `output.html.custom_css` | `[]` | you want [local stylesheets](#reader-presets-and-custom-css) embedded in the reader |
| `output.html.image_conversion` | `false` (images embedded as declared) | embedded screenshots or photos should travel as WebP |

A filter that is disabled does not need its settings: `enabled: false` is a
complete declaration. That is why the documentation example, which renders no
diagrams and no emoji, says only that both filters are off.

## CLI commands

Optional `make` shortcuts:

```bash
make doctor
make validate CONFIG=skelepress.config.yaml
make render CONFIG=skelepress.config.yaml
make bootstrap-yes
make bootstrap-ci
```

Check the CLI version:

```bash
skelepress --version
```

Show toolkit environment information:

```bash
skelepress info
skelepress info --json
```

In the V4 native Go CLI, `skelepress locale show` prints the effective interface
language and its source. `skelepress locale` and `skelepress locale ''` do the
same. The first nonempty value of `SKELEPRESS_LANG`, `LC_ALL`, and `LANG` wins,
in that order. If all three are empty or unset, the language is `en` and the
source is `default`. If neither the winning value nor its base language has a
catalog, the language is `en` but the original source is still shown. The native CLI
does not read or save locale preferences and does not support `locale set`.

Manage the CLI locale in the Bash CLI:

```bash
skelepress locale show
skelepress locale set es
skelepress locale set pt
skelepress locale set pt-BR
skelepress locale set pt-PT
skelepress locale set gl
skelepress locale set --project es
SKELEPRESS_LANG=pt-BR skelepress --help
SKELEPRESS_LANG=pt_PT skelepress --help
SKELEPRESS_LANG=pt-AO skelepress locale show  # falls back to pt
```

The CLI ships `ca`, `da`, `de`, `en`, `es`, `fr`, `gl`, `it`, `nb`, `nl`,
`pt`, `pt-BR`, `pt-PT`, and `sv`. Choose `pt` for general Portuguese,
`pt-BR` for Brazilian Portuguese, or `pt-PT` for European Portuguese.
Locale input is case-insensitive: `pt_BR` is equivalent to `pt-BR` and
`pt_PT` is equivalent to `pt-PT`. The CLI displays and saves the regional
catalog identifiers as `pt-br` and `pt-pt`. When there is no exact catalog,
the CLI tries the base language: `pt-AO` uses `pt`, `es-AR` uses `es`, and
`en-US` uses `en`. If neither matches, the CLI uses English; `locale set`
rejects an unsupported value instead of saving it.

The interface locale does not set `document.language` or change the language
of the rendered publication. The configuration still accepts `pt`, not
`pt-BR` or `pt-PT`.

`locale set <lang>` saves the global language in `~/.config/skelepress/config.env` (or `XDG_CONFIG_HOME/skelepress/config.env`) so it applies by default in future runs.

`locale set --project <lang>` writes `.skelepress.env` in the directory you run it from, so each consuming repository keeps its own language. The CLI looks for that file from the current directory upwards, which means running it from a subdirectory still finds the repository's setting. `SKELEPRESS_PROJECT_ENV` overrides the path when you need it.

Check whether there is a new stable version of the toolkit:

```bash
skelepress update --check
skelepress update
skelepress update --to v3.4.3
skelepress update --install-dir <path>
```

`update --check` reports the local version, the latest stable version and whether an update is available.

`update` installs the latest stable version for the current platform. After checksum
verification, it prints one localized line confirming that the artifact matched
the published checksum, before extraction. This confirms verification, not
installation success; a later extraction or installation step can still fail.
`--check` and `--dry-run` do not verify downloaded artifacts or print this line.

`update --to <tag>` installs a specific version (for example `v3.4.3`).

Layout managed by the updater (default paths):

- Toolkit versions under `~/.local/share/skelepress/versions/<tag>/`
- Active pointer at `~/.local/share/skelepress/current`
- Entrypoint at `~/.local/bin/skelepress`

Notes:

- `skelepress-dev` is reserved for local development and **does not allow** installation with `update`.
- The managed root comes from `SKELEPRESS_UPDATE_HOME`, then `SKELEPRESS_INSTALL_HOME` (the variable `install.sh` and `make install-local` already honour), then `~/.local/share/skelepress`.
- The binary directory comes from `--install-dir`, then `SKELEPRESS_INSTALL_DIR`, then the directory of the `skelepress` found on `PATH` when it is writable, then `~/.local/bin`. A declared location beats the `PATH` heuristic: the updater never relocates an installation that declared where it lives.

Useful flags:

- `--yes`: skips the interactive confirmation.
- `--dry-run`: shows the plan without writing to disk.
- `--install-dir <path>`: writes the entrypoint symlink into `<path>`. It does **not** move the managed root, which comes from `SKELEPRESS_UPDATE_HOME` or `SKELEPRESS_INSTALL_HOME` (default `~/.local/share/skelepress`); an isolated run needs the binary directory **and** the managed root declared, or the update acts on the real installation.

No token is needed: the update reads the public release metadata and downloads the
asset from the public release URL. Anonymous requests to the GitHub API are limited
to **60 per hour per address**, which a check uses one of.

If `update` reports that quota as exhausted, wait for it to reset. A private mirror
of the releases is not supported by this updater.

Validate the environment and dependencies:

```bash
skelepress doctor
```

Validate the configuration:

```bash
skelepress validate-config -c skelepress.config.yaml
```

The native 4.0 candidate also accepts `--config`. It requires an explicit file,
uses the last selection, and runs no render engine. See the [4.0 migration
guide](migration.md#native-configuration-validation) for local file admission,
YAML and stylesheet limits, and diagnostic differences. The native validator
checks that each `output.html.custom_css` entry is a readable UTF-8 regular file
on local APFS: 1 MiB per file and 8 MiB total, counting repeated references to the
same file once. It does not interpret CSS syntax, imports or assets.

`validate-config` applies strict contract validation (required, types and disallowed fields), aligned with `schemas/skelepress-config.schema.json`, plus functional validation of critical paths (`input.chapters_dir`, `pandoc.template`, `pandoc.metadata_file` when set, `filters.extra_lua_filters`). `input.order` is additionally validated against its `enum`: a value other than `natural` or `alphabetical` is rejected here, before it reaches the render.

The validator implements an explicit subset of JSON Schema (`type`, `properties`, `required`, `additionalProperties`, `items`, `minItems`, `minLength`, `minimum`, `enum`, `anyOf`), shared with the bookkit tool through `scripts/runtime/schema_runtime.py`. A test fails if the schema starts using any other keyword, so one can never be silently ignored.

`pandoc.template` is optional. Omitted, the render uses the toolkit's `templates/default.tex`. A **bare name — no path separator and no dot — selects a template that ships with the toolkit**: `book` resolves to `templates/book.tex`, which travels in the artifact, so the same configuration works in a checkout and in an installation. An unknown bare name fails naming the valid ones instead of being read as a path; anything else is a path resolved against `project.base_dir`. The full list of built-in names — eight book styles — is in [the built-in book styles](books.md#built-in-book-styles).

`pandoc.top_level_division` is optional and **PDF-only**. It maps one to one to Pandoc's own `--top-level-division` flag, so a top-level Markdown heading becomes the LaTeX command you name: `section` (Pandoc's default), `chapter` or `part`. `default` and an absent field pass no flag at all, so existing configurations keep Pandoc's behaviour. Any other value is rejected by `validate-config` naming the four valid ones.

**`default` is not equivalent to `chapter`.** It is `chapter` that makes the `book` class typeset a top-level heading as `\chapter` — the one that prints "Chapter 1" and lists the entry in the contents with a chapter number. `default` only lets Pandoc infer the division from the class, which does not guarantee a `\chapter`: a template that expects chapters must say `top_level_division: chapter` explicitly, the way `templates/book.tex` relies on the value the bookkit adapter emits.

Templates that expect chapters — the builtin `book` — pair with `top_level_division: chapter`; `templates/book.tex` relies on that and defines no heading commands of its own. The valid values, the error message and how a value becomes an argument live in one shared module (`scripts/runtime/top_level_division_runtime.py`), so `validate-config` and the renderer cannot disagree.

### Page breaks at heading boundaries

Two independent capabilities control where a page starts:

1. **Chapter boundary level.** `compat.clearpage_between_heading_level` is an
   optional integer between 1 and 6. Each chapter (except the first) whose
   first non-empty line is a heading at that level or shallower starts a new
   page in the PDF:

```yaml
compat:
  legacy_clearpage_between_h1: true
  clearpage_between_heading_level: 2
```

   The break is inserted by the merge step, exactly like the legacy H1 break,
   so no raw `\clearpage` reaches the Markdown sources and no EPUB plan ever
   carries one. Setting the key subsumes the legacy H1 rule: the flag no
   longer gates the decision, level `1` keeps the H1-only contract of the flag
   alone while the flag stays `true`, and `2` starts a page at `#` **and** `##`
   chapters. An out-of-range value is rejected by `validate-config` naming the
   key. Renders that do not name the key keep the `legacy_clearpage_between_h1`
   behaviour unchanged.

2. **The `{.page-break}` heading class.** Mark any heading for its own page,
   whatever the chapter boundaries say:

```markdown
## Clientes {.page-break}
```

   The always-on `filters/heading-page-break.lua` filter emits `\clearpage`
   before the heading in LaTeX output and removes the marker class there; in
   HTML and EPUB the heading keeps the class, and the shipped EPUB stylesheet
   exposes it as `break-before: page`, so readers honour it. The class travels
   with the chapter across formats and reordering, unlike raw `\clearpage`,
   which is invisible in HTML/EPUB. A heading marked for a break after another
   break never ships a blank page.

### The HTML format and its reader

`html` is a third value for `output.formats`:

```yaml
output:
  formats: [html]
```

One render produces one self-contained `.html` file: CSS and the reader script
travel inside the artifact, `--embed-resources` inlines images as data URIs, and
nothing outside the file is needed to read it. The document text is complete
from the start, so browser search covers the whole book.

The reader shell is a navigation aid, not a page engine. There is no pagination:
Pandoc's `--section-divs` gives every chapter its own section, a sticky sidebar
lists the table of contents with the active chapter highlighted, and
previous/next pagers connect the chapters when reading them one by one. On a
narrow window the sidebar steps aside
and the document reads as a normal web page. Dark colours follow the
`prefers-color-scheme` media query. Wide tables scroll inside the reading column,
even without JavaScript; use Tab to focus a table's scroll area and the arrow
keys to reach its other columns. Printing uses dark text on white, without the
reader controls, and wraps tables to fit the page. Select full view before
printing the whole book; chapter view prints only the current chapter.

The reader script is optional by design: without JavaScript the file is still a
complete book, navigable with the sidebar links. With it, a full-width reading
bar sits above everything and holds every control wherever the reader is: a
panel toggle that folds the side contents away and back, a chapter search box
listing matches in reading order, a light/dark toggle that overrides the system
colour preference and remembers the choice, and a chapter/scroll mode switch. In scroll mode the book is one continuous
document and no per-chapter pager is shown: the sidebar links already reach
every chapter, and a hairline rule separates the chapters from the second
onwards. In chapter mode (the default, and what the reader opens on)
only the current chapter is visible and compact previous/next pagers turn the
chapters like pages, one at the top of the chapter and one at its end —
native find-in-page then only sees the visible chapter, while the
reader's own search box still indexes the whole book. The mobile contents
drawer completes navigation on narrow screens. Images are marked `loading="lazy"` and `decoding="async"` through the
always-on HTML filter, so a reader moving around a large book does not pay for
every diagram up front, and supported browsers keep off-screen chapters
unrendered (`content-visibility`) until they approach the viewport.

Three boundaries are worth knowing:

- `pandoc.template` is a LaTeX asset, so it only applies to the PDF. The HTML
  reader uses the toolkit reader template, and a configured template is
  answered with a note in the render output.
- `output.html.reader: false` keeps the single-file behaviour but hands the
  document to Pandoc's default HTML template instead of the reader shell.
- `--embed-resources` needs Pandoc 2.19 or newer; `skelepress doctor` states the
  toolkit's tested baseline, and renders with older Pandoc fail loudly rather
  than producing a file that references paths it does not carry.

#### Reader presets and custom CSS

`output.html.theme` selects the reader's layout when you render. It is independent
of light or dark mode: every preset works in both palettes, and the reader's
light/dark toggle and saved colour preference still work. There is no preset
picker in the generated file. Omit `theme` to keep the `default` layout.

| Preset | Use it for |
| --- | --- |
| `default` | The existing reader, with its original appearance and behaviour. |
| `technical-compact` | Dense documentation: tighter spacing, compact code blocks and tables, a wider reading column, and a cool blue-slate dark palette. |
| `reading-comfortable` | Longer reading sessions: larger type, more generous spacing, a narrower reading column, and a warm, muted dark palette. |
| `field-guide` | Procedures and checklists followed while doing a task: clearly separated numbered steps, readable nested lists, and a warm low-glare dark palette; the light palette is the default's. |

Both `technical-compact` and `reading-comfortable` keep the default light
palette. Their dark palettes apply whether dark mode comes from the system
preference or the reader's saved choice.

`output.html.custom_css` is an ordered list of local, readable UTF-8 CSS files.
Omit it or set it to `[]` for no overrides. The renderer resolves relative
stylesheet paths against the effective `project.base_dir` (itself relative to
the configuration file), not the invoking shell's working directory. Relative
`url()` resources inside a stylesheet resolve from **that stylesheet's
directory**. Those resources must also be readable; data URLs and document-local
fragments such as `url(#accent)` are accepted.

The cascade is **reader base styles → selected preset → custom files in
list order**. Later rules of equal specificity win when otherwise equal in the
cascade; normal CSS specificity and `!important` still apply. Styles and their
resources are embedded in one HTML file. You can open it through `file://`
without a server or network connection, even after moving or deleting the
original stylesheets and assets. Keep the sources if you need to render again.

Reader tables sit inside a scroll container. A direct-child table rule such as
`section > table` no longer matches them; use `.reader-table-scroll > table`
to target the table inside the reader wrapper.

For simple branding, merge this fragment into your configuration:

```yaml
output:
  formats: [html]
  html:
    theme: technical-compact
    custom_css:
      - styles/brand.css
```

In `styles/brand.css` under the project base, override the accent token for
both palettes rather than copying the reader stylesheet:

```css
:root { --accent: #5b3c88; }
@media (prefers-color-scheme: dark) {
  :root:not([data-theme="light"]) { --accent: #d7b2ff; }
}
html[data-theme="dark"] { --accent: #d7b2ff; }
```

The repository ships this stylesheet in `examples/manual/styles/brand.css`.
To try it with the manual, add the `html` block above to the manual's existing
`output` section, leaving its usual PDF and EPUB formats alone. From the root,
run `skelepress render -c examples/manual/skelepress.config.yaml --formats html`.
Use `render --dry-run --json` to inspect the selected preset and resolved
stylesheet paths without writing the output or printing CSS contents.

`reader: false` selects Pandoc's normal HTML template. You may omit both options
or explicitly set `theme: default` and `custom_css: []`. A non-default preset or
a nonempty CSS list is a validation error, not an ignored setting.

Invalid CSS settings fail before any requested format writes or replaces output.
`@import` is not allowed; list each stylesheet in `custom_css` instead. Network
URLs (`http://`, `https://` and `//`) are not allowed; use local assets. A literal
`</style` sequence is rejected case-insensitively, even inside a CSS string or
comment. The English diagnostics for these checks are shown below; the CLI fills
in the file, line and URL where applicable:

```text
❌ Unsupported CSS in '{path}' at line {line}: @import is not allowed; list the stylesheet in 'output.html.custom_css'.
❌ Unsupported CSS URL in '{path}' at line {line}: {url}; use a local file, data URL, or document fragment.
❌ Unsafe CSS in '{path}' at line {line}: remove the HTML style closing sequence.
❌ Invalid CSS resource in '{path}' at line {line}: cannot read {url}; use a readable file relative to the stylesheet.
❌ Invalid CSS in '{path}' at line {line}: use a static URL or a well-formed CSS string.
```

#### Lighter embedded images (`output.html.image_conversion`)

Base64 inflates every embedded image by a third, so a book full of PNG
screenshots pays for its own weight. With `image_conversion: true` the render
converts the declared PNG/JPEG images to WebP before Pandoc inlines them:

```yaml
output:
  html:
    image_conversion: true
```

The rule favours fidelity: PNG images (screenshots, diagrams) are re-encoded
lossless, so text edges survive; JPEG images are converted with lossy WebP at
quality 85. A copy that is not smaller than its source stays untouched, as do
SVG, GIF and already-WebP images. The source files are never modified — the
WebP copies live in a working directory that Pandoc embeds and the render
removes afterwards. When the render ends, the output lists how many images were
converted and names anything it left alone.

WebP is optional: the system binary `cwebp` provides the codec and
`skelepress doctor` checks it whenever the configuration enables the option
(`make bootstrap` or `scripts/delivery/bootstrap.sh` install it; the package
is `webp` in apt/brew, `libwebp` in pacman, `libwebp-tools` in dnf/yum/apk).
Without it the render is not a failure: it continues embedding the
original images and says so in a note.

<!-- render: note on missing cwebp | ⚠️  WebP conversion is enabled but cwebp
     is unavailable; the HTML embeds the original images. The toolkit
     bootstrap installs it, or your package manager: apt install webp /
     brew install webp -->

The supported rule set is intentionally small: reference-style and HTML `<img>`
image syntaxes are not converted (they keep their original bytes, never a
render failure), and per-image quality configuration does not exist yet.



The artifact's page positions are its own visual layout and do not correspond
to the PDF's pagination: navigation is by chapter, which is the structure the
three formats share.

### PDF contents and section numbers

With the shipped default article template, `pandoc.toc` shows or hides the
printed table of contents. `pandoc.toc_depth` limits which heading levels it
lists without changing the headings in the body. `pandoc.number_sections`
controls visible numbering in both places independently of the contents depth.
The example configuration enables both switches and uses depth 2; these keys
are required in a valid configuration.

The article template lists and numbers Markdown H1–H5. A depth of 6 doesn't
add H6 entries: Pandoc renders H6 as text, not an article section. A heading
marked `{.unnumbered}` has no number but still appears in the contents when its
level is included. Each printed contents title, section number (when present),
and page number links to its heading. Other templates can have different
heading mappings and link behavior.

### PDF running headers

`pandoc.running_headers` is an optional boolean in configuration version 1:

```yaml
pandoc:
  # Keep your other required pandoc fields.
  running_headers: true
```

`true` adds only `-V running-headers=true` to PDF jobs, including when a
`pandoc.metadata_file` supplies the title. Omitted or `false` leaves existing
plans unchanged; strings such as `"false"` are rejected. EPUB jobs receive no
extra argument or metadata: running headers belong to the reading application.
Title precedence is unchanged: a configured metadata file still wins over
`document.title`.

Both shipped PDF templates place the **book title on the left** and the
**current top-level heading on the right**, on odd and even normal body pages.
The `book` template uses the current chapter; the default `article` template
uses the current section without changing the document class or heading levels.
Subordinate headings do not replace that title. Numbered and unnumbered
(`{.unnumbered}` / starred LaTeX) headings follow the same policy; before the
first top-level heading, the right side is empty. A LaTeX optional short heading
title, when supplied, is also used in the header.

Headers use 8pt italic text, two fixed-width regions and a gutter. Long titles,
including single long words, are abbreviated with an ellipsis **only in the
header**: title-page, contents and body text are not shortened. This does not
redesign legacy title-page typography; an exceptionally long unbroken word can
still overflow a large title or heading outside the header.

| Page | Enabled header policy |
| --- | --- |
| Normal body, either parity | Book title left; current top-level title right |
| Image cover and typeset title page | No header or header rule; existing empty page style preserved |
| Top-level heading page (numbered or starred), including the contents opening | No header or rule; the normal plain-style page-number footer remains |
| Class-inserted blank verso, or a deliberate blank marked `\\thispagestyle{empty}` | No header, rule or footer |
| Contents continuation | Same bounded headers; contents title remains current until the contents ends |

In an article, “heading page” means the entire page containing a top-level
section heading, even if that heading starts partway down it. Body pages resume
headers automatically. After the contents, the chapter side is reset until the
next top-level heading. With the option omitted or `false`, both templates keep
their historical headers, footers and layout (book chapter/section marks;
default article publisher/title).

The shipped implementation needs `truncate.sty` and `kpsewhich`; see
[optional PDF layout dependencies](dependencies.md). Doctor checks this only
for an enabled shipped PDF layout. Actual render also rejects a missing package
before creating output or invoking Pandoc; `--dry-run` remains dependency-free.
No new CLI flag or renderer is involved.

Consumer-owned templates are never rewritten. A custom template can adopt the
request with Pandoc's `$if(running-headers)$` conditional around its own header
layout, using the existing `title` and its own chapter marks. It remains
responsible for typography, overflow and suppressing headers on exceptional
pages. A template that ignores the variable retains its existing layout.

Render the PDF:

```bash
skelepress render -c skelepress.config.yaml
```

Inspect the render plan without executing anything:

```bash
skelepress render -c skelepress.config.yaml --dry-run
skelepress render -c skelepress.config.yaml --dry-run --json
```

Override the formats for one invocation, without editing the configuration. The
value is a comma-separated list validated against the same enum as
`output.formats` (pdf, epub, html); it wins for this run only, and `doctor`
applies the same override when checking the union of dependencies, so a single
HTML render never asks for the declared PDF engine:

```bash
skelepress render -c skelepress.config.yaml --formats html
skelepress render -c skelepress.config.yaml -f epub,html
skelepress doctor -c skelepress.config.yaml --formats html
```

`-f` is the accepted short form, matching the flag conventions of the CLI.

Note: a declared `pandoc.template` stays a PDF decision; an override selecting
`html` keeps the reader shell rules described above.

`--dry-run` prints the human-readable plan (chapters in effective order, merged markdown, output PDF and the pandoc invocation) and **writes nothing**: it creates no directories, generates no merged markdown, prepares no emojis and invokes no pandoc. With `--formats`, the plan reflects the override exactly as a full render would.

`--dry-run --json` emits the same plan as JSON on stdout (the validation banner goes to stderr, so stdout stays clean) with this shape:

```json
{
  "plan_version": 1,
  "toolkit": { "version": "2.0.0", "root": "/path/toolkit" },
  "config": { "path": "/path/skelepress.config.yaml", "base_dir": "/path/project" },
  "chapters": ["/path/project/chapters/chapter-2.md"],
  "pandoc": {
    "target": { "markdown": "...", "pdf": "..." },
    "argv": ["pandoc", "..."],
    "cwd": null
  },
  "env": {
    "PANDOC_EMOJI_DIR": "...",
    "PANDOC_EMOJI_BALLOT_ICONS": "1",
    "PANDOC_MERMAID_OUTPUT_DIR": "...",
    "PANDOC_MERMAID_BACKGROUND": "transparent",
    "PANDOC_MERMAID_BACKGROUND_EXPLICIT": "0"
  },
  "side_effects": {
    "keep_merged_markdown": true,
    "clearpage_between_h1": true,
    "heading_break_level": 1,
    "emoji": { "enabled": true, "dir": "...", "missing_svg": "...", "prepare_argv": ["python3", "..."] },
    "mermaid": { "enabled": true, "dir": "...", "background": "transparent" }
  }
}
```

The renderer exports `PANDOC_MERMAID_BACKGROUND_EXPLICIT` as `1` only when the configuration declares `filters.mermaid.background`; conformance fixtures that declare it record `1` with the same `transparent` value this default example records as `0`.

The plan is the verifiable contract of the render: it is what makes it possible to compare render implementations without reading code, and the shipped conformance suite enforces it. Four recorded cases in `tests/conformance/` are compared by `python3 scripts/dev/check-plan-conformance.py` over normalized plans; [the architecture guide](../dev/architecture.md) documents what is normalized and how to add a case.

### Quick drafts without a configuration

For loose Markdown files that just need a quick printed PDF — a draft, meeting notes, a single document — `skelepress draft` synthesizes the minimal configuration in memory and runs the same render pipeline:

```bash
skelepress draft notas.md agenda.md          # -> skeledraft-20261116-174500-0427.pdf
skelepress draft -t "Contract" doc.md       # manual title, slug-named output
skelepress draft -o /tmp/out.pdf doc.md     # explicit output path
```

Defaults are draft defaults, not book defaults: no table of contents, no title page, no numbered sections — just pagination with the toolkit's default template. Without `-t`, the output is named `skeledraft-YYYYMMDD-HHMMSS-NNNN.pdf` (local second-resolution timestamp plus a short random tail), so successive drafts sort by date and never collide — not even two drafts started within the same minute; `-t` names the output from the title slug (`<slug>-draft.pdf`, deterministic: a new draft with the same title replaces the previous one). `-o` places the PDF at the exact path you point it, replacing an existing file there.

All inputs must be existing Markdown files; relative paths are resolved from the directory you run the command from. The synthesized configuration is validated against the same schema contract as any configuration, and the mandatory preflight applies — so a missing `pandoc` or TeX engine fails with the same diagnostics as `render`. The command is fully additive: config-driven `render` behavior is unchanged.

## Recommended flow

1. Prepare/update `skelepress.config.yaml`.
2. Run `doctor` to check dependencies.
3. Run `validate-config` to catch contract errors.
4. Run `render`.
5. Run `update --check` periodically to review new stable versions.

## Conventions for consumer repositories

- Resolve relative paths against `project.base_dir`.
- Avoid hardcodes in local wrappers.
- Keep style overrides in your own templates, not in the core.

## Quick troubleshooting

- `doctor` fails: install the missing dependencies before retrying.
- `validate-config` fails: fix required fields / the YAML structure.
- **Code that will not wrap.** Both highlighted and untagged fenced blocks wrap
  at spaces and after `/`, `.`, `,` and `=`, rather than between arbitrary letters.
  Inline code has break opportunities after `/`, `.` and `=`. A single identifier
  wider than the available space can still overflow; it is not split at `_` or
  `-`. PDF text extraction can introduce line breaks, so check copied commands
  before running them.
- **Words split across lines.** The default template disables automatic syllable
  hyphenation in prose: a word such as `because` moves whole to the next line.
- **Headings at the bottom of a page.** The default template reserves space for
  headings and the start of their content, moving them to the next page when
  needed. This covers H1–H5, including H4/H5's paragraph-style headings. Pandoc's
  LaTeX writer emits H6 as plain text, not as a section heading; it does not get
  the same protection. To exercise page boundaries with prose, consecutive
  headings, lists, tables and code, run
  `python3 tests/integration/check-heading-pagination.py` (requires Pandoc,
  XeLaTeX and `pdftotext`). The review PDF stays under `examples/.output/`.
- **Symbols like ☐ ☑ ☒ ✅ ❌ ⚠ are blank in the PDF.** The default prose and mono
  faces do not contain those glyphs. The template maps exactly those six, and
  only those six, to GNU FreeSerif when it exists, in prose, inline code,
  untagged fenced code and highlighted fenced code: prose and code stay in
  their usual fonts, code remains textual, and the fallback does not depend on
  the emoji filter. The symbols appear as monochrome text glyphs, not as
  color emoji. Install the font to get them (Debian/Ubuntu:
  `fonts-freefont-ttf`; TeX Live/MacTeX normally ship it); without it — or
  without the `newunicodechar` package — the PDF degrades to the previous
  behavior and keeps the Missing-character warnings. Text extraction keeps the
  base symbols but not the invisible presentation selector: an input `⚠️`
  extracts as `⚠`.
- `render` fails with Mermaid: `mmdc` is on PATH but cannot launch a browser. `mermaid-cli` needs a Chromium that Puppeteer can find, and its own download is separate from the npm package. `skelepress doctor` renders a test diagram and reports the exact fix:
  - install the browser Puppeteer expects: `npx puppeteer browsers install chrome-headless-shell`;
  - or point it at a browser you already have: `export PUPPETEER_EXECUTABLE_PATH="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"`.
  A dropped diagram is not ignored: the merged markdown keeps the code block, `render` reports which diagrams failed and exits non-zero. To drop diagrams on purpose, set `filters.mermaid.enabled: false`. See `docs/user/install.md` for which of the two browser options to use and what not to hardcode.

## Configuration security

- Do not run `render` or `doctor -c` with a `skelepress.config.yaml` from an untrusted source.
- Pay special attention to `runtime.required_commands` and `filters.extra_lua_filters`.
- See the security policy in `.github/SECURITY.md`.

## CI integration

Suggested sequence:

1. `skelepress doctor`
2. `skelepress validate-config -c skelepress.config.yaml`
3. `skelepress render -c skelepress.config.yaml`

If `runtime.strict: true` (default), any missing dependency must fail the pipeline.

With `runtime.strict: false`, `doctor` downgrades missing dependencies to warnings: it still prints them and exits with exit 0. The only exception is the TeX engine: its absence always fails, because without it the PDF cannot be generated. Use it only in pipelines where the auxiliary dependency is resolved later (for example an image that installs it in a subsequent step).

## CLI tests and CI levels

How the suite is organised, what each level covers and how to trigger L2 or L3 by
hand are in `CONTRIBUTING.md`: it is material for whoever changes the toolkit, not
for whoever uses it.
