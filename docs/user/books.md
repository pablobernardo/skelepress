# Building a book

A book is not a second renderer. It is the same `skelepress render`, with a
`book`-class template and, when the book is declared as volumes, a manifest that
turns into one configuration per volume.

Configuration-driven rendering below uses the Bash/Python CLI, not the bounded
Go prototype. Choosing a book style does not require a manifest or the Bookkit
builder. Manifest examples here are **stable 3.x only**; see the
[Bookkit migration guide](migration.md#bookkit-on-the-development-branch).

## 1. From a configuration you already have

Set the template by its builtin name and say what a top-level heading is:

```yaml
pandoc:
  template: book
  top_level_division: chapter
```

`book` resolves to the template that ships inside the installation, so the same
configuration builds from a checkout and from an installed CLI. `chapter` is
what makes Pandoc emit `\chapter` for a top-level heading; `default` lets Pandoc
infer the division and does not guarantee one.

### Built-in book styles

| Style | Paper | Use it for |
| --- | --- | --- |
| `book` | A4 | General-purpose books with a serif layout. |
| `book-novel` | A4 | Fiction with generous margins, centered chapter openings, and EB Garamond when installed. |
| `book-manual` | A4 | Technical manuals with sans-serif headings and compact spacing for tables, code, and screenshots. |
| `book-kdp-5x8` | 5 × 8 in (12.7 × 20.32 cm) | Compact books with a literary serif layout. |
| `book-kdp-digest` | 5.5 × 8.5 in (13.97 × 21.59 cm) | Digest paperbacks with more room for text than 5 × 8. |
| `book-kdp-6x9` | 6 × 9 in (15.24 × 22.86 cm) | Trade paperbacks with a literary serif layout. |
| `book-kdp-7x10` | 7 × 10 in (17.78 × 25.4 cm) | Larger paperbacks with room for illustrations and tables. |
| `book-kdp-square` | 8.5 × 8.5 in (21.59 × 21.59 cm) | Illustrated square paperbacks without running headers by default. |

Set `pandoc.template: book-novel` in a configuration, or run
`skelepress book --template book-novel my-book` for a **stable 3.x** manifest project.
A template path still selects your own file instead of a built-in style.

The KDP styles are editable trim-size starting points, not automatic print
approval. Their template comments document gutter minimums by page count,
outside margins, and how to size the page when artwork requires bleed.

## 2. From manifests (stable 3.x only)

A **book project** is a directory with an optional `series.yaml` and one or more
volumes. A **volume** is a directory with a `manifest.yaml` and its content
folders beside it:

```text
my-book/
  manifest.yaml          # or series.yaml + one directory per volume
  front-matter/
  chapters/
  back-matter/
```

The names are a **convention, not a contract**: the manifest names every file,
and the tool never validates the layout. There is no `content/` level to carry
around.

Build it:

```bash
skelepress book my-book                  # one configuration per volume, then render
skelepress book --check my-book          # validate and emit the configurations only
skelepress book --out build my-book      # override the output root
```

By default, generated configurations and rendered PDFs go under
`.skelepress/<project>/` for a single volume, or
`.skelepress/<project>/<volume>/` for a series. The root is relative to the
working directory where you invoke the command, not the project directory.
`--out` replaces that root without changing the layout. Existing `.output/`
artifacts are not moved or removed; renderer paths in your own configurations
are unchanged.

The first build of the day keeps the date-only name, such as
`my-book-20261121.pdf`. If a planned output already exists, the next build
adds the local time (`my-book-20261121-150234.pdf`), and a repeat within that
second can add a counter (`my-book-20261121-150234-0002.pdf`). All volumes and
formats in the build share the suffix. Older artifacts are left in place;
clean them up periodically if you no longer need them. Use one build at a time
per output root: separate processes do not reserve filenames for each other.
`--check` still emits date-only configurations without rendering.

`skelepress book` forwards every argument to the shipped bookkit tool and
reports its own output and exit code, so anything the tool accepts works here.
The complete field reference — every manifest key, its type and its default —
lives with the tool, in
[`scripts/tools/bookkit/README.md`](https://github.com/pablobernardo/skelepress/blob/main/scripts/tools/bookkit/README.md). This
page is the story; that page is the contract.

## What a volume prints

In order: the image cover if one is declared, the typeset title page, the
contents, the front matter, the chapters, and the appendices.

The numbering follows the printed-book convention, and the two alphabets are
different things:

| Part | Division | Page |
| --- | --- | --- |
| Front matter | listed in the contents unless declared `toc: false` | roman: `i`, `ii`, `iii` |
| Chapters | arabic: `1`, `2`, … | arabic, continuing |
| Appendices | letters: `A`, `B`, … | arabic, continuing |

That is why an appendix entry reads `A Glossary …. 4`: the letter numbers the
division and the number numbers the page.

## The fields that shape a book

| Manifest field | What it does |
| --- | --- |
| `title`, `subtitle`, `author`, `publisher`, `date`, `rights`, `language` | What the title page and the metadata carry. In the series shape, `series.yaml` provides defaults a volume may override. |
| `front_matter`, `back_matter` | Ordered maps of logical name to file. An entry accepts `toc: false` to print without appearing in the contents, which is the right choice for a dedication. |
| `chapters` | Either an ordered list of files or the keyword `ordered`, which takes every `*.md` from `chapters_dir`. |
| `chapters_dir` | Folder for `ordered`; defaults to `chapters`. |
| `chapter_start` | The number the volume's first chapter prints with, so a second volume can continue the first instead of restarting at 1. |
| `running_headers` | Optional boolean request, emitted as `pandoc.running_headers`. A series can share it; a volume's explicit `false` overrides `true`. |
| `formats` | What the volume produces: `[pdf]` (default), `[epub]`, or `[pdf, epub]`. A volume's list wins over the series value. |
| `template` | The volume's book design: a builtin style name, or a path to your own template, relative to the file that declares it. A volume's `template` wins over the series value. |
| `toc_separators` | Separates the contents into blocks: `none`, `space` (default), `rule`, or `label`. |
| `toc_labels` | The words `label` prints, for `chapters` and `appendices`. |
| `volume`, `volume_label` | This volume's place in the series and an optional free-text label ("Volume 2", "Tome II"), exposed to templates as `$volume$` and `$volume_label$` the way `collection` and `isbn` are. `volume` is per-volume by contract: `series.yaml` may not declare it, and when a series build declares it the tool cross-checks it against the volume's position in `series.yaml`'s `volumes` list, failing with a message that names the volume, the declared value and the expected position. A single-volume build has no series position to check against. |

The generated configuration also carries what makes it a book: `template: book`
and `top_level_division: chapter`.

## Producing a PDF, an EPUB, or both

`formats` decides what each volume produces: a non-empty list drawn from `pdf`
and `epub`. It defaults to `[pdf]`, so a project that says nothing keeps
producing exactly what it produced before.

```yaml
# series.yaml — every volume of the series, unless a volume says otherwise
formats: [pdf, epub]
```

```yaml
# volume-2/manifest.yaml — this volume only
formats: [epub]
```

A volume's `formats` wins over the series value, and the list it ends with is
what the generated `output.formats` declares, so both artifacts come from the
same base name — `volume-1` — and differ only in the extension.

An EPUB is assembled by pandoc, not typeset, so a volume that does not ask for
`pdf` must not be made to look as if it needs TeX. The generated configuration
keeps `pandoc.pdf_engine` — PDF jobs still use it, and an EPUB job never
applies it — and leaves `xelatex` out of `runtime.required_commands`, so
`doctor` and `render` do not demand an engine for that volume. The LaTeX switch
files the adapter generates are gated to the `pdf` format for the same reason:
an EPUB job receives no raw LaTeX.

The values are the ones the toolkit already renders, and an unknown one fails
naming the field before anything is generated:
`'formats.[0]' must be one of: pdf, epub (got 'docx')`.

## Choosing the template

The book design is a field too: `template` in a volume's `manifest.yaml` for
that volume, or in `series.yaml` for the whole series.

```yaml
# series.yaml
template: book-novel
```

```yaml
# volume-3/manifest.yaml — its own design file
template: design/volume-3.tex
```

A bare name — no path separator and no dot — is one of
[the built-in book styles](#built-in-book-styles). Anything else is a path to
your own book-class LaTeX template, relative to the directory holding the file
that declares it (the series directory for `series.yaml`, the volume directory
for `manifest.yaml`) and required to exist, so a typo fails before anything is
generated: `volume 'volume-1': template file not found: <path>`. An absolute
path is rejected there: `volume 'volume-1': 'template' must be a builtin name
or a path relative to the directory holding the file, got: <path>`. The
`--template` flag is the one-shot way to use a file outside the project.

Four things can decide the template, and the first one present wins:

1. the `--template` flag, for every volume of that run;
2. the volume's `manifest.yaml` `template`;
3. the series' `series.yaml` `template`;
4. the builtin `book`, which ships inside the toolkit.

`--template` resolves its path against the working directory and applies to
the whole run, which is what makes it a one-shot override: a build on another
paper size stays possible without editing a single manifest.

## Requesting running headers

Set `running_headers: true` in a volume's `manifest.yaml`, or in `series.yaml`
to share the request across volumes. A volume can opt out with
`running_headers: false`. With neither declaration, generated configurations
remain unchanged; quoted strings are not booleans and are rejected.

The shipped book template prints the book title on the left and the current
chapter on the right, on both odd and even body pages. Headers use discreet 8pt
italic text and abbreviate long titles within fixed regions. Chapter openings,
title/cover pages and intentionally blank pages are exceptions; sections do not
replace the current chapter. Numbered and unnumbered chapters update the header
alike. Omitted or `false` preserves the previous book layout. The square KDP
style also supports this opt-in; its default pages have no running headers.

This optional typesetting choice is an explicit exception to the manifest's
content-first model, not a place to configure engines or renderer paths. The
generated configuration requests a PDF-only template variable; EPUB content is
unaffected and custom templates are never modified. See
[the full page policy and custom-template adoption](../user/usage.md#pdf-running-headers)
and [the optional TeX dependency](../user/dependencies.md) before enabling it.

## Separating the contents

The contents is one list, so the front matter, the chapters and the appendices
run together unless you separate them. `toc_separators: label` prints a word at
each boundary, which is what makes `A Glossary …. 4` readable:

```text
Contents
The Two Lights                    iii

Chapters
1  The North Road                   1
2  The Tower                        2

Appendices
A  Glossary                         4
```

```yaml
toc_separators: label
toc_labels:
  chapters: "Chapters"
  appendices: "Appendices"
```

Declare it in `series.yaml` to share it across volumes; a volume may override
it. A volume without back matter needs no `appendices` label, and asking for
`label` without the words fails naming the field.

## A cover image

Declare `cover-image` in the document metadata — the metadata file or
`document.metadata`, no separate field — and both formats use it:

```yaml
document:
  metadata:
    cover-image: "assets/cover.png"
```

The image prints on its own page before the typeset title page, and it prints
even with `titlepage: false`, because a cover is not a title page. A relative
path resolves against `project.base_dir`, so it works from any working
directory and in both formats.

## See it work

```bash
skelepress book examples/book-kit/single                 # default: .skelepress/single/
skelepress book examples/book-kit/series                 # default: .skelepress/series/<volume>/
skelepress book --out build examples/book-kit/single     # explicit: build/single/
```

The examples are the reference for both shapes: a single volume with every field
in one manifest, and a series where `series.yaml` holds the shared facts and
`volume-2` continues the chapter numbering with `chapter_start`.
