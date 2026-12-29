# Internal PDF qualification

On macOS ARM64, project mode can allocate its own execution workspace:

```sh
TMPDIR="$private_temp_root" "$pdfqual" -config "$config" -publish-dir "$new_dir" \
  -archive "$archive" -sha256 "$trusted_pin"
```

Use a stable local APFS temp root (the system temp directory is the default).
The tool resolves that root to a physical path before creating a private
`pdfqual-*` directory. For isolated evidence, use a separate empty mode-0700
`TMPDIR` for each run. Config, destination, archive and tool paths must still be
absolute. The publication parent must be a separate private physical directory;
`-publish-dir` must not exist, even if it would be empty.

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

## Illustrated PDF regression

On macOS ARM64, run from the repository root with Pandoc, XeLaTeX (including
packages used by `templates/default.tex`), and Poppler's `pdftoppm` and
`pdftotext` on `PATH`:

```sh
go test -count=1 -v -run '^TestIllustratedPDF$' ./internal/cmd/pdfqual
```

The test skips only if a required executable is missing. A skip is not
qualification evidence. It builds the real `pdfqual` binary and renders three
projects in test temp directories: a short caption and a wrapping caption at
`width=100%`, and an unsized control. No external kit is needed.

At 72 dpi, a raster pixel is one PDF point. The test checks the four sides of a
900 × 2400 PNG's frame for continuity and clipped edges, verifies the 3:8 aspect
ratio, and measures printable bounds from the actual PDF page box inset by the
qualified template's 2 cm margin. It does not require the figure to be centered.
Raster comparisons allow two pixels for rounding and antialiasing. Text bounds
from `pdftotext -bbox` allow 0.25 pt at the printable margin. Every caption word,
including the final marker, must be below the image on the same page. Word tops
in the wrapped case must span at least 8 pt to distinguish multiple lines from
minor glyph-box differences.
