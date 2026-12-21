# V4-013 M1.4 — First native PDF
Darwin ARM64, isolated minimal fixture only. Base 5399d53. Bounded B1/B2 correction; staged verification and conditional workspace review. No commits or delivery.
## Specs
S1. Preserve V4-009. Supervise a dedicated process group through normal exit, cancellation and timeout. Test surviving descendants with resource access; prove absence before release or retire without cleanup/publication. Document identity and membership limits.
S2. Private sibling staging on local APFS. Verify Markdown and nonempty PDF before publishing both together in exclusively dedicated output; reject ambiguous ownership, preserve previous results and unrelated files on failure. Test failure and success.
S3. Validate before tools/output, reuse renderplan and V4-017 with independent archive pin and fresh borrowed directories. Explicit absolute tools and cwd, controlled environment and golden order, offline preflight, no TeX shell escape. Negative tests for invalid config, missing tools, bad digest and render failure.
S4. Run real isolated minimal.yaml via Go, retain output/report-recorded.md and output/report-recorded.pdf outside tracked content, inspect and report evidence. Run focused, suite, race, vet, formatting, modules, security and repository gates. No installs, public CLI, protected changes or SkeleLab.
S5. B1: complete required cleanup before atomic publication. Report post-publication cleanup separately, retaining unresolved artifacts without rollback. Cover immutable scratch and previous PDF.
S6. B2: bind the physical Pandoc engine to the absolute preflight path. Preserve the logical golden and disabled shell escape. Compare a fresh native render to retained legacy evidence.
## Tasks
T1 S1 worker process lifetime — uncommitted
T2 S2 worker publication — uncommitted
T3 S3 inline adapter and qualification — uncommitted
T4 S4 inline evidence — uncommitted
T5 S5/S6 inline corrections and regression tests — uncommitted
T6 S4/S5/S6 independent verification and conditional workspace review — uncommitted
## Follow-ups
- Compatibility: both 3.12.0 and Go number the headings despite number_sections: false. Preserve parity here; consider a separate cross-runtime compatibility decision.
- Before public CLI exposure, move operational supervision out of the test-only executable and requalify process lifetime.
## Log
L1 Authorized local implementation, controlled experiments and real PDF only. Preserve candidates for later independent verification and mandatory review.
L2 Baseline verified against remote. Archive reproduced with package-release.sh: 150916 bytes, SHA-256 deb1a4de34ce14a08e32e2ae0f546692fb9b57c80d513626b5847561f8f1851c independently recorded in v4-017-payload-identity.md. No archive-generated checksum used for trust.
L3 T1/T2 in parallel; T3 initial compile RED missing job/tool selection, then awaiting supervisor. Module verification and tidy diff clean; security threshold tests 8/8.
L4 T1 passed group and focused race checks with graceful/forced cancellation and timeout. Same-user group membership required; no session escape or external work delegation. T2 atomic directory exchange and exclusive publication passed, including rejection of invalid/truncated PDF framing after RED. Reused existing Darwin checks via a new private workspace predicate without changing interop. T3 rejection, tool selection, invocation and simulated retirement passed.
L5 T3/T4 first native success: Pandoc 3.15, XeTeX 3.141592653-2.6-0.999998 (TeX Live 2026), 4.08s. TestNativeFailure preserved both previous files. Successful qualification verified release and no staging residue. Opt-in tests: set M1_EVIDENCE to a fresh physical private directory, M1_ARCHIVE and M1_SHA256 to the independently pinned package and digest, M1_PANDOC and M1_XELATEX to trusted absolute paths, then go test -count=1 -v ./internal/minimalpdf -run '^TestNative'. Never reuse retired directories.
L6 Evidence retained under ignored build/v4-013-m1.4/output. PDF 8412 bytes 0319be3f1c2d16053b8cf427bdd5f5fb44c6e0df600155e4f786214400b05e72; Markdown 125 bytes 160cd62822f76e2fd397da1a54b5912ce106791110eeda6837ee9ce02191445b. Two A4 pages, Pagella, expected title and chapter order. Visible numbered headings despite number_sections: false and no numbering option; no template change or visual acceptance.
L7 Go suite, race, vet, gofmt, modules, gate 1201/0, 14 locales, 165 docs, 5 plans passed. Semgrep 3 raw/3 reviewed/0 blocking (container Git worktree metadata warning); Gitleaks 0. No native review transaction. Initial qualification only; directory scan omitted test files.
L8 The initial differential matched Markdown, extracted text and both page images. Independent tests on tree 414e9a2b2503185091847dcc60a57575ae91a8a9 reproduced post-exchange errors and a basename engine argument, not selection of a different engine.
L9 RED: both immutable cases returned errors after replacement; the physical engine was a basename. GREEN: required release and scratch cleanup precede rename; successful rename commits the pair. Failure removing displaced files returns a cleanup warning identifying the unresolved artifact, never an unpublished error. No automatic reversal.
L10 Pandoc 3.15 confirmed the absolute preflight engine and -no-shell-escape. Fresh native run: successful publication, no warning, no staging residue, toolkit directories empty. Markdown, extracted text and both A4 page rasters matched retained legacy evidence. No new legacy render.
