# Legacy compatibility contracts and fixtures

Use the [pinned source](baseline.md) for CLI and output comparison, and the separately pinned published archives for delivery. The tables identify **what to compare and who owns the check**, not tests run during baseline capture. The [observed probes](baseline.md#observed-cli-evidence) are the measured subset.

The inventory is a 3.x reference, not a native availability list. Use the
[development matrix](adr/009.md#contract-matrix) and the bounded contracts
below. Compare reader behavior against recorded evidence; this does not
require shipping either reader. Record each approved difference and any
temporary gap in the [register](breaking-change-register.md).

## Public command inventory

Bind all comparisons to the public executable and its shipped tools. Preserve the argument grammar, defaults, status, stdout and stderr separately, side effects, and error ordering where callers rely on them. The [usage guide](../../docs/user/usage.md#cli-commands), [book guide](../../docs/user/books.md), and pinned `--help` are the option catalogue; no assumption that all errors use stderr.

| Command | Surface to compare | Owner |
| --- | --- | --- |
| `help`, `--help`, `version`, `--version` | Default/help dispatch, usage, command names, missing/unknown/repeated inputs, version line and newline; test one success and one rejection where applicable | V4-006 |
| `info [--json]` | Text vs. parseable stdout-only JSON: `name`, `version`, `root_dir`, `yaml_parser`, `schema_path`, `schema_exists`, `template_path`, `template_exists`. Paths and backend are environment-dependent; keys and types are not. Treat toolkit-version changes explicitly. | V4-006, V4-007 |
| `locale [show\|set <lang>\|set --project <lang>]` | Selection, reported origin, persistence and rejection; explicit locale when supported → `SKELEPRESS_LANG` → project → global → `LC_ALL` → `LANG` → English for the CLI. Keep the [Bash/Python distinction](../../docs/dev/i18n.md#language-resolution), case/underscore normalization and regional/base fallback. Interface locale is not `document.language`. | V4-008 |
| `validate-config -c <yaml>` | Mandatory independently versioned [schema](../../schemas/skelepress-config.schema.json), supported keywords, types and unknown fields, YAML backend equivalence, semantic paths and file existence. No implicit defaults merge; compare documented renderer defaults separately. | V4-007 |
| `doctor [-c <yaml>] [--formats\|-f <list>]` | Config discovery, format overrides, required capabilities, strict vs. warning diagnostics, applicable TeX/engine requirement and native Mermaid probe. Preserve exit and streams under each failure. | V4-010, V4-011 |
| `render -c <yaml> [--dry-run] [--json] [--formats\|-f <list>]` | Validate before execution and require preflight; compare discovery and chapter order, explicit paths, format/default/override rules, names, links, resource actions and failure effects. Dry-run JSON uses `plan_version: 1`; compare `chapters`, ordered `pandoc.argv`/filters, `env`, `side_effects`, toolkit identity and declared vs. actual side effects. | V4-007, V4-011–V4-014 |
| `draft <file.md> [more.md...] [-t <title>] [-o <output.pdf>]` | Stable 3.x only; [withdrawn in development](breaking-change-register.md#t4d2--draft-development-withdrawal). Argument/input order and rejection, inferred title/generated name vs. explicit overrides, standard PDF pipeline, no TOC by default, temporary config and artifact behavior | V4-006, V4-013 |
| `book [args...]` | Stable 3.x grammar including `--help`, `--check`, `--out`; standalone/series manifests, per-volume configs, order, naming, formats and output roots. `--check` emits configs but does not render. [Temporarily withdrawn in development](breaking-change-register.md#t4d1b--bookkit-development-withdrawal). | V4-015 |
| `update [--check]`, `update --to vX.Y.Z`, `update --install-dir <path>` and the [installer](../../docs/user/install.md) | Stable discovery, explicit tag handling, managed-root/bin resolution and environment precedence, archive verification, clean failure, rollback and old executable continuity. Test local/dev install separately from the published install. | V4-016, V4-017; V4-036 owns channel isolation |

On 4.x development, the four former bootstrap Make targets refuse without
provisioning or changing installations; see the [temporary withdrawal](breaking-change-register.md#t4d32b--bootstrap-withdrawal).
Use explicit dependency setup; archive installation and update remain separate.

The existing legacy trust model permits trusted configurations and extensions; capturing rejection rules is not approval for new restrictions or for executing untrusted configurations. Verify the [security model](security-model.md) and [security policy](../../.github/SECURITY.md), including path/URL policy, mandatory preflight, missing resources, integrity validation and safe failure. Capture unchanged outputs or untouched install roots on rejection when the public contract promises them. Native subprocess bounds and platform paths are owned by V4-009 and V4-014.

## Native prototype — initial CLI-01 slice

The Go executable advertises only help, version and `info --json`. The existing aliases retain legacy dispatch, including ignored trailing arguments for help and version and repeated `--json` for `info`. `--` is not a separator for top-level or `info` parsing. Missing and rejected invocations at these boundaries return status 1 and write usage or the diagnostic plus usage to stdout, not stderr. The diagnostic uses the first offending token without splitting spaces and omits trailing newlines, as the legacy command substitution does.

The [approved 4.0 diagnostic contract](breaking-change-register.md#rejected-argument-diagnostics) treats ampersands and interpolation-like text as data. Bash versions may differ, but native diagnostics do not substitute the argument text again. Embedded controls display as printable escape sequences, for example `first\nsecond\rthird` or `\x1b[31m`. Printable Unicode and spaces stay literal. Existing trailing LF omission, message wording, exit status, and stream routing are unchanged.

The prototype prints compact usage and keeps the foundation's `4.0.0-dev` version line and four-key JSON identity (`version`, `stage`, `os`, `arch`). These identity and usage differences remain prototype-only; the approved diagnostic difference does not extend to them. Bare `info`, `update`, `doctor`, `draft` and `book` remain unavailable (status 2, empty streams, no fallback). `locale show` and public `validate-config` have their own slices. See [first PDF publication](#first-pdf-publication) for the qualified render path. The [initial LANG-01 subset](#native-prototype--initial-lang-01-subset) localizes compact help and current rejections; full help remains open. Legacy installation and configuration-backed `info` fields depend on V4-007; command-specific parity remains with the owning slices.

Run the differential check with the separately prepared, pinned legacy source CLI and an executable that can run on the test host. Pass the executable's build target, not the architecture of Python (the example uses a Go build for `darwin/arm64`):

```bash
python3 -B tests/integration/check-native-cli.py --legacy "$LEGACY/bin/skelepress" --native "$NATIVE" --target darwin/arm64
python3 -B tests/integration/test-check-native-cli.py
```

The checker compares exact expected exit and streams, including known Bash substitution variants, approved diagnostic differences, and separately identified prototype differences. It passes test argument values as explicit UTF-8 bytes on POSIX, independent of the parent interpreter's filesystem codec, and as strings on Windows. The published tag is release evidence, not the source of the CLI expectation.

The fixture snapshot compares relative entry names and types, regular-file content hashes, POSIX permission bits for non-symlinks, and symbolic-link targets without traversing links. On non-POSIX systems it does not compare permission modes; link tests are skipped if link creation is unsupported. Other reparse points are not traversed. The snapshot does not test ownership, ACLs, timestamps, extended attributes, writes outside the fixture, or transient changes restored before the second snapshot.

Only the permission-mutation negative control is skipped on non-POSIX hosts or when toggling the fixture file's owner-execute bit leaves its reported mode unchanged. The latter includes `chmod` returning `EACCES`, `EPERM`, `ENOSYS`, `ENOTSUP` or `EOPNOTSUPP` and leaving the mode unchanged. Unexpected errors fail the test. When the mode changes, the control must observe different snapshots; normal fixture comparisons are never relaxed.

## First PDF publication

On macOS ARM64, `render` uses only the current directory's
`skelepress.config.yaml`. Either `-c FILE` or `--config FILE` selects a file
relative to the caller or by absolute path, without discovery or fallback.
Apply the [physical selector rules](breaking-change-register.md#physical-render-configuration-selection)
before execution. Resolve `project.base_dir` from its directory, then `output.dir` from that base.
Validate the project and preflight local execution before composition.
Only the bounded M2/M4 PDF profile is supported. Preserve CLI-01 help and
unavailable forms. See [D1–D6](breaking-change-register.md#first-publication).

Configuration v1 adds the optional, closed `page.size` setting. Omission or
`a4` retains the A4 layout; `a5` and `6x9` select the physical sheet for
all pages of native public PDFs, including cover art. Optional `page.margins`
sets the body box in exact tenths of a millimeter; absent means 20 mm on each
side. Closed `page.layout` defaults to `one-sided`; `two-sided` mirrors the
body by physical shipout parity, including hidden folios and covers, without
inserting blanks. In either layout, geometry applies `page.binding_offset`
once on the inner edge (nonnegative exact tenths of a millimeter, default 0).
Native validation checks precision and the 106 × 140 mm minimum body after
binding. Duplex requires the LaTeX `build/page/before` hook and
`ReadonlyShipoutCounter`; simplex does not. Sheet size, cover placement and
publication identity are independent of layout and binding. The shared legacy
validator checks schema shape, number types and minima; legacy rendering
keeps each template's geometry.

Commit the verified PDF, merged Markdown, and `.skelepress` marker together
or publish nothing. The private marker is compact JSON with one trailing LF:
`version` is the integer `2`, `project` is a lowercase hexadecimal SHA-256
binding, then `files` maps the two portable result basenames in lexical order
to lowercase hexadecimal SHA-256 digests of their exact bytes. The binding
hashes the compact JSON array of validated `project.name`, selected config
basename, `project.base_dir`, `input.chapters_dir`, and `output.dir`, in that
order, without an LF (Go JSON string escaping, including HTML-sensitive
characters). The marker stores no absolute origin or personal metadata and
is a file, not an extended attribute.

Relocation with the same relative layout preserves identity. Chapter and image
edits, editorial settings, and result names (including date suffixes) do not
change the binding. Changing any of the five binding fields requires a fresh
publication. Internal recognition independently verifies the recorded pair;
public render still refuses every existing destination.

Report only the PDF and Markdown paths on stdout (0). Failure to report
an already committed publication
does not undo publication or change success; warn on stderr if possible.
Report ordinary rejections on stdout (1) without exposing raw tool errors.
Like the project engine, treat SIGINT and SIGTERM before commit as cancellation
(1). A broken stdout pipe after commit is a reporting failure, not cancellation.

## Native doctor — PDF availability

`doctor -c <yaml>` (or `--config`) validates before PATH lookup. Check declared
names first, then any additional PDF requirements in Pandoc, engine order.
A shared name is checked once at the strongest severity. Without PDF, no
implicit tools are added. Reports go to stdout; missing mandatory tools
return 1, warnings alone return 0. No automatic discovery, format overrides,
tool execution or authorization for render. See the [DOC-01 decision](breaking-change-register.md#pdf-tools-in-native-doctor).

## Native prototype — initial LANG-01 subset

Go embeds the same 14 catalogs as Bash. For compact help and top-level and `info` rejections, it tries `SKELEPRESS_LANG`, `LC_ALL`, then `LANG`, using the first nonempty value even if unsupported. It strips encoding and modifier suffixes, omits trailing LF as the Bash normalization does, and normalizes ASCII case and underscores. It tries the exact catalog and then the base language, and defaults to English. It does not interpret `LC_MESSAGES`, trim spaces or other whitespace, or read project/global preferences. Absent or empty translations use the embedded English string for the same key. Command syntax, exit status, streams, machine identities, and safe argument display do not change with locale.

Use a POSIX host that can execute the pinned Bash entry point. The subset compares exact localized diagnostic lines, status, streams, native compact usage, and fixture snapshots. It preserves the approved diagnostic escaping and literal substitution without treating Bash-version-specific interpolation or the intentionally omitted legacy command list as parity expectations.

```bash
python3 -B tests/integration/check-native-i18n.py --legacy "$LEGACY/bin/skelepress" --native "$NATIVE"
```

Persisted preferences, the `locale` command and source reporting, full help, other command diagnostics, and reader-language selection are not accepted by this subset.

## Fixture matrix

Reuse inputs and assertions in place. These are fixture definitions for future execution, not a new fixture repository or a claim that the full matrix passed. Each row defines the minimum observation to preserve; use the [comparison rules](testing-strategy.md#comparison-rules).

| Fixture and reusable evidence | Expected observation | Slice owner |
| --- | --- | --- |
| **CLI-01** — public help, version, info, invalid input and missing draft file on stable 3.x; [help](../../tests/l1/help.sh), [info](../../tests/l1/info.sh), [stable draft baseline](baseline.md) | Correct usage and args, JSON keys/types, exact exit and both streams; no artifact on rejection. Do not treat every exit 1 or every path field as interchangeable. | V4-006, V4-013 |
| **CFG-01** — [paired legacy witnesses](../tasks/v4-007-config-differential-acceptance.md) and [validation cases](../../tests/l1/validate.sh) | Public Go `validate-config` uses explicit selection and native YAML/schema, semantic, and resource validation. Compare every supported schema keyword, including `anyOf`, with both fixed legacy readers. Preserve status, streams, safe fields and precedence where compatible with approved [C1–C5](breaking-change-register.md#cfg-01-public-compatibility-decisions) and A1/A2. Record platform qualification independently. | V4-007 |
| **LANG-01** — regional, fallback and persistence cases in [locale tests](../../tests/l1/locale.sh) | Same regional identifier and origin, expected exact localized messages, no save on rejection, catalog placeholder parity; use disposable HOME/project. | V4-008 |
| **DOC-01** — [doctor cases](../../tests/l1/doctor.sh) and [fixture with required command](../../tests/fixtures/doctor-config-required-cmd.yaml) | Same format-specific dependencies, warnings vs. failures, and mandatory engine rules; deterministic missing-command stubs first, real toolchains separately. | V4-010, V4-011 |
| **PLAN-01** — [conformance inputs](../../tests/conformance/cases/) and [expected plans](../../tests/conformance/expected/), backed by [plan tests](../../tests/l1/render/plan.sh) | Preserve plan version, natural vs. explicit order, option precedence, output targets, ordered engine argv, resource actions and no render writes or engine call during a dry run. | V4-012, V4-013, V4-014 |
| **LAYOUT-A** — single YAML project, [public manual](../../examples/manual/skelepress.config.yaml); [multi-format check](../../tests/integration/check-multi-format.py) and [reader browser check](../../tests/integration/reader-browser.sh) for focused assertions | With explicitly selected PDF/EPUB/HTML, compare chapter order, filenames, headings/TOC and working internal links. Check PDF text/page roles, EPUB package/nav and HTML reader DOM/theme behavior. | V4-010, V4-013, V4-014; V4-018 aggregates |
| **LAYOUT-B** — distinct manifest-driven [public series](../../examples/book-kit/series/), with [standalone control](../../examples/book-kit/single/) and [V4-015 recovery criteria](../tasks/v4-015-bookkit.md) | Compare `book --check` manifests, volume order, emitted YAML and output roots; then compare book outputs from a selected generated volume, retaining native book naming, volume-specific TOC, template/format selection and no cross-volume content leakage. | V4-015, V4-013; V4-018 aggregates |
| **FMT-01** — [running headers](../../tests/integration/check-running-headers.py), [book styles](../../tests/integration/check-book-styles.py), [EPUB reader probe](../../tests/acceptance/epub-reader/README.md), [HTML check](../../tests/integration/check-html-format.py) | Retain PDF page sizes, page-role/header positions and fonts; retain EPUB package/spine/nav and link targets; retain HTML embedded resources/presets, navigation, responsive and no-JS behavior. Use existing tools and tolerances on applicable fixtures; record inspected pages/screens separately. | V4-010, V4-013, V4-014, V4-018 |
| **ADAPT-01** — custom [Lua filter](../../tests/conformance/cases/assets/identity.lua), [TeX template](../../tests/conformance/cases/assets/custom.tex), [real Mermaid project](../../tests/integration/l3-mermaid-project/) and [render regressions](../../tests/l1/render/) | Preserve Pandoc Markdown/extensions and filter args/order, custom and shipped templates, enabled/disabled TeX, Mermaid, emoji and WebP capabilities, failure behavior and output formats. No silent fallback when a declared engine is unavailable. | V4-010, V4-013, V4-014 |
| **DELIVERY-01** — [install tests](../../tests/l1/install.sh), [update tests](../../tests/l1/update.sh), and [candidate checker](../../scripts/dev/check-release-candidate.py) | For local fixtures, preserve root/bin precedence, stable and explicit selection, checksum rejection, and rollback to the prior executable; record real install/rollback observations separately, using the exact hosted archives only in isolated roots. No real production update or release. | V4-016, V4-017; V4-036 separately |
| **NEG-01** — invalid paths/config from [validation tests](../../tests/l1/validate.sh), missing inputs, [render CLI cases](../../tests/l1/render/cli.sh) and checksum/rollback cases | Fail with the correct exit and distinct streams, no unintended file/process/install effect, no silent fallback. Add native path/cancellation/lock cases in the owning slices, not by weakening the baseline. | V4-011 for preflight; V4-013 for mandatory public render integration; V4-018 aggregates. V4-009, V4-014, V4-016 and V4-017 retain their own negative cases. |

The two layouts use different configuration entry points and filesystem shapes. They are **representative public seeds**, not evidence that two real consumer repositories have already reached parity. No fixture should contain private consumer documents, credentials, or organization-specific paths.
