# bookkit — build books with the skelepress toolkit

> **Stable 3.x reference.** The 4.x development payload retains both schemas,
> but has neither the Python builder nor the `book` command. Use the matching
> stable installation or checkout for the commands below; see the
> [migration guide](../../../docs/user/migration.md#bookkit-on-the-development-branch).

The Python builder turns declarative book manifests into
standard `skelepress.config.yaml` files and renders them through the public
`skelepress` CLI. It is a shipped, versioned tool: a consuming repository
uses it as-is instead of writing its own adapter, and the book format it
reads is governed by this tool's own contract, not by `skelepress.config.yaml`.

## The model

A **book project** is a directory that is one of two shapes:

- **Single volume** — a directory with a `manifest.yaml` and no
  `series.yaml`. The project directory is itself the volume, and its
  manifest carries every field: there are no defaults to merge.
- **Series** — a directory with a `series.yaml` holding the shared facts
  (collection, author, publisher, rights, language) and an ordered
  `volumes` list of volume directory names. Each volume directory has its
  own `manifest.yaml`, which may override any shared field.

A project without `series.yaml` is a single volume: one adapter handles
both shapes. The manifests primarily describe **what** each volume contains and
which of the toolkit's two outputs it produces (`formats`): no engine settings.
`running_headers` and `template` are optional, narrowly scoped typesetting
exceptions, like the contents-separator choices below. The tool turns that
model into one standard `skelepress.config.yaml` per volume and calls
`bin/skelepress render`. The toolkit never learns that manifests or series
exist.

## The folder convention

A volume's content conventionally lives in:

- `front-matter/` — pages before the numbered chapters;
- `chapters/` — the numbered chapters;
- `back-matter/` — pages after the chapters.

The folders sit at the **volume root**, beside the `manifest.yaml`: there is no
extra `content/` level to carry into a project.

**This layout is a convention, not a contract.** The manifest names each file
explicitly, so a project can use any folder names it likes; the tool never
validates the layout. Only `chapters_dir` has a default (`chapters`), and only
because the `ordered` chapters keyword needs somewhere to look.


### `toc_separators`

The contents are a single list, so the front matter, the chapters and the
appendices run together. The adapter separates them where it already writes the
structural switches — before the first chapter and before the first appendix —
and the volume chooses the mark:

| Value | What the contents shows |
| --- | --- |
| `none` | Nothing; the list stays as it is. |
| `space` (default) | A vertical gap before each block. |
| `rule` | A gap and a thin horizontal rule. |
| `label` | A gap and a bold word, from `toc_labels`. |

The block is self-contained: it defines the LaTeX it uses before using it, so a
volume built with a `--template` of its own compiles without that template
declaring anything. `toc_labels` is only read by `label`, and a volume without
back matter needs no `appendices` entry.

## `series.yaml` (series shape only)

Validated against `scripts/tools/bookkit/series.schema.json`.

| Field | Rule |
| --- | --- |
| `manifest_version` | Required integer, `1`. The version of this contract, independent of both the toolkit `VERSION` and the `skelepress.config.yaml` `version`. |
| `collection` | Name of the series; passed to pandoc as the `collection` metadata variable. |
| `author`, `publisher`, `rights`, `language` | Shared defaults; a volume's manifest overrides each of them. `language` must be one of the toolkit's supported codes (`en`, `es`, `pt`, `gl`). |
| `volumes` | Required, at least one entry. Ordered list of volume directory names relative to the series directory; the order is the build and reading order. |
| `running_headers` | Optional boolean shared PDF running-header request; a volume may override it, including with `false`. Omitted means no generated setting. |
| `formats` | Optional non-empty list of output formats, drawn from `pdf` and `epub`; default `[pdf]`. A volume's `formats` overrides it, and each volume's own list is what its generated `output.formats` declares. |
| `template` | Optional shared book template; a volume's `template` overrides it. A bare name (no path separator, no dot) is a shipped builtin template; any other value is a path relative to the directory holding this `series.yaml`, and it must exist. Default: the builtin `book`. |

## `manifest.yaml` (one per volume)

Validated against `scripts/tools/bookkit/manifest.schema.json`.

| Field | Rule |
| --- | --- |
| `manifest_version` | Required integer, `1`. |
| `profile` | Required string, `book` — the only profile that exists. Any other value is rejected. |
| `title` | Required, non-empty. Names the volume and, by the toolkit's slug rule, the output file: a single-volume project's file is `<title-slug>`, a series volume's is `<series-slug>-vol-<n>-<title-slug>` (the series slug from the series directory name, `n` the volume's 1-based position), so series artifacts sort together and identify their series without the folder tree. |
| `subtitle`, `date` | Optional; passed through to the document. |
| `isbn` | Optional; passed to pandoc as the `isbn` metadata variable so a consumer's own template can print it. |
| `audience`, `description` | Optional; passed as `document.metadata` entries in the generated configuration. |
| `collection` | Optional; in the single-volume shape the manifest may declare it, in the series shape `series.yaml` provides the default. |
| `author`, `publisher`, `rights`, `language` | Optional overrides of the `series.yaml` defaults; in the single-volume shape the manifest is their only source. |
| `chapter_start` | Optional integer, 1 or more. The volume's first chapter prints with that number: the generated mode file sets the LaTeX chapter counter to `chapter_start - 1`. |
| `running_headers` | Optional boolean, overriding the series value. Emitted as `pandoc.running_headers` only when declared or inherited. Strings are rejected. |
| `formats` | Optional non-empty list of output formats for this volume, drawn from `pdf` and `epub`; default `[pdf]`, or the series value. Written into the generated `output.formats`. A list without `pdf` keeps `xelatex` out of `runtime.required_commands`. |
| `template` | Optional book template for this volume, overriding the series value. A bare name is a shipped builtin template; any other value is a path relative to the volume directory, and it must exist. |
| `chapters` | Required, non-empty: either the keyword `ordered` or an ordered list of entries. |
| `chapters_dir` | Optional string, default `chapters`. Only read when `chapters` is `ordered`. |
| `front_matter`, `back_matter` | Optional ordered maps of **logical name to entry**; the render order follows the manifest order. |
| `toc_separators` | Optional, default `space`. Separates the contents into blocks at the two boundaries the adapter controls: none, space, a thin rule, or a bold label. |
| `toc_labels` | Optional map of `chapters` and `appendices` to the words `toc_separators: label` prints. Required by that style, and only for the boundaries the volume actually has. |

Every path in a manifest is relative to **the volume directory**.

### `running_headers`

A series can declare `running_headers: true` once; a volume's
`running_headers: false` opts that volume out. When neither manifest supplies
it, the generated configuration stays unchanged. Both manifest contracts and
the configuration contract remain version 1.

Enabled PDF jobs get `-V running-headers=true`. The shipped book template prints
book-title/current-chapter headers on both parities, abbreviating only repeated
header text. Cover/title, chapter-opening and intentionally blank pages have no
headers or rule. Numbered and starred chapters both update the current title;
sections do not replace it. The default article template uses top-level sections
instead. EPUB jobs get no header argument or metadata.

The enabled shipped PDF layout requires `truncate.sty`, checked by doctor and
by render before output creation; see [dependencies](../../../docs/user/dependencies.md).
Custom templates stay consumer-owned and implement the template variable
themselves; see the [page policy and adoption guide](../../../docs/user/usage.md#pdf-running-headers).

### `chapters: ordered`

The keyword form means: the chapters are every `*.md` file inside
`chapters_dir` (default `chapters`), taken in the toolkit's
**natural order** (digit runs compare numerically, so `02` comes before
`10`). A directory that does not exist, or that contains no `*.md` files,
fails the build. The explicit list form names the files and their order
directly and does not read `chapters_dir`.

### Entries

An entry is either a path string, or a mapping with:

| Key | Rule |
| --- | --- |
| `file` | Required path, relative to the volume directory. |
| `print` | Optional boolean, default `true`. `false` excludes the entry from the PDF silently: it is not read, not checked and not mentioned. |
| `optional` | Optional boolean, default `false`. `true` means the file may be absent: the tool skips it with a warning instead of failing. |
| `toc` | Optional boolean, default `true`. `false` prints the page but keeps it out of the table of contents: the adapter wraps the entry with the template's hide and show switches, so the page keeps its front-matter numbering and simply is not listed. |

The three entry rules, exactly:

1. A declared entry whose printable file is missing **fails** the build with
   the volume, the logical name and the path in the message:
   `volume 'volume-1': chapters entry '2' declares a missing file: chapters/02-the-tower.md`
2. An `optional: true` entry whose file is missing is **skipped with a
   warning** and the volume still plans (and renders).
3. A `print: false` entry is excluded **silently**.

`toc: false` is orthogonal to those three: the page still prints and only its
contents entry is dropped. A dedication usually wants `toc: false`; a prologue
usually does not, because readers navigate to it.

## How the mode files work

A book needs three LaTeX mode commands: `\mainmatter` before the numbered
chapters, `\appendix` before the lettered back matter, and, when a volume
continues a series, `\setcounter{chapter}{N-1}` so its first chapter prints
as chapter N. **The tool generates them into the run output**, so the
content files carry no LaTeX markers at all and stay PDF/EPUB-neutral
prose:

- `generated/00-mainmatter.md` — contains `\mainmatter`, plus
  `\setcounter{chapter}{N-1}` when the volume declares `chapter_start`;
- `generated/01-appendix.md` — contains `\appendix`; written only when the
  volume has printable back matter.

They are inserted into the reading order at the right places as ordinary
`input.explicit_files` entries. Generated files live in the run output,
never inside the content directories.

The switches are LaTeX, and a plan never carries LaTeX-only markup into an
EPUB. So when a volume's `formats` include `epub`, the generated entries are
gated to the format that can read them, and the EPUB job receives none of them:

```yaml
  explicit_files:
    - file: "generated/00-mainmatter.md"
      formats: [pdf]
```

A volume that asks for `pdf` only — or declares no `formats` at all — keeps
the plain string form, so its generated configuration is byte-identical to the
one produced before `formats` existed.

## The tool and `skelepress.config.yaml`

The tool emits a standard `skelepress.config.yaml` per volume and nothing else:
the configuration contract (`schemas/skelepress-config.schema.json`, `version: 1`)
is untouched, and the book manifest contract is separate — it has its own
schemas in this directory and its own `manifest_version`. Changing the book
format never changes the toolkit's configuration contract, and the tool can
be versioned without touching the CLI.

## Usage

```bash
# Validate the manifests and emit the generated configurations, no render:
python3 scripts/tools/bookkit/build.py --check path/to/book-project

# Validate, generate and render one or more projects:
python3 scripts/tools/bookkit/build.py path/to/single path/to/series

# Override the output directory (default: ./.skelepress):
python3 scripts/tools/bookkit/build.py --out path/to/out path/to/project

# A builtin book style by name:
python3 scripts/tools/bookkit/build.py --template book-novel path/to/project

# A book-class LaTeX template of your own:
python3 scripts/tools/bookkit/build.py --template path/to/book.tex path/to/project
```

The default output root is `.skelepress/` relative to the invoking working
directory, not the project directory. A single volume writes to
`.skelepress/<project>/`; a series writes to
`.skelepress/<project>/<volume>/`. Generated configurations, mode files and
rendered PDFs share that layout. `--out` replaces only the root; existing
`.output/` artifacts are left untouched.

Without `--template` and without a declared `template`, the generated
configurations carry the builtin name `book`: the toolkit ships
`templates/book.tex` inside the artifact, so the same project builds from a
checkout and from an installation.

Both manifests accept the same two forms, so a project can declare its design
once instead of passing a flag on every run:

```yaml
# series.yaml: every volume of the series
formats: [pdf, epub]
template: book-novel
```

```yaml
# volume-3/manifest.yaml: this volume only
formats: [epub]
template: design/volume-3.tex
```

Four things can decide a volume's template, and the first one present wins:

1. the `--template` flag, for every volume of that run;
2. the volume's `manifest.yaml` `template`;
3. the series' `series.yaml` `template`;
4. the builtin `book`.

The flag is a one-shot override: it ignores the declared values without
editing them, so one build with another paper size stays possible without
touching a manifest.

`--template` accepts either of the two forms the CLI help names — a builtin
template name or a template path:

- a **builtin style name** with no path separator and no dot (`book`,
  `book-novel`, `book-manual`, `book-kdp-5x8`, `book-kdp-digest`,
  `book-kdp-6x9`, `book-kdp-7x10`, `book-kdp-square`) is written to the
  generated configurations as-is, and the validator and the renderer resolve
  it inside the installation. The eight styles, their paper sizes and what each
  is for are tabulated in
  [the built-in book styles](../../../docs/user/books.md#built-in-book-styles).
- anything else is a **path to a book-class LaTeX template of your own** —
  relative to the working directory, or absolute — and the tool fails before
  building anything when the file does not exist. Use this form when your book
  needs its own design.

The flag resolves a path against the working directory. A **declared**
`template` resolves it against the directory holding the file that declares it:
the series directory for `series.yaml`, the volume directory for
`manifest.yaml`. A declared path that does not exist fails before anything is
generated, naming the volume and the path:
`volume 'volume-1': template file not found: <path>`. A bare name is never a
path, so an unknown style name is reported by `validate-config` with the list
of valid ones instead of being read as a file.

## Requirements

The same as any `skelepress` render (`pandoc`, a TeX engine, `python3`),
plus one YAML parser for the shared loader: PyYAML when importable,
otherwise Ruby's stdlib YAML through a subprocess — exactly like the
toolkit's own fallback. Without either, the tool fails with a clear
message.

The TeX engine is a PDF requirement, and `formats` decides who has it: a volume
whose list contains no `pdf` gets a generated configuration without `xelatex`
in `runtime.required_commands`, so preflight does not demand an engine for it.
The generated `pandoc.pdf_engine` stays as it is, because an EPUB job never
applies it.
