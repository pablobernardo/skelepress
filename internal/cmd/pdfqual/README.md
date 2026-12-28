# Illustrated PDF regression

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
