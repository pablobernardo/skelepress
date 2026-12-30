# E2.1 — Predesigned PDF front and back covers
Base f37f8788a6a3b025756eb2d53e677e4005fb49b4. One staged candidate, no commits or delivery. Joint ceiling 900 changed lines subject to review limits.
Risk: items 2 and 3 — resource admission, shared rendering and template.
## Specs
S1. Native project PDF accepts independent local PNG/JPEG document.metadata.cover-image and document.metadata.back-cover-image, independent of titlepage. Reuse M4 bounded reads, shared limits and safe staging. No arbitrary metadata or alternate input bypass. Reject unsafe/invalid resources before publication.
S2. Admit only dimensions compatible with physical page ratio up to pixel rounding (half pixel per dimension, maximum 0.10 mm total residual). Localized actionable diagnostics identify side, actual dimensions, expected ratio and recommended pixels. Preserve proportions without cropping, distortion or added margins.
S3. Share integrated TeX composition, first and last physical pages only, centered full sheet without headers, footers, visible numbers or automatic text. Flush pending content before back. Preserve interior geometry, logical numbering, E1/E1.1 navigation, metadata, Markdown and embedded integrity. No dependencies, fit modes, new formats, graphic generation, advanced layout or print features.
S4. RED/GREEN; exercise all eight combinations, exact and rounded ratios, incompatible images, transparency, unsafe/invalid inputs, aggregate limits, no partial output. Verify four edges, scale, page order, no blank pages, deferred content and interior invariants. Use public binary and isolated M2/M4 copies, technical patterns and representative book PDFs.
S5. Preserve private evidence, functional matrix and independent verification; active RDD and acknowledge applicable approvals. No delivery, workflows, installations, original project changes, regeneration, frozen candidates or future increments.
## Tasks
T1 S1–S4 — Worker: tests, implementation and usage guidance; verified, no commit.
T2 S4 — Parent: public qualification and visual evidence; verified, no commit.
T3 S5 — Parent and verifier: independent checks, review and archive; pending, no commit.
## Log
L1. Canonical and live remote base matched. Existing string metadata map retained; stricter graphic ratio than legacy. No change to configurations without graphic covers.
L2. RED unsupported profile; GREEN 21 focused cases, navigation, illustrations, catalogs and docs. Public qualification separate.
L3. Public M2/M4: 18 PDFs, 190 raster-identical interior pages at 96 dpi, 864 links, 20 graphic pages, five rejections. PDF placement rounding up to 0.0021 mm outside sheet; maximum measured horizontal gap 0.037 mm. Independent and RDD outcomes tracked separately to preserve reviewed bytes.
