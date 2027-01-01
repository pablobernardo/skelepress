# Migration guides

What a consuming repository has to act on when the toolkit version changes,
newest first. Toolkit versions and the configuration contract `version` are
independent.

## Quick PDFs on the development branch

The development Bash CLI rejects `skelepress draft` as an unknown command.
It does not create a temporary configuration, write a PDF or fall back to 3.x.
For loose Markdown, keep using a separate stable 3.x installation:

```sh
skelepress draft -t "Meeting notes" -o notes.pdf notes.md
```

Choose an unused output path: stable 3.x can replace an existing PDF.
To migrate, list the files in order in your project configuration, set the
title and PDF output there and run `skelepress render -c skelepress.config.yaml`.
Check pagination, title page, numbering and contents settings before publishing.

## Bookkit on the development branch

The Bash CLI rejects `book` without writes. The Python builder is gone;
there is no Go replacement or automatic fallback. Keep your manifests,
assets and outputs. For both example layouts in `examples/book-kit/`,
use the [stable 3.x CLI](install.md#quick-install-from-a-release-recommended-for-end-users)
instead of direct Python calls. Set `SKELEPRESS_3X` to its executable path:

```bash
"$SKELEPRESS_3X" book --check examples/book-kit/single
"$SKELEPRESS_3X" book --out build examples/book-kit/series
```

Existing configurations still work with `skelepress render -c skelepress.config.yaml`;
this does not convert manifests.

## Native PDF chapter discovery

For the native 4.0 PDF planner, use an explicit chapter list if filenames
contain non-ASCII characters and their reading order matters. List paths
relative to `chapters_dir` in the desired order. For example, to keep chapter 2
before chapter 10:

```yaml
input:
  chapters_dir: chapters
  glob: '*.md'
  order: natural
  explicit_files: ['chapter-2-café.md', 'chapter-10.md']
```

A nonempty list takes precedence over discovery. With `explicit_files: []`,
the planner supports only `*.md` directly in `chapters_dir`. Other patterns
are unsupported; if nothing matches, planning fails rather than returning an
empty plan. Neither case produces a partial plan.

- **Natural order:** All matched filenames must be ASCII. A single non-ASCII
  match rejects the whole plan. With ASCII names, `chapter-2.md` precedes
  `chapter-10.md`.
- **Alphabetical order:** To discover valid UTF-8 filenames automatically,
  set `order: alphabetical`. This compares names as written: `chapter-10.md`
  precedes `chapter-2.md`. Use the explicit list above if that is not the
  intended reading order.

This is a planning restriction, not a change to schema `version: 1` or to the
3.x renderer. It does not enable public PDF rendering in Go.

## Native configuration validation

This guidance applies to the native 4.0 candidate, not the 3.x Bash executable.
The configuration remains `version: 1`; do not change that value during migration.

```bash
skelepress validate-config --config examples/manual/skelepress.config.yaml
```

Pass `-c` or `--config` with a filename. Only the last selection is used, and it
must not be empty. There is no implicit discovery, defaults merge or fallback
loader. Native file admission is qualified on macOS ARM64 with local APFS. If
admission fails, select a regular file on a supported local volume instead. Linux
and Windows admission are not yet qualified. Validation does not run an engine
or create render outputs.

Use a single UTF-8 YAML mapping with unique keys, explicit values instead of
aliases and merges, and no explicit tags. For example, replace `!!int "01"` with
`1`, use `"1:30"` or `"2026-3-1"` for text, and use plain `true`, `false`, `null`
or `0.5` for typed values. This is the same schema; only inputs that relied on
legacy decoding or unrestricted reads need changes. Reduce overly large or deep
configurations, shorten long paths or link chains, and simplify numeric literals
without changing their meaning.

The native validator requires each `output.html.custom_css` entry to point to a
readable UTF-8 regular file on local APFS. The limit is 1 MiB per stylesheet and
8 MiB total per invocation; references to the same physical file count once.
A file that changes while it is being read may be rejected. These limits bound
content reads, not elapsed time. Validation does not check CSS syntax, imports
or assets; those are render preflight responsibilities.

Copy remote or unsupported-volume stylesheets to local APFS and update their
paths. Remove unused entries and trim or minify oversized stylesheets. The
following still selects a stylesheet relative to `project.base_dir`:

```yaml
output:
  html:
    custom_css: [styles/brand.css]
```

A rejection still reports the affected list index without exposing the path or
the underlying cause.

Automation should use exit status: `0` is valid and `1` is rejected. Diagnostics
are localized and written to stdout, with no validation output on stderr. Known
schema fields are reported where safe; untrusted keys, values, resolved paths and
underlying failure text may be omitted. Do not scrape diagnostic text as a data
format.

## 3.3.1 — EPUB Mermaid background default

EPUB and HTML renders bake a light background into the generated Mermaid images
by default, so diagrams stay legible in readers whose dark mode ignores the
document stylesheet. PDF output keeps the transparent image, and an explicit
`filters.mermaid.background` is honoured in every format.

A project that prefers transparent diagrams in its EPUB sets the value itself:

```yaml
filters:
  mermaid:
    background: transparent
```

This is a visible, non-breaking change in default behaviour: it changes how
shipped diagrams look, not what a configuration has to declare.

## 3.0.0 — clean break from pandoc-pdf

3.0.0 replaced the `pandoc-pdf` toolkit identity and its managed installation
layout with `skelepress`. There is no in-place upgrade from 2.5.2: no old
command shim, no environment-variable alias, no fallback configuration loader
and no duplicate release assets. The 2.5.2 updater hardcodes the old artifact
names and cannot reach 3.0.0.

Install 3.x as described in [docs/user/install.md](install.md), then remove the old
2.5.2 managed installation by hand; the new installation leaves it untouched.
Configuration contract `version: 1` is unchanged, and `skelepress.config.yaml`
remains the generated configuration file name.

## 2.1.0 — EPUB output and asset resolution

2.1.0 adds EPUB output and changes where relative assets are resolved. Published
2.0.1 configurations need no edits: `output.formats` is optional, omitting it
keeps the PDF behaviour, and configuration contract `version: 1` is unchanged.

### EPUB output

`output.formats: [epub]` produces an EPUB3 publication. It carries an existing
cover image declared through `cover-image` in the metadata file or in
`document.metadata`, embeds emoji and Mermaid resources, keeps cross-references
between chapters working as internal anchors — including a link fragment, which
lands on the target section rather than the chapter start — and drops LaTeX-only
markup such as the generated `\clearpage`. Nothing generates a cover, and PDF
output is unchanged.

### Relative assets resolve from the project base

`project.base_dir` is now appended last to the Pandoc resource path, so a
relative image or cover resolves regardless of the directory the command runs
from; a declared `pandoc.resource_path` keeps its priority, so anything that
resolved before still resolves. A project that relied on being invoked from a
particular directory should either run from the project base or declare that
entry explicitly.

### If you used the prototype format key

The singular `output.format` was a prototype on `main` and never shipped in a
release. If you used it, replace it. Before:

```yaml
output:
  format: epub
```

After (retain the other output fields):

```yaml
output:
  formats: [epub]
```

Use `formats: [pdf, epub]` to produce both in declared order, or omit the field
for the unchanged PDF default. An empty list, an unknown format, or the old
singular key fails validation before rendering. Duplicate formats run once.
Configuration contract `version: 1` is unchanged.

Multi-output is not transactional: preflight checks all requirements first;
after it passes, each format is attempted. A failed format causes exit 1,
successful files remain, and merged Markdown is retained for diagnosis.

### Integrations reading JSON plans

A single unique format retains the version-1 plan. A multi-format request
returns a version-2 envelope with ordered `jobs`, each a version-1 plan.
Check `plan_version` before reading the top-level `pandoc` object. No CLI
flags have changed. Existing PDF-only integrations keep their recorded plans.
