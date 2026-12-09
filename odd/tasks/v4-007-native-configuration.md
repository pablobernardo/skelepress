# V4-007 — Native configuration

Status: Open; see [public CFG-01](v4-007-public-validate-config.md) for the approved cutover slice.

## Objective

Port safe YAML decoding and validation against the existing authoritative JSON Schema. Evaluate YAML/parser and schema-validator library choices, compatibility, license and failure behavior before adoption.

## Scope and dependencies

Depends on V4-002, V4-003, V4-005. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Compare valid and invalid configurations through the slice: required version, unknown properties, scalar types, `anyOf`, and the other currently supported keywords. Preserve independent schema versioning and Python/Ruby parity where the reference supports both; add no defaults layer.
- Exercise unsafe tags, aliases and expansion limits, duplicate-key behavior, malformed YAML, and path diagnostics. Apply the approved [C1–C5 exceptions](../migration/breaking-change-register.md#cfg-01-public-compatibility-decisions) and qualify native file admission separately by platform and filesystem.
- **G1:** V4-007 owns public `validate-config` CFG-01 and does not wait on public `render`. V4-012 consumes validated configuration for read-only planning. V4-011 verifies invalid configuration at preflight; V4-013 must prove public render NEG-01 before external tools or output creation; V4-018 aggregates that proof. The prerequisite graph is unchanged.

## Slice A — bounded YAML syntax

- The parser takes bytes and returns a YAML mapping tree, not Go configuration values. It accepts a single UTF-8 document with an optional BOM and inert anchors. It rejects duplicate or non-string keys, aliases, semantic merge keys, and unsupported tags. Quoted `"<<"` is an ordinary string key. Scalar spelling, tag, and style remain available for later conversion.
- The 1 MiB cap includes any BOM and is checked before invoking YAML. The upstream scanner caps its block-indent stack and flow nesting independently at 64; it does not expose a combined pre-composition counter. The walk caps combined collection depth at 64 (root mapping = 1) and accepts at most 50,000 nodes, including the document wrapper, keys, values and sequence entries. The node ceiling is checked after composition. Alias references are disabled during composition, without external sources.
- Rejections return no tree and include only a stable category and, when available, a one-based position. No parser text, key, value, or wrapped cause is returned. These controls are not filesystem policy, sandboxing, or a complete resource-exhaustion guarantee.
- The [breaking-change register](../migration/breaking-change-register.md#cfg-01-public-compatibility-decisions) records the approved internal policy and the public exposure gate. Schema validation, scalar conversion, defaults, paths and CLI integration are not part of this slice.

### Dependency record

- [go-yaml v4.0.0](https://github.com/yaml/go-yaml/releases/tag/v4.0.0), module `go.yaml.in/yaml/v4`, uses the built-in Go parser and has no module dependencies. The release tag peels to `f2f9563503f11b7a60da0c532175dcc693ce8d5a`; both entries in `go.sum` match the Go checksum database.
- For redistribution, include upstream [Apache-2.0 LICENSE](https://github.com/yaml/go-yaml/blob/v4.0.0/LICENSE), [NOTICE](https://github.com/yaml/go-yaml/blob/v4.0.0/NOTICE), and [MIT terms](https://opensource.org/license/mit) for the NOTICE-listed libyaml-derived files (Copyright 2006–2010 Kirill Simonov). Retain applicable Canonical Ltd and go-yaml contributor attributions and mark any distributed modifications as required. Skelepress remains MIT-licensed. This slice does not link the parser into a public command or redistribute it.

### Local verification

- On Go 1.27.4 / macOS ARM64, the parser tests failed against the non-implementing stub (exit 1) and passed against the implementation (exit 0). The full Go unit suite, race run, vet, formatting/whitespace, docs check, `go mod verify`, and `go mod tidy -diff` passed.
- CGO-disabled `go build -mod=readonly ./...` passed for Linux, macOS, and Windows on AMD64 and ARM64. Only the macOS ARM64 host executed tests; the other targets have compilation evidence only.

## Slice B.1 — nested sequence tag coverage

- Committed-range R3-001 is covered by a nested custom-tagged sequence test: no tree, exactly `unsupported_tag at 2:10`, and no wrapped upstream error. The case passed on its first run against the unchanged parser; the focused parser and Go unit suites passed on Go 1.27.4.
- Workspace R3-001 remains open. In go-yaml v4.0.0, standard `!!str` and verbatim local `!<!!str>` compose to the same shortened tag. No supported provenance-preserving remedy was found in the focused upstream assessment. This does not block independent internal implicit-scalar work, but complete tag-policy enforcement must be verified before public CLI exposure or production configuration consumption.

## Slice B.2 — implicit scalar conversion

- T1: Convert structurally validated, untagged YAML trees into JSON-compatible values. Keep decoded strings and keys, preserve integer versus float tokens, bound exact numeric work, and return no partial result or configuration content on rejection. Defer explicit tags and bare `!` at the conversion boundary.
- T2: Record approved legacy divergences and verification. Keep the candidate internal, uncommitted, and combined with B.1; follow the expanded candidate's review assessment. Workspace R3-001 remains a public and production gate.
- The [compatibility register](../migration/breaking-change-register.md#cfg-01-public-compatibility-decisions) records the approved text interpretations, rejection of unquoted sexagesimal, fractional underscores, and date/timestamp forms recognized by either legacy reader, and backend evidence limits. The five added fractional-underscore rejection cases failed before the change and passed afterward.
- Numeric limits are 256 decoded bytes, 128 canonical integer digits or written mantissa digits, and absolute exponent 1,000. Signs, radix prefixes, separators and exponent syntax count toward bytes; only mantissa digits count toward mantissa length. Integer conversion is bounded and exact; floats preserve a decimal marker without binary floating point or expansion.
- On macOS ARM64 / Go 1.27.4, the focused conversion tests failed against a non-implementing stub (exit 1) and passed with the converter (exit 0). The focused configuration package, uncached unit and race suites, and Go vet passed. CGO-disabled builds passed for Linux, macOS and Windows on AMD64 and ARM64; only the macOS ARM64 host executed tests.

## Slice C.1 — offline JSON Schema validation

- T1: Both B.2 R3-001 sequence cases (`review-899df72e71cb92a0`, `review-39497ff6e1dd74b3`) passed on the first run against the unchanged converter. Both assert a nil root, an exact positioned and redacted diagnostic, and no wrapped error.
- T2: Verified upstream releases and both checksum-database entries per module: `jsonschema/v6 v6.0.3` (`b0fc661f4939578bc429f408c18202573dbafcc4`), `x/text v0.41.0` (`acdba6655fd45cdb5ab73c9d6a8981333bd65a39`), and the approved test-only `regexp2 v1.11.0` (`05e6ac2ab64bbfb3b0ece82156906edbe794b140`). GO-2026-5970 and GO-2026-6629 are fixed by the selected text version. No matching validator or regexp2 advisory was found in the Go database. The production graph includes the YAML pin, the validator, and the text module. `regexp2` contributes only upstream test checksums; x/text tool dependencies do not enter the build or the root module requirements.
- T3: Embed the unchanged authoritative schema in `schemas`, adjacent to the JSON file as required by Go's embed rules. Validate bounded JSON-compatible values using Draft 2020-12 without defaults or floating-point conversion. Registered schema and bundled metaschemas stay in memory; deny every unregistered URL or file. Error categories, allowlisted keywords and redacted structure paths are deterministically selected; keep all object keys, raw URLs, values and wrapped causes private. Draft 2020-12 accepts `1.0` for an `integer` constraint without changing the token; `version`, `pandoc.toc_depth` and `compat.clearpage_between_heading_level` legacy integer-token checks remain for C.2.
- T4: Focused schema tests went RED against the stub (exit 1) and GREEN with the implementation (exit 0). On Go 1.27.4 / macOS ARM64, the config package, uncached unit and race suites, vet, module verification, tidy diff, docs, formatting, and the original isolated schema keyword-policy check passed. Six CGO-disabled Linux/macOS/Windows AMD64/ARM64 builds passed for compilation only. Keep workspace R3-001 as a gate before public CLI exposure or production configuration consumption; no delivery or public integration in C.1.

### C.1 redistribution record

- Retain the validator's [Apache-2.0 LICENSE](https://github.com/santhosh-tekuri/jsonschema/blob/v6.0.3/LICENSE), applicable third-party notices and bundled JSON Schema metaschema attributions, and mark distributed modifications where required. For [x/text](https://github.com/golang/text/tree/v0.41.0), retain its BSD-3-Clause LICENSE, notices and PATENTS terms, and applicable attribution for generated Unicode/CLDR and IANA data. Retain the [regexp2 MIT notice](https://github.com/dlclark/regexp2/blob/v1.11.0/LICENSE) only where distributing artifacts or sources containing it. These records are not a future binary-distribution compliance check.

## Slice C.2 — legacy integer-token compatibility (internal only)

- T1: Add independent standard-schema characterization for `1`, `1.0`, and fractional `1.00000000000000000001`, asserting the exact redacted `type` failure (`review-2ed8f99c0132962d`, R3-001). Add simultaneous failures at distinct redacted paths with the later-sorting keyword at the earlier path and a nonzero index; preserve the existing identical-path tie-break (`review-46acdff2b150af38`, R3-001; `review-2ed8f99c0132962d`, R3-002). Both additions must be GREEN against the unchanged validator; stop if they expose a defect.
- T2: Add tests then an internal compatibility boundary for `version`, `pandoc.toc_depth`, and optional `compat.clearpage_between_heading_level`. The fixed legacy validator excludes floating-point values from the integer type. Keep Draft 2020-12 validation first and unchanged; for schema-valid values, reject `json.Number` tokens with decimal or exponent markers without converting or mutating them. Return `legacy_integer_token`, `type`, and a structural redacted path; evaluate version, TOC depth, then heading level for simultaneous token failures. This is not the legacy CLI's full diagnostic order. Do not insert defaults or add required fields.
- Test-first evidence: Both T1 characterizations and the prior identical-path tie-break passed before the compatibility code was added. For T2, the schema-only shim failed ten intended cases (exit 1); the implementation passed the focused token and precedence matrix (exit 0).
- T3: Focused, uncached unit and race tests, vet, module verification/clean tidy diff, docs, schema keyword governance, formatting, and whitespace passed on Go 1.27.4 / macOS ARM64. Six CGO-disabled Linux/macOS/Windows AMD64/ARM64 builds passed for compilation only. No `make gate`, hosted CI, or new legacy runtime probes.
- T4: Review the exact unstaged internal candidate. No dependency, parser, converter, schema, public CLI, or production wiring changes. Original workspace tag-provenance R3-001 remains a public and production gate. No delivery in this slice.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.

## Slice B.3 — tag-free YAML configuration (internal only)

### Specs

- S1: Reject every explicitly tagged node, including bare `!`, at the structural boundary. Use `node.Style&yaml.TaggedStyle != 0 || node.Tag == "!"` before tag-dependent root and key handling, with no second traversal. Return only `explicit_tag_not_allowed` and a source position, with no tree or wrapped cause. Preserve `malformed_yaml`, literal exclamation marks, unused `%TAG` directives, and every existing guard.
- S2: Record the approved 4.0 incompatibility and migration in the [breaking-change register](../migration/breaking-change-register.md#tag-free-yaml-configuration). Keep the YAML pin, loader options, converter, schema, and legacy compatibility behavior unchanged. Do not recover tag identity or change the legacy CLI.
- S3: Preserve C.2 validation input using an independent, type-preserving deep snapshot and the live post-validation root. Prove that equivalent `int` and `float64` substitutions for `json.Number` are detected. This is coverage only; stop on any production defect.
- S4: Verify the internal unstaged workspace and obtain mandatory review without automatic correction or delivery. Preserve the A workspace receipt `review-9ad76a8f4557e9f7` / R3-001. Public and production use remains gated on explicit acceptance and later differential verification; V4-036 still gates tagging and publication.

### Tasks

- B3-T1 — S1–S2: Inline parser RED/GREEN and compatibility record; no commit authorized.
- B3-T2 — S3: Inline test-only C.2 coverage for `review-880ac5871df6e13a` / R3-001; no commit authorized.
- B3-T3 — S4: Local checks, independent verification, and workspace review; no commit authorized.

### Log

- Fixed baseline: `4.x-dev` at `c580f44aceb1bf017c43caf5de9a055d5a9682df`, tree `159b8bacca0b82c3b8cbd07984914284c8afe771`. Product scope: a tag-free configuration subset replaces explicit-tag admission and conversion for 4.0; implementation is internal only.
- The original composer collision remains historical evidence: `!!str` and `!<!!str>` normalize to the same tagged node; `!` and `!<!>` both remain `Tag == "!"`. The new policy rejects both sides of each collision rather than distinguishing them.
- B3-T1: All 27 tag cases failed against the previous admission behavior (exit 1) and passed with the new gate (exit 0). Malformed, literal-text, structural and limit cases passed. Defensive converter tests still reject tagged syntax delivered directly to that boundary.
- B3-T2: `TestConfigValidationPreservesTypes` passed on its first run against the unchanged validators. It compares the live root with an independent typed snapshot, and detects replacement of a nested map's `json.Number` with either an `int` or a `float64` despite identical JSON encoding.
- B3-T3 local evidence: Focused config, uncached unit and race, vet, module verification/clean tidy diff, docs, plan, keyword governance, formatting and whitespace passed on Go 1.27.4 / macOS ARM64. Six CGO-disabled Linux/macOS/Windows AMD64/ARM64 builds passed for compilation only. No `make gate`, hosted CI, staging, or delivery.

## Slice D.1 — pure configuration semantics (internal only)

### Specs

- D1-S1: After schema and legacy integer-token validation, reject `project.base_dir` that is blank under legacy Python string stripping. Reject a non-default HTML theme or nonempty custom CSS when `output.html.reader` is explicitly false. Recognize exactly `default`, `technical-compact`, `reading-comfortable`, and `field-guide`, including when HTML is not selected. Missing settings remain absent; validation does not insert defaults, trim stored text, or inspect CSS files.
- D1-S2: Return a single redacted diagnostic in fixed order: blank base, reader/theme dependency, reader/CSS dependency, theme membership. Preserve prior schema and integer-token failures, exact numbers and the entire input on success or rejection. Do not change the schema, YAML admission, converter, dependencies or consumer wiring.
- D1-S3: Cover `review-25a83ef1a3c23de8` R3-001 with a schema-valid decimal token in a legacy integer field, exact `legacy_integer_token` / `type` / `/*/*` rejection, and comparison of the live root and exact token against an independent typed snapshot. First run against the unchanged validator; stop if it exposes a production defect.
- D1-S4: Verify and review the exact unstaged internal candidate; no automatic correction or delivery. Leave discovery, path resolution, consumer defaults, planning and adapter checks out of this slice.

### Tasks

- D1-T1 — D1-S3: Inline regression against unchanged legacy validation; no commit authorized.
- D1-T2 — D1-S1–S2: Inline RED/GREEN for pure semantic validation; no commit authorized.
- D1-T3 — D1-S4: Local checks and mandatory workspace review; no commit authorized.

### Log

- Clean live baseline: `4.x-dev` at `ca7820dd1350975ec666ccd2b8a6a543cd7fa29d`, tree `993452e73efe7e7caa75b6a19d3205eab7c327aa`, Go 1.27.4. B.3 is integrated; the original tag-provenance gate is resolved under the tag-free contract. Public and production use remain out of scope.
- Fixed legacy `8e391a106e10cc1d1bb5c94b27fef57f7f960129`: `validate-config.py` enforces base blankness and HTML setting dependencies/theme membership after shape checks. It separately resolves paths and inspects CSS; `render-native.py` owns chapter selection, metadata precedence and render arguments; `preflight.py` owns tool and engine readiness. This is source-derived characterization, not new legacy runtime evidence or a full parity claim.
- D1-T1: `TestLegacyConfigRejectionPreservesTypes` passed on its first run against unchanged production code. Standard validation accepts `json.Number("2.00")` at `pandoc.toc_depth`; legacy validation rejects it without changing its type, spelling or any value in the live root.
- D1-T2: Nine rejection cases returned nil against the schema/token-only pass-through (exit 1). The seven acceptance cases and schema/token precedence controls passed there. All 16 cases and both precedence checks passed with the implementation (exit 0). The new boundary returns only an error; no configuration is produced and no field is assigned or normalized.
- D1-T3 local evidence: Focused config tests, uncached unit and race suites, vet, module verification/empty tidy diff, docs, plans, i18n, Go and legacy schema-keyword governance, formatting and whitespace passed on Go 1.27.4 / macOS ARM64. Six CGO-disabled Linux/macOS/Windows AMD64/ARM64 builds are compilation evidence only. No `make gate`, hosted CI, staging or delivery.

## Slice D.3 — explicit configuration selection (internal only)

### Specs

- D3-S1: Accept the explicit path selected by the caller's argument parser. If it is empty, return no selection for optional callers or redacted `config_path_required` for required callers. Every nonempty string passes through unchanged. Do not search for `skelepress.config.yaml`, consult a process working directory, normalize a path, check its type/existence, or open it. Do not change the public CLI or add a path-resolution helper without a consumer.
- D3-S2: Cover the combined blank-base and reader-off/preset failure from workspace `review-d8c8a9598e2995b5` R3-001 and committed `review-a0b79a3d62b662ba` R3-001. Assert exactly `blank_project_base`, empty keyword, and `/*/*`; the same HTML settings with a nonblank base must report `html_reader_required`. Cover explicit reader-on with nonempty custom CSS (`review-d8c8a9598e2995b5` R3-002), preserving the live typed configuration, absent settings and exact values. Both changes are first-run GREEN coverage against the unchanged validator; stop if they expose a defect.
- D3-S3: Verify the exact unstaged internal candidate and obtain mandatory workspace review. No automatic correction, dependency change, delivery, public integration, file reading, consumer defaults or project confinement.

### Tasks

- D3-T1 — D3-S2: Inline semantic coverage; no commit authorized.
- D3-T2 — D3-S1: Inline RED/GREEN explicit selection; no commit authorized.
- D3-T3 — D3-S3: Local checks and mandatory workspace review; no commit authorized.

### Log

- Synchronized baseline: `4.x-dev` `eb544f65d62c861e6b5f709d247345ec40c22b76`, tree `2b9a4144c3eed7ce84f65ca3de40cfa8d495abcd`, Go 1.27.4. Fixed legacy `8e391a106e10cc1d1bb5c94b27fef57f7f960129`: `bin/skelepress:1198–1308` and `tests/l1/rename.sh:59–81` show no automatic discovery. Render/validate require a nonempty explicit value; doctor can run without one. Last option wins; a missing operand fails in the argument parser. Preserve supplied bytes before any consumer-specific path processing.
- Isolated fixed-CLI probes on macOS ARM64 confirmed no conventional-name fallback in CWD or ancestors, required empty value, missing operand versus missing target, last-option precedence, relative and absolute values, literal whitespace, a followed file symlink, dangling target, and `dir-link/../through.yaml` traversed with symlink semantics. Two additional probes confirmed existing directory failure during reading and legacy downstream handling of a trailing slash. Doctor and path-origin details are source-derived; no new PyYAML runtime evidence or native Windows path claims.
- Path ownership: invocation directory anchors relative config selection; the effective config parent anchors relative `project.base_dir`; project base anchors chapters, explicit files, metadata, extra filters/styles/resources and output paths; toolkit root anchors shipped schema/templates/styles/filters; stylesheet-relative assets use the stylesheet's directory. Keep render planning and consumer defaults separate. Validator trims the base and several path values for general path checks; renderer uses untrimmed base and several raw values, but trims template selection. Reader CSS uses untrimmed base and CSS arguments. Preserve these differences for later field-by-field work.
- A returned path is only a selection, not a file or access guarantee. File reading needs separately approved handling of relative/absolute origins and permissions, same-open-object checks, bounded bytes, nonblocking special-file handling, symlinks/reparse points, and native platform evidence. A pre-open `Stat`, lexical cleaning or `EvalSymlinks` cannot establish those guarantees. Do not reuse the blocked V4-008 reader.
- D3-T1: Both deferred tests passed on their first run against unchanged production. The reader-off control with a nonblank base also returned exactly `html_reader_required`. The typed snapshot covers omitted theme, CSS with literal surrounding spaces, and the unchanged exact number.
- D3-T2: Ten cases failed against the empty-result stub (exit 1). The optional-empty case already passed. All 11 passed with the selector (exit 0), including unchanged fixture entries and content. Drive-relative and UNC coverage is spelling preservation, not filesystem behavior.
- D3-T3 local evidence: Focused config, uncached unit/race, vet, module verification/empty tidy diff, docs, plans, i18n, Go and legacy schema-keyword governance, formatting and whitespace passed on Go 1.27.4 / macOS ARM64. Six CGO-disabled Linux/macOS/Windows AMD64/ARM64 builds are compilation only. No `make gate`, hosted CI, staging or delivery.

## Slice D.4.1–D.4.2 — bounded local configuration loading (internal only)

### Specs

- D4-S1: An owned admitted handle is closed on every return. Limit input to `maxYAMLBytes` including BOM, with one lookahead byte; reject oversized content independently of reported size. Return only redacted diagnostics and no partial bytes on failure.
- D4-S2: On macOS, admit only local APFS regular files. Preflight filesystem and type, open existing read-only with `O_NONBLOCK` and `O_NOCTTY`, then verify type, identity and filesystem before reading. Preserve native paths and linking; fail closed elsewhere. No privilege, race-free, snapshot or deadline guarantee.
- D4-S3: Exercise explicit selection → read → parse → exact conversion → schema, integer-token and semantic validation. Resolve D.3 R3-001 (fixture CWD and child without a global CWD race) and R3-002 (blank base versus unknown theme plus the reader-off conflict).
- D4-S4: Record internal compatibility restrictions and native evidence. No new dependencies, CLI wiring, real device opens, Linux or Windows opener, `make gate`, staging or delivery. Run local suites, six cross-builds, independent verification and workspace review; no automatic correction.

### Tasks

- D4-T1 — D4-S1: Inline RED/GREEN bounded reading; no commit authorized.
- D4-T2 — D4-S2/S3: Inline RED/GREEN opening and direct internal loading tests; no commit authorized.
- D4-T3 — D4-S3/S4: Inline deferred regressions and authoritative compatibility record; no commit authorized.
- D4-T4 — D4-S4: Local verification, independent verification (risk item 2), and workspace review; no commit authorized.

### Log

- Clean synchronized `4.x-dev` `15ed97c4d997bb53ce7bea804ec18659abb58b50`, tree `841fe42bd56036de3e163d9aca7d8473d04f4027`; Go 1.27.4 on macOS 27.2 (26B123) ARM64. Reuse fixed legacy `8e391a106e10cc1d1bb5c94b27fef57f7f960129` and D.3 evidence. Qualified initial scope is local APFS only; no external-consumer evidence.
- D4-T1: All ten bounded-reader cases failed behaviorally against the empty stub (exit 1) and passed with the owned handle reader (exit 0).
- D4-T2: Four targeted macOS opener, admission, classification and validation tests failed against stubs (exit 1), then passed on local APFS (exit 0). Tested ordinary-file permissions natively and FIFO rejection with an opener that never opens the FIFO. Other filesystem types and denied classification were simulated. Observed native symlink-parent traversal and rejection of a file with a trailing separator; other architectures are not qualified by this run.
- D4-T3: Both advisory tests passed on their first run (exit 0) against unchanged selection and validation. Subprocesses use the fixture directory and its child. The breaking-change register records the limited local scope and Windows exclusions; no adoption or parity claim.
- D4-T4: Native APFS config, uncached unit/race, vet, LSP, docs, plans, i18n, formatting and whitespace checks passed. Module verification passed and tidy diff was empty. Six CGO-disabled Linux/macOS/Windows AMD64/ARM64 builds and config test compiles passed; no cross execution. Independent D4-S1–S4 verification passed, including a replaced descriptor closed without reading and seven additional synthetic pipeline cases. No implementation gate run or delivery.

## Slice D.5 — POSIX configuration and project path origins (internal only)

### Specs

- D5-S1: Reuse explicit selection and semantic validation before producing path expressions. Anchor relative configuration names to the caller's invocation directory, relative `project.base_dir` to the effective configuration parent, and relative project paths to the applicable project base. A physical configuration target must not change the effective parent. Preserve absolute paths and symlink-sensitive `..` operands.
- D5-S2: Use Python-compatible stripping for general validator path checks and keep literal base and path values for raw consumers such as reader CSS. Do not mutate the validated configuration or infer defaults. Template classification, toolkit and stylesheet asset origins, physical resolution, resource checks, and render planning remain with their consumers.
- D5-S3: Verify the exact unstaged internal candidate locally and through workspace review. No new dependency, schema, public CLI, opener, or filesystem security claim. No Windows path qualification, staging, commits, or delivery.

### Tasks

- D5-T1 — D5-S1/S2: Inline RED/GREEN path-origin composition.
- D5-T2 — D5-S3: Local checks, independent verification, and workspace review; no commit authorized.

### Log

- Baseline: `4.x-dev` `16968178c2878259b7413da0642704cbb8b11cd1`, tree `518bc726cd4091d1b33cce618352e037b205e18e`. Reuse D.3 observations and the legacy validator and renderer call sites. No dependence on D.4.3 or any suspended candidate. Configuration schema and public behavior are unchanged.
- D5-T1: Seven origin cases failed against the selection-and-validation-only stub (exit 1). The independent verifier found an effective-parent mismatch for a terminal `.`. The additional test failed (exit 1), then passed after skipping terminal dots only in effective-parent derivation, without changing file admission or collapsing `..`. Independent readback confirmed D5-S1/S2. Tests assert checked and declared bases and paths, rejection without origins, and an unchanged typed configuration.
- D5-T2 local evidence: Focused and uncached Go unit suites, race, vet, module verification/empty tidy diff, formatting, whitespace, docs, plans, i18n, and schema-keyword governance passed on Go 1.27.4 / macOS ARM64. Linux/macOS/Windows AMD64/ARM64 CLI builds and config-test compiles passed; no cross execution, legacy render gate, or hosted CI. Native workspace review remains an acceptance condition.

## Slice D.6 — native configuration resource checks (internal only)

### Specs

- D6-S1: Compose explicit selection, D.4 bounded admission, YAML parsing and conversion, schema/integer/semantic checks, D.5 path origins, and field-specific resource checks. Return typed configuration only on success. Use the existing qualified macOS loader; no change to file admission, public CLI, or Windows/Linux support.
- D6-S2: Resolve the checked base, then report the first failing resource in this order: reader stylesheet file type (literal CSS entries and declared base), chapter directory, Pandoc template, metadata file, extra Lua filters in list order. General validator paths strip Python-compatible whitespace and skip blanks. Bare template names select only the shipped catalog under the caller's toolkit root; unknown names are distinct from an absent or wrong-type shipped file. Use redacted internal categories and structural instance paths with list indexes; do not include path values or OS errors.
- D6-S3: Preserve the effective configuration parent. Resolve legacy relative resource paths through links and `..`, including missing tails that later `..` operands remove; absolute resource operands remain absolute and keep `..` for native traversal. Follow ordinary links for stat checks. Do not equate stat with readability, safe open, or confinement. CSS contents, CSS asset policy, other render-only resource paths, and public diagnostic-text parity remain outside this slice. Top-level division is already constrained by the schema.
- D6-S4: Cover D.5 advisory R3-001: a schema-valid decimal token in a legacy integer field produces the exact `legacy_integer_token` / `type` / `/*/*` diagnostic, zero origins, and unchanged typed input. Preserve the existing schema, dependencies, and fixtures. Verify the exact unstaged candidate locally, independently, and through native workspace review. No staging, commits, pushes, hosted CI, or publication.
- D6-S5: Approved committed-review correction for R1-001: each physical resolution may use at most 16,384 component steps and 1 MiB of cumulative input, probe spellings, and link-target bytes. Exceeding either budget returns the existing redacted field diagnostic. This internal restriction can reject very large traversals previously accepted; native path semantics within the budget and direct absolute resource checks are unchanged.

### Tasks

- D6-T1 — D6-S1–S4: Inline RED/GREEN qualified loading, resource checks, and advisory regression.
- D6-T2 — D6-S4: Local suites and compile-only matrix, independent verification, and workspace review.

### Log

- Integrated baseline: PR #299 squash `4cc88dab1905804de311540240eae7a27294b5fd`, tree `8d0891f9dad8e3101e7fb0b8b0aba5463f2520c7`. The D.5 workspace and committed approvals were acknowledged; no suspended candidate is a dependency. Compatibility source: legacy `validate-config.py`, `schema_runtime.py`, `template_runtime.py`, `reader_css_runtime.py`, and existing D.3 path observations.
- D6-T1: R3-001 passed first against unchanged D.5. Nine resource rejections failed against the load-only pipeline (exit 1) and passed with the field checks. A bounded Python 3.15.2 probe confirmed canceled relative cycles versus terminal and absolute failures. The verifier's relative-cycle regressions failed (exit 1); a repeated-link regression hit its four-second Go test timeout during expansion (exit 1). The corrected resolver retains unresolved cycles for later parent traversal and reuses completed link expansions only within one resolution. The bounded focused run and full Go suite then passed.
- D6-T2 local evidence: Independent verification confirmed D6-S1–S4 within its scope after the resolver correction. On Go 1.27.4 / macOS ARM64, focused/full unit and race, vet, module verification/empty tidy diff, docs, plans, i18n, schema-keyword governance, formatting, and whitespace passed. Six Linux/macOS/Windows AMD64/ARM64 CLI builds and config-test compiles passed; nothing was executed cross-platform. No legacy render gate or hosted CI.
