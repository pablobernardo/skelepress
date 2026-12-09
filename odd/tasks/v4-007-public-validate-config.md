# V4-007 — Public `validate-config` (CFG-01)

Status: Approved for implementation and verification only. Base: integrated PR #302 tree `d9e85c0deda040fa5491d0ccad3c0b4727117727`, shared by `70f2f89b45d4bc5cff473075aafcbb51da706b2f` and the local delivery commit `5c3d7358b6b91206a20870857974a0ea3ff2ef26`. Preserve the two existing unstaged argument-adapter files.

## Specs

1. S1 — Make Go `validate-config -c` and `validate-config --config` use the preserved argument adapter and existing native validation pipeline. The final explicit nonempty operand is required. No discovery, defaults merge, legacy backend or ordinary-open fallback. Keep `render` unavailable; execute no external engine.
2. S2 — Preserve legacy `0` for valid and `1` for rejection, stdout/stderr routing, safe known schema fields and approved ordering wherever compatible with admission and parser checks. Use existing i18n catalogs. Under C5, omit untrusted snippets, values and property names, sensitive paths, and underlying causes; empty YAML is invalid input, not a missing backend. Public diagnostics are not a structured-output contract.
3. S3 — Apply approved C1–C4 unchanged: reject duplicates, aliases, semantic merges and additional documents; preserve the deterministic native scalar policy and exact numeric precision; retain the 1 MiB / depth 64 / 50,000 node parser bounds, 256 decoded numeric bytes / 128 digits / absolute exponent 1,000 conversion bounds, and 16,384 component steps / 1 MiB cumulative bytes per physical resolution. Apply existing 4.0 tag-free and qualified local regular-file rules unchanged; fail closed elsewhere.
4. S4 — Prove public CFG-01 on macOS ARM64/local APFS against the fixed legacy evidence for both readers, covering all currently supported schema keywords, including `anyOf`; do not claim public parity for approved differences or platform admission elsewhere. Pin the prior 21 witness digests (workspace R3-001). Require direct/complete safe diagnostics at the internal file boundary (workspace R3-002 / committed-range R3-001), so joined errors cannot conceal a leak.
5. S5 — Record C1–C5, migration guidance and changelog, and G1 in the owning ODD tasks, compatibility matrix and breaking-change register. Keep the prerequisite graph: V4-007 owns public CFG-01; V4-012 consumes validated config for read-only planning; V4-011 proves preflight rejection; V4-013 owns mandatory public render NEG-01 and V4-018 aggregates it. Public render is not a V4-007 closure prerequisite. Preserve configuration-contract version analysis independently of the toolkit's 4.0 change.
6. S6 — Run applicable non-engine checks, independent verification and native workspace review. Limit infrastructure diagnosis to one attempt of at most five minutes. Preserve D.4.3, V4-008, V4-009 and protected worktrees. No new dependencies, staging, commits, pushes, hosted CI, merge or publication.

## Tasks

- T1 — S1–S4: Public dispatch, localized diagnostics, package-root template check, and focused CLI tests verified. Uncommitted.
- T2 — S4: 42 public differential witnesses and 21 pinned internal input digests verified. Uncommitted.
- T3 — S5: Approvals, dependency boundary, migration and changelog recorded; docs check passed. Uncommitted.
- T4 — S6: Local checks verified; independent and workspace review outcomes are attached to the local evidence bundle, outside the review candidate. Uncommitted.

## Log

- L1 — The closed C1–C5/G1 decision is approved; this slice implements only CFG-01. The 31 legacy/internal witnesses and two legacy render rejections are existing reference evidence, not native public acceptance.
- L2 — Before source edits, confirmed matching review tree, no staged files and only the two argument-adapter files untracked. Native qualification host: macOS 27.2.1, ARM64, internal APFS.
- L3 — Public CLI RED reproduced unavailable dispatch. The final scope passed Go unit/race tests, vet, CLI-01 (75 invocations), LANG-01 subset (124), the CLI checker’s eight unit tests, catalog parity, docs and whitespace checks. All 12 unaffected shared CLI dispatch cases matched the previous Go binary. The full legacy gate was not run because it includes real render engines.
- L4 — [Public acceptance evidence](v4-007-config-differential-acceptance.md#public-go-cfg-01-result) records the qualification and remaining closure requirements. Raw tuples and review evidence are kept in the ignored `build/evidence/v4-007-public.*/` bundle, not in Git.
- L5 — Independent verification reproduced two public diagnostic-precedence failures, a public invalid UTF-8 stylesheet false acceptance and a stale ODD link. Corrected the priority of integer tokens and HTML option type failures without changing the internal validation result, added a streaming regular/readable UTF-8 check for public stylesheets, and restored the link. All four public Go regression/control assertions passed.
