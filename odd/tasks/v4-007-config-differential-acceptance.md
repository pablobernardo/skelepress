# V4-007 — macOS configuration acceptance evidence

Status: Local verification passed; full V4-007 acceptance remains open. Test/evidence only; no public Go entry point or production behavior changes. Integration base `ef4846a54ec415bfbc8203814eb56458c9fd8305`, tree `ff3693d94c5f76954a386c36aac396c97bc255e6`.

## Specs

1. S1 — Characterize the public legacy `validate-config` boundary against the fixed source oracle using existing valid and invalid `CFG-01` fixtures. Record status, exact streams, field/order, and backend evidence separately for PyYAML and Ruby. Record an unavailable backend as unverified, without installing anything.
2. S2 — Exercise the same cases through the existing internal Go file-loading boundary on qualified macOS. Assert typed success or nil configuration, redacted diagnostic fields and precedence, and unchanged project state. Carry forward R3-002's exact base, CSS entry and chapter path assertions. No native CLI parity claim.
3. S3 — Exercise legacy `NEG-01` rejected render before engine action and output production, and record the boundary's precise limits. Record approved differences and remaining platform, backend and public-interface gaps. Run applicable focused/full checks and required workspace review. No staging, commits, pushes, hosted CI, merge or publication; preserve protected worktrees.

## Tasks

- T1 — S1/S3: Fixed legacy evidence captured; exact tuples, Ruby backend and side effects verified. Inline; uncommitted.
- T2 — S2: Internal fixture assertions and R3-002 passed in the focused native run. Inline; uncommitted.
- T3 — S1–S3: Outcomes recorded and local checks passed. Inline; uncommitted.
- T4 — S3: Workspace review applicability blocked at assessment of intended untracked files. No review started.

## Log

- L1 — Scope: bounded differential acceptance on integrated `4.x-dev`, with no delivery and no investigation of the suspended Linux candidate.
- L2 — Fixed source oracle commit `8e391a106e10cc1d1bb5c94b27fef57f7f960129`, tree `882264ef68d1437ced1f40862aa9f92b5dfb67fb`. One local interpreter inventory found no PyYAML on the available PATH interpreters; system Ruby 2.6.10 and Psych 3.1.0 are available. No further infrastructure diagnosis or dependency installation.
- L3 — Fixed legacy public command evidence: 10 validation cases and two rejected render cases passed exact status/stdout/stderr, isolated file inventories and a Pandoc invocation sentinel. `info --json` confirmed `yaml_parser: ruby`. Go fixture byte parity against the oracle was checked before execution.
- L4 — Native focused run: `GOTOOLCHAIN=local CGO_ENABLED=0 go test -count=1 -v -run '^TestValidateConfigFile(LegacyFixtures|Resources)Darwin$' ./internal/config` passed on the first attempt. All ten paired fixtures and the existing 21 resource cases (including R3-002) ran on macOS 27.2 ARM64/local APFS with Go 1.27.4. No production fix was needed, so there was no meaningful implementation RED/GREEN.

- L5 — Full uncached Go suite, race, vet, and formatting passed. `make gate` passed 1,199 assertions with zero failures, 14 locale catalogs (230 keys), documentation reference validation, and five plan cases.
- L6 — The native review runner returned `assessment-unavailable`: `untracked files require an explicit declaration`, even though the runner was given both intended untracked paths. Inspection could select both paths, but review applicability was not established. No review lineage, reviewer runs, staging, or retries.

### Backend evidence

| Backend | Observation |
| --- | --- |
| Ruby stdlib | **Observed.** `info --json` returned `yaml_parser: ruby` with Python 3.15.2 lacking PyYAML and system Ruby 2.6.10/Psych 3.1.0 available. The fixed source uses `YAML.safe_load` with `permitted_classes: []` and `aliases: false`, then transfers JSON back to Python. |
| Python/PyYAML | **Unverified at runtime.** The pinned loader tries `yaml.safe_load` on UTF-8 input first; an unavailable import or a `None` result can fall through to Ruby. No available interpreter imported PyYAML in the bounded inventory. A real PyYAML run must confirm that backend before repeating the same cases; this Ruby run says nothing about PyYAML parity. |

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

**Matched:** both boundaries accepted the two valid fixtures and rejected the same eight invalid cases. In the dual failure, both reported chapters first. Each native rejection returned nil configuration, and the typed successes retained a numeric version and boolean strictness. Native before/after project inventories matched. R3-002 checks the untrimmed base, single CSS entry, and chapter path in the returned map.

**Rejection effects:** ordinary legacy `bin/skelepress render -c fixture.yaml`, with missing version and missing chapters in separate roots, returned the same status, stdout and stderr as the corresponding validation rows. Neither command created lasting output or invoked the Pandoc sentinel. The snapshots compare paths and file content before and after; they do not prove absence of all transient writes. Legacy validation itself invokes Python/Ruby; the sentinel measures Pandoc only. The Go boundary validates in-process and has no renderer entry point, so these checks do not qualify native render rejection or its exit status and streams.

### Compatibility and remaining gaps

- **Different by design:** existing native errors preserve only category, keyword and structural path; the legacy output discloses field names and resolved resource paths. This characterization grants no public diagnostic-format change. The [approved register](../migration/breaking-change-register.md) records bounded, tag-free YAML, internal-only scalar/structural differences and qualified local-file admission. The [D.6 correction](v4-007-native-configuration.md) separately bounds physical resource traversal. This slice adds no new compatibility difference or public approval.
- **Unverified:** repeat the paired cases with genuine PyYAML; extend the matrix to malformed/ambiguous YAML and approved differences before public adoption. Existing native parser tests and historical Ruby scalar evidence are not a two-backend CLI differential.
- **Unverified:** native public `validate-config` exit/status/stream and field parity, and native render rejection before tool invocation or output in the eventual validated entry point. Complete these against the fixed contract in [CFG-01 and NEG-01](../migration/compatibility-contract.md#fixture-matrix).
- **Unverified:** complete V4-007's native admission evidence beyond qualified macOS ARM64/local APFS, including the separately suspended Linux D.4.3 verification and platform qualification, and Windows admission. Cross-builds or Go foundation smoke are not equivalent. V4-007 remains open and V4-012's direct prerequisite is unchanged.
