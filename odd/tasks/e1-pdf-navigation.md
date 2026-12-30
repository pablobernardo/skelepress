# E1 — Native PDF navigation
Base 01e9a6f72ca14bcb242de2f8b257e14e798e0a3f. Staged only, 350 changed lines including tests and notes.
Risk: item 3, shared default template and embedded identity.
## Specs
S1. Reproduce ineffective toc_depth and number_sections separately RED/GREEN with plain heading text. Trace YAML, validation, plan, actual Pandoc arguments, generated TeX, default template and physical PDF. Change only responsible components and verify embedded integrity.
S2. Check TOC on/off, supported depths, numbering on/off, defaults and explicit unnumbered headings. Check entries, visible numbering, internal links, destinations and body consistency.
S3. Exercise public CLI on three private kit copies with fresh destinations. Preserve illustrations, captions, tables and content without overflow; pagination may change. Do not copy legacy defects.
S4. Preserve private before/after evidence, PDFs, candidate identity, independent checks and SHA-256 manifests. Update capability matrix. Independent verification and RDD required. No delivery, workflows, governance changes, regeneration, E2 or frozen candidates.
## Tasks
T1 S1–S2 implementation, tests and docs; worker; no commit
T2 S2–S4 public qualification and independent verification; parent/verifier; no commit
T3 S4 RDD and final evidence; parent; no commit
## Log
L1. Remote baseline verified. Prior assessment archived separately with 239 verified entries.
L2. T1 RED: excess H2/H3, unwanted numbers and a misdirected starred entry. GREEN: eight navigation cases and embedded integrity. Actual Pandoc arguments were correct; the article lacked counter settings and a starred anchor. H6 is text in the tested writer.
L3. Public CLI: three first publications, 22 pages, 50 headings, seven image placements and captions. Text, Markdown, bounds and extracted images checked. Shared legacy CLI preserved streams after path normalization and corrected the same layout.
