# E1.1 — Printed contents links
Base b483f1fbcda9189f76e4aa7071bbf878f13cee83. Staged only. Maximum 200 changed lines including tests, docs and notes.
Risk: item 3, shared article template and embedded identity.
## Specs
S1. Prefer native hyperref linktoc=all. Link titles, section numbers where present and printed page numbers to their headings with and without numbering. No extra mechanisms for dotted leaders. Preserve composition and verify the embedded pin.
S2. Apply TDD and permanently test distinct destinations of headings sharing a page, including an explicitly unnumbered heading. Verify effective hit areas and positions, not just page numbers. No new dependencies or public options.
S3. Qualify public M2 textual and M4 illustrated copies with depth 3 and both numbering modes. Preserve approved content and layout. Export PDFs, annotations, independent verification, RDD and SHA-256 evidence privately.
S4. No delivery, workflows, frozen work, regeneration or other increments. Keep prior out-of-scope follow-ups separate.
## Tasks
T1 S1–S2 worker implementation and tests; no commit
T2 S3 parent and independent verifier; no commit
T3 S3–S4 parent review and archive; no commit
## Log
L1. E1 approved tree integrated unchanged. Use the same editorial reference cases.
L2. RED: printed page targets absent in both modes. GREEN: native linktoc=all, eight cases, 27 hit points and three integrity checks. Swift/PDFKit used only for macOS test assertions.
