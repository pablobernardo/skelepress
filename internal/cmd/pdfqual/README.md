# Internal PDF qualification

On macOS ARM64, run the internal project command from the project directory:

```sh
pdfqual -config skelepress.config.yaml -publish-dir publicaciones/edicion-01
```

`publicaciones` must already be a private physical directory, and `edicion-01`
must not exist. With no `-archive` or `-sha256`, project mode uses the embedded
`templates/default.tex`, `filters/inline-code-breaks.lua` and
`filters/heading-page-break.lua`. Each file must match its own reviewed SHA-256
pin. No archive, source toolkit directory or Go installation is needed to run
this binary; Pandoc and XeLaTeX are still required.

To use an external kit instead, supply both `-archive FILE` and `-sha256 PIN`
with an independently trusted SHA-256. The whole archive must pass V4-017
inspection. Missing, empty, duplicate or invalid members of the pair never
select embedded mode. Fixture mode still requires the external pair.
Neither the per-file pins nor the external archive digest establish publisher
authenticity or V4-036 release identity (channel, ref, platform and binary).
Include the repository [MIT license](../../../LICENSE), with its copyright and
permission notices, with any redistributed binary or substantial portion.
This internal command does not authorize distribution.

Use a stable local APFS temp root (the system temp directory is the default).
The tool resolves that root to a physical path before creating a private
`pdfqual-*` directory. For isolated evidence, use a separate empty mode-0700
`TMPDIR` for each run. Only embedded project mode accepts clean config and
destination paths relative to the invocation directory; dot components and
traversal are rejected. External mode still requires absolute paths. Workspace
and explicit tool paths must always be absolute. The publication parent must
be separate from the workspace; an existing destination is never replaced.

Project mode resolves each omitted tool (`-pandoc FILE`, `-xelatex FILE`) from
absolute entries on the caller's `PATH`. Empty and relative entries are
ignored. An explicit path takes precedence; an empty or invalid explicit
value is an error, not a request to search. If the first identified candidate
is unusable or is reached through the configuration's directory tree or the
invocation directory, qualification fails without trying later entries.
Trusted installation symlinks are supported, and the engine is still invoked
as `xelatex`. This is not a sandbox or protection against concurrent changes
to installations or paths. Fixture mode still requires both tool paths.

Managed workspaces are removed before successful publication and after failures
when cleanup is safe. If consumers may still be alive, leave the workspace and
any sibling `.stage-*` directory intact. Do not retry using those directories.
This does not make the tools a sandbox or guarantee cleanup on abrupt process
death. An explicit `-workspace DIR` still uses a caller-owned empty private
physical directory; `-workspace=` is invalid. Fixture mode (no `-config` or
`-publish-dir`) still requires its prepared `-workspace`.

## PDF navigation regression

On macOS ARM64, with Pandoc, XeLaTeX, Poppler's `pdftotext`, `pdftohtml`
and `pdfinfo`, and Apple Swift with PDFKit, run from the repository root:

```sh
go test -count=1 -v -run '^TestPDFNavigation$' ./internal/cmd/pdfqual
```

This renders the embedded article template and inspects visible heading and
contents numbers, internal links and physical destination pages at depths 1–6.
With numbering on and off, PDFKit also checks the title, any section number,
and the printed page number hit areas for a pair of headings on the same
page (one explicitly unnumbered), resolving each link to its heading's position.
An executable-related skip is not qualification evidence. To check the
embedded resource bytes and corruption rejection without external tools:

```sh
go test -count=1 -v -run '^TestEmbeddedPDFResources$' .
```

## Illustrated PDF regression

On macOS ARM64, run from the repository root with Pandoc, XeLaTeX (including
packages used by `templates/default.tex`), and Poppler's `pdftoppm` and
`pdftotext` on `PATH`:

```sh
go test -count=1 -v -run '^TestIllustratedPDF$' ./internal/cmd/pdfqual
```

The test skips only if a required executable is missing. A skip is not
qualification evidence. It builds the real `pdfqual` binary and a test kit
from the checkout. The portrait controls render a short caption and a wrapping
caption at `width=100%`, and an unsized image. No separately prepared kit is
needed.

At 72 dpi, a raster pixel is one PDF point. The test checks the four sides of a
900 × 2400 PNG's frame for continuity and clipped edges, verifies the 3:8 aspect
ratio, and measures printable bounds from the actual PDF page box inset by the
qualified template's 2 cm margin. It does not require the figure to be centered.
Raster comparisons allow two pixels for rounding and antialiasing. Text bounds
from `pdftotext -bbox` allow 0.25 pt at the printable margin. Every caption word,
including the final marker, must be below the image on the same page. Word tops
in the wrapped case must span at least 8 pt to distinguish multiple lines from
minor glyph-box differences.

To run only the editorial pagination regression:

```sh
go test -count=1 -v -run '^TestIllustratedPDF$/^editorial$' ./internal/cmd/pdfqual
```

A synthetic chapter places figures around a multipage table, with a heading
and text before and after the table. Every body marker must be present once and
in page order, so a line omitted from extraction cannot pass a bounds check
silently. Extracted body words must stay within the same 2 cm margin (0.25 pt
allowance). The test excludes the fixture's separate title page and recognizes
only its running title and centered folios in the running regions. It does not
assert an exact page count. Embedded and external runs must produce identical
merged Markdown, positioned text, and 72 dpi page rasters.
