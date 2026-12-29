# Embed verified default PDF resources
Base 456d313287e2f0f8b6a3a84525f405cffd485402; Darwin ARM64 qualification. Staging only.
Risk: items 2, 3 (resource trust and shared qualification).
## Specs
S1. Embed only templates/default.tex, filters/inline-code-breaks.lua and filters/heading-page-break.lua directly with explicit Go patterns. Independent reviewed SHA-256 per file; reject each mismatch without fallback. No generation or compression. Share secure materialization, ToolkitResources lifetime and cleanup. Keep full V4-017 external inspection intact.
S2. Project pdfqual -config skelepress.config.yaml -publish-dir publicaciones/edicion-01 defaults to embedded resources only when both -archive and -sha256 are omitted. Preserve valid external pairs; reject partial, empty, duplicate or invalid input without fallback. Preserve fixtures, supervision, cancellation and exclusive publication. No new options, dependencies, environment or public changes.
S3. Document the embedded, external and release identities and MIT notice obligations. RED/GREEN, regressions, comparable binary size and repeat builds; check embedding on six targets without claiming native render support.
S4. Qualify outside checkout on private M2/M4 copies with normal PATH, no Go runtime requirement, external archive or original resource paths needed. Compare both modes against 21 reference pages, Markdown, PDF structure, text, rasters, image inventory, proportions and captions. Check source integrity, rejection, cleanup and no partial publication.
S5. Private persistent SHA-256 evidence per run including identity and outcomes, verified export before independent verifier exits. Ordinary native review and acknowledge approval only. Stop on verifier blocker, mandatory correction or escalation.
## Tasks
T1 [done] S1-S3 — implementation and regression checks; worker; no commit
T2 [done] S3-S4 — binary and editorial qualification; parent; no commit
T3 S5 — independent verification and review; parent; no commit
## Log
L1. Approved internal A1 increment only, no M3 interaction or delivery. Maintainer attributes all three resources to AI-assisted project development under MIT, no known conflicting third-party terms. Stop for concrete contrary evidence.

L2. CLI and three identity tests RED/GREEN; Go tests and vet passed. Base rejected the literal invocation with exit 2.

L3. Both modes matched 21 reference pages, seven captions, image lists, text and Markdown. Repeated Darwin ARM64 builds identical, 8113362 bytes vs 8062274. Race, modules, 105 regression checks and six embedding builds passed. Freeze at staging; subsequent verification recorded separately.
