# V4-007 — macOS configuration acceptance evidence

Status: Extended local differential verification; full V4-007 acceptance remains open. Test/evidence only; no public Go entry point or production behavior changes. Extended slice base: `8f1191e99e5739b4ed4d2910dda6d93da475bba1` (PR #301). Original Ruby/Go slice base: `ef4846a54ec415bfbc8203814eb56458c9fd8305`, tree `ff3693d94c5f76954a386c36aac396c97bc255e6`.

## Specs

1. S1 — Characterize the public legacy `validate-config` boundary against the fixed source oracle using existing valid and invalid `CFG-01` fixtures. Record status, exact streams, field/order, and backend evidence separately for PyYAML and Ruby. Record an unavailable backend as unverified, without installing anything.
2. S2 — Exercise the same cases through the existing internal Go file-loading boundary on qualified macOS. Assert typed success or nil configuration, redacted diagnostic fields and precedence, and unchanged project state. Carry forward R3-002's exact base, CSS entry and chapter path assertions. No native CLI parity claim.
3. S3 — Exercise legacy `NEG-01` rejected render before engine action and output production, and record the boundary's precise limits. Record approved differences and remaining platform, backend and public-interface gaps. Run applicable focused/full checks and required workspace review. No staging, commits, pushes, hosted CI, merge or publication; preserve protected worktrees.

4. S4 — Retain and verify the ten original PyYAML captures without rerunning the cases.
5. S5 — Compare missing YAML witnesses through both legacy readers and reuse native regressions. Distinguish matches, approved differences, backend-specific differences and unexpected regressions. Do not change production behavior.
6. S6 — Record local checks, review and remaining closure requirements. Limit infrastructure diagnosis to one attempt of at most five minutes. Leave D.4.3, V4-008 and V4-009 untouched; no staging, commit or delivery.

## Tasks

- T1 — S1/S3: Fixed legacy evidence captured; exact tuples, Ruby backend and side effects verified. Inline; uncommitted.
- T2 — S2: Internal fixture assertions and R3-002 passed in the focused native run. Inline; uncommitted.
- T3 — S1–S3: Outcomes recorded and local checks passed. Inline; uncommitted.
- T4 — S3: Original workspace review applicability blocked at assessment of intended untracked files. No review started.
- T5 — S4: Original PyYAML captures retained and checked byte for byte. Inline; uncommitted.
- T6 — S5: 21 paired legacy witnesses and same-input Go file-boundary checks verified. Inline; uncommitted.
- T7 — S6: Run local gates and review this exact unstaged candidate; record review status separately.

## Log

- L1 — Scope: bounded differential acceptance on integrated `4.x-dev`, with no delivery and no investigation of the suspended Linux candidate.
- L2 — Fixed source oracle commit `8e391a106e10cc1d1bb5c94b27fef57f7f960129`, tree `882264ef68d1437ced1f40862aa9f92b5dfb67fb`. One local interpreter inventory found no PyYAML on the available PATH interpreters; system Ruby 2.6.10 and Psych 3.1.0 are available. No further infrastructure diagnosis or dependency installation.
- L3 — Fixed legacy public command evidence: 10 validation cases and two rejected render cases passed exact status/stdout/stderr, isolated file inventories and a Pandoc invocation sentinel. `info --json` confirmed `yaml_parser: ruby`. Go fixture byte parity against the oracle was checked before execution.
- L4 — Native focused run: `GOTOOLCHAIN=local CGO_ENABLED=0 go test -count=1 -v -run '^TestValidateConfigFile(LegacyFixtures|Resources)Darwin$' ./internal/config` passed on the first attempt. All ten paired fixtures and the existing 21 resource cases (including R3-002) ran on macOS 27.2 ARM64/local APFS with Go 1.27.4. No production fix was needed, so there was no meaningful implementation RED/GREEN.

- L5 — Full uncached Go suite, race, vet, and formatting passed. `make gate` passed 1,199 assertions with zero failures, 14 locale catalogs (230 keys), documentation reference validation, and five plan cases.
- L6 — The original native review runner returned `assessment-unavailable`: `untracked files require an explicit declaration`, even though the runner was given both intended untracked paths. Inspection could select both paths, but review applicability was not established. No review lineage, reviewer runs, staging, or retries.
- L7 — Verified the clean extended slice base and retained the ten original PyYAML captures outside Git, including raw streams, normalized comparison copies, execution traces and checksums. No baseline case was rerun for retention.
- L8 — On macOS 27.2 ARM64 with local APFS and Go 1.27.4, `GOTOOLCHAIN=local CGO_ENABLED=0 go test -count=1 -v -run '^Test(ValidateConfigFileYAMLAcceptanceDarwin|YAML|ConvertYAML)' ./internal/config` passed the 21 same-input subtests and the existing parser/conversion checks. The uncached Go suite, race suite, vet, formatting and whitespace checks passed. There was no implementation RED: the new tests verified unchanged production behavior.

### Backend evidence

| Backend | Observation |
| --- | --- |
| Ruby stdlib | **Observed.** `info --json` returned `yaml_parser: ruby` with Python 3.15.2 lacking PyYAML and system Ruby 2.6.10/Psych 3.1.0 available. The fixed source uses `YAML.safe_load` with `permitted_classes: []` and `aliases: false`, then transfers JSON back to Python. |
| Python/PyYAML | **Observed.** Python 3.15.2 and PyYAML 6.0.3. `info --json` returned `yaml_parser: python` with exit 0 and no stderr. Each of the original ten cases called the installed PyYAML `safe_load` once, returned a mapping from the Python loader, and made no Ruby fallback call. All ten status/stdout/stderr tuples matched the earlier Psych measurements exactly after scratch-prefix substitution. |

### Paired results

For the fixed legacy executable, use `bin/skelepress validate-config -c fixture.yaml` with each YAML copied unchanged from `tests/fixtures/` into a separate project root with the fixture `chapters/`, `templates/`, and `metadata.yaml`. The dual failure uses the missing-template fixture with only `chapters_dir: "chapters"` replaced by `chapters_dir: "missing-chapters"`. Use isolated `HOME`, `XDG_CONFIG_HOME`, `XDG_CACHE_HOME` and `TMPDIR`, `LANG=en_US.UTF-8`, `SKELEPRESS_LANG=en`, and a `pandoc` sentinel first on `PATH`. Use a separate copied project for the Go test. The tests do not require a Git checkout or external interpreters at runtime.

Every legacy row below has empty stderr and exactly one trailing LF on stdout. `<project>` substitutes only the resolved scratch project prefix. The native column is either a typed map or `(category, keyword, structural instance path)`, not CLI text; `—` means empty.

| Fixture | Legacy status and stdout | Native return |
| --- | --- | --- |
| `valid.config.yaml` | `0` — `✅ Config valid` | Typed configuration |
| `valid-missing-template.config.yaml` | `0` — `✅ Config valid` | Typed configuration |
| `invalid-missing-version.yaml` | `1` — `❌ In 'root' required fields are missing: version` | `schema_validation`, `required`, — |
| `invalid-type-runtime-strict.yaml` | `1` — `❌ 'runtime.strict' must be of type boolean` | `schema_validation`, `type`, `/*/*` |
| `invalid-extra-root-field.yaml` | `1` — `❌ In 'root' there are disallowed fields: debug` | `schema_validation`, `additionalProperties`, — |
| `invalid-missing-chapters-dir.yaml` | `1` — `❌ Invalid path in 'input.chapters_dir': directory does not exist (<project>/chapters-no-existe)` | `invalid_chapters_dir`, —, `/*/*` |
| `invalid-missing-template-path.yaml` | `1` — `❌ Invalid path in 'pandoc.template': file does not exist (<project>/templates/no-existe.tex)` | `invalid_template`, —, `/*/*` |
| `invalid-missing-metadata-file.yaml` | `1` — `❌ Invalid path in 'pandoc.metadata_file': file does not exist (<project>/nope-missing.yaml)` | `invalid_metadata_file`, —, `/*/*` |
| `invalid-missing-extra-filter-path.yaml` | `1` — `❌ Invalid path in 'filters.extra_lua_filters[0]': file does not exist (<project>/filters/no-existe.lua)` | `invalid_extra_filter`, —, `/*/*/0` |
| Missing chapters and template | `1` — `❌ Invalid path in 'input.chapters_dir': directory does not exist (<project>/missing-chapters)` | `invalid_chapters_dir`, —, `/*/*` |

**Matched:** both legacy backends and the internal Go boundary accepted the two valid fixtures and rejected the same eight invalid cases. Both legacy backends reported `input.chapters_dir` before `pandoc.template`; Go returned `invalid_chapters_dir`. Each native rejection returned nil configuration, and the typed successes retained a numeric version and boolean strictness. Native before/after project inventories matched. R3-002 checks the untrimmed base, single CSS entry, and chapter path in the returned map.

**Rejection effects:** ordinary legacy `bin/skelepress render -c fixture.yaml`, with missing version and missing chapters in separate roots, returned the same status, stdout and stderr as the corresponding validation rows. Neither command created lasting output or invoked the Pandoc sentinel. The snapshots compare paths and file content before and after; they do not prove absence of all transient writes. Legacy validation itself invokes Python/Ruby; the sentinel measures Pandoc only. The Go boundary validates in-process and has no renderer entry point, so these checks do not qualify native render rejection or its exit status and streams.

### Extended YAML matrix

The new witnesses use the same fixed legacy source and `validate-config -c fixture.yaml`. Both runs used Python 3.15.2, with PyYAML 6.0.3 in one environment and no PyYAML plus Ruby 2.6.10/Psych 3.1.0 in the other. Each received the same bytes in independent projects and isolated HOME, XDG and temp roots, in English. The trace records Python decoding, PyYAML calls and native Ruby subprocesses per case. The PyYAML path rejected invalid encodings during UTF-8 decoding before `safe_load` and did not invoke Ruby. The empty document reached `safe_load`, returned `None`, and then invoked Ruby; it is not a PyYAML-only result.

The two legacy columns give exit status and the decisive result. All 42 runs had empty stderr, no Pandoc invocation and unchanged project inventories. Exact legacy tuples matched for **11 of 21** witnesses after path-only normalization; 10 differed. The Go column reports its **internal** file-boundary result, not a public exit code or stream. All 21 Go fixtures matched both legacy copies by SHA-256. Existing parser and scalar tests still pin the exact categories, positions, types, and at/over-limit behavior.

| Witness | Legacy PyYAML | Legacy Psych | Internal Go | Classification |
| --- | --- | --- | --- | --- |
| Malformed flow sequence | 1, YAML syntax | 1, YAML syntax | `malformed_yaml` | Matching rejection; backend-specific text |
| Duplicate `version` (`0`, then `1`) | 0, last wins | 0, last wins | `duplicate_key` | Approved public C1 difference |
| Two documents | 1, single document required | 0, first document | `additional_document` | Approved public C1 difference; legacy split |
| Alias to a boolean anchor | 0 | 1, unknown alias | `alias_reference` | Approved public C1 difference; legacy split |
| Inline merge with `strict: true` | 0 | 0 | `merge_key` | Approved public C1 difference |
| `version: !!int "01"` | 0, integer `1` | 0, integer `1` | `explicit_tag_not_allowed` | Approved 4.0 difference |
| `project.name: YeS` | 0, string | 1, bool `true` | String `YeS` | Legacy split; approved public C2 policy |
| `project.name: nUlL` | 0, string | 1, null | String `nUlL` | Legacy split; approved public C2 policy |
| `project.name: -.5` | 0, string | 1, float `-0.5` | String `-.5` | Legacy split; approved public C2 policy |
| `project.name: 1:30` | 1, integer `90` | 1, integer `5400` | `unsupported_sexagesimal` | Same CLI tuple masks a legacy value split; approved public C2 difference |
| `project.name: 2026-3-1` | 0, string | 1, disallowed `Date` | `unsupported_timestamp` | Legacy split; approved public C2 difference |
| `project.name: 1.2_3` | 1, float `1.23` | 0, string | `ambiguous_number` | Legacy split; approved public C2 difference |
| `version: 01` | 0, integer `1` | 0, integer `1` | `json.Number("1")` | Matching integer semantics |
| `version: 1.0` | 1, not an integer | 1, not an integer | `legacy_integer_token`, `type`, `/*` | Matching rejection |
| Integer with 129 digits | 0 | 0 | `numeric_limit` | Approved public C3 bound |
| File of 1 MiB + 1 byte | 0 | 0 | `config_file_too_large` | Approved file-admission bound |
| 64 nested sequences in a command item | 1, item not a string | 1, item not a string | `nesting_depth` | Matching rejection; approved public C3 earlier bound |
| 50,000 command items, plus the rest of the mapping | 0 | 0 | `node_count` | Approved public C3 bound |
| Invalid UTF-8 byte in `project.name` | 1, invalid UTF-8 | 1, invalid UTF-8 | `invalid_utf8` | Matching rejection; backend-specific text |
| UTF-16LE with BOM | 1, invalid UTF-8 | 1, invalid UTF-8 | `invalid_utf8` | Matching rejection; backend-specific text |
| Empty explicit document (`---`) | 1, no parser available after Ruby fallback | 1, no parser available | `empty_document` | Matching rejection; misleading legacy diagnostic |

**Unexpected observations:** no unexpected native regression was observed. Both legacy modes report `❌ No YAML parser available (install PyYAML or Ruby)` for the empty document even though both were configured and the traces show the actual loader attempts. This is a fixed-oracle diagnostic quirk, not a missing dependency or a requirement to reproduce it. The numeric value disagreement on `1:30` is observable in the loader trace despite equal CLI tuples. The measurements were not rebaselined. The maintainer later approved the bounded public C1–C5 exceptions in the register.

**Evidence:** The [testing strategy](../migration/testing-strategy.md) keeps raw artifacts outside Git. The local ignored `build/evidence/v4-007-baseline.*/` and `build/evidence/v4-007-extended.*/` bundles retain separate raw and normalized streams, status files, versions, per-case backend traces, and `SHA256SUMS`. The baseline bundle copies the original files without re-executing the ten cases. The extended bundle also includes the isolated probe, per-case invocation and project inventories, and `fixture-parity.txt` matching the [Go regression](../../internal/config/validate_file_legacy_fixtures_darwin_test.go) to both legacy inputs. Neither bundle is a release artifact.

### Compatibility and remaining closure requirements

- **Approved exceptions:** C1–C5 and the earlier A1 tag-free and A2 qualified local-file admission decisions are recorded in the [breaking-change register](../migration/breaking-change-register.md). C4 and A2 do not have paired legacy threshold/platform results. Toolkit 4.0 is a separate version decision from the unchanged schema `version: 1`.
- **Public CFG-01 (V4-007):** The separate public Go result below covers the qualified host, not other platforms. Complete workspace verification/review, then deliver this evidence and the approved 4.0 migration for the final candidate under separate authorization.
- **G1 / mandatory NEG-01:** V4-012 consumes V4-007 validated configuration for read-only planning. V4-011 proves invalid-config preflight rejection; V4-013 separately must prove public Go `render` rejects invalid config before tool execution or output creation; V4-018 aggregates that proof. V4-007 does not wait on V4-013. The graph is unchanged; the two legacy render cases are reference only.
- **Platform admission:** macOS ARM64/local APFS qualification does not qualify Linux D.4.3, Windows or other filesystems/architectures. Native admission/rejection evidence is still required beyond the qualified host; unsupported platforms fail closed. Cross-builds and foundation smoke do not qualify. D.4.3, V4-008 and V4-009 remain out of scope.

### Public Go CFG-01 result

Go 1.27.4 on macOS 27.2.1 ARM64 with local APFS. The actual `cmd/skelepress` executable was built without CGo and called as `validate-config -c fixture.yaml` on isolated copies, with the original 31 input byte sequences and 11 supplemental keyword and ordering witnesses. The two fixed legacy readers were re-executed only for the supplemental witnesses; they agreed on all 11. The native CLI matched the expected tuple in **42 of 42** cases: **13 exact matches against both readers** and **29 cases with a named approved exception**. All 42 had empty stderr, no sentinel invocation and unchanged fixture, home, cache and temp inventories. This does not claim an audit of every possible transient write.

| Coverage | Public observation |
| --- | --- |
| `properties`, `required`, `type`, `additionalProperties` | Known field and ordered required names are retained; disallowed or arbitrary metadata keys are omitted. |
| `items`, `minItems`, `minLength`, `minimum`, `enum` | Retain array indices, minimums and allowed enum choices (string and integer); omit rejected values. |
| `anyOf` | Both string and object alternatives pass. A boolean item rejects at `input.explicit_files.[0]` without exposing branch internals. Tested English and Spanish on the public command. |
| Error order | Required fields before unknown keys on the same object; sibling errors follow schema declaration order (`project.name` before `document.title`); missing chapters before missing template. Supplemental regressions preserve a legacy integer-token error before later schema-field errors and legacy HTML option type checks before ordinary schema errors. |
| Stylesheet admission | Supplemental public checks reject an invalid UTF-8 stylesheet with a redacted field diagnostic and accept a readable UTF-8 control. This is not a claim of full stylesheet syntax, import, or referenced-asset validation parity. |
| Safety and versions | All 21 extended witness SHA-256 values are pinned; internal parser rejections assert the complete direct error, not a joined error that happens to contain it. C4 budget and A2 admission remain qualified by native boundary tests rather than paired legacy results. |

Reproduce the checked-in keyword and diagnostic cases with `GOTOOLCHAIN=local CGO_ENABLED=0 go test -count=1 -run '^TestValidateConfigPublicSchemaKeywords$' ./internal/cli` and the digest/internal redaction checks with `GOTOOLCHAIN=local CGO_ENABLED=0 go test -count=1 -run '^TestValidateConfigFileYAMLAcceptanceDarwin$' ./internal/config`. The ignored `build/evidence/v4-007-public.*/` bundle holds the exact tuples, fixture digests, observations and replay script. No public `render` or native NEG-01 result is implied.
