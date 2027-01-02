# Breaking-change register

**Approved for 4.0:** CFG-01 decisions C1–C5, rejected-argument diagnostic representation, tag-free YAML configuration, qualified local configuration-file admission, and bounded public stylesheet
admission, plus the natural-order PDF discovery and native doctor PDF requirements and first publication below. Proposed changes are not exceptions to the [compatibility contract](compatibility-contract.md).

Use this register as the single index for individually approved breaking changes. Each entry must record:

- The decision and rationale, why preserving the contract was not viable, and the approval reference.
- The affected contracts, old and new behavior, and consumer impact.
- Migration instructions, updated examples, the changelog entry, and toolkit and configuration contract version impacts.
- Verification commands and results, including compatibility and security coverage where relevant.

## DEV-01 Development runtime

**Decision:** The maintainer accepted [ADR 009](adr/009.md) for development
only. The individual slices below record withdrawals. Keeping
executable 3.x paths and selecting a YAML reader by host availability would
preserve two authorities.

**Impact at T4:** callers cannot invoke the Bash entrypoint, import Python
helpers or select PyYAML/Psych. Use the native executable and its validated
configuration subset, not script paths. Keep 3.x explicitly for unsupported
commands. No new public grammar, schema version, release or change to stable
installs here. Public breaks still follow [ADR 002](adr/002.md).

**Temporary gaps:** V4-006/012 own missing CLI forms and public plan output;
V4-010/012/013 cover adapter, plan and execution gaps for EPUB and HTML;
V4-015 owns Bookkit and V4-016/017 own update and distribution. Native replacements are incomplete. Track each gap
against the [task register](../v4-index.md#task-register) and require its
contract tests and migration evidence before claiming recovery. At T4 attach
examples, changelog, version assessment and actual [control results](adr/009.md#required-evidence-before-retiring-controls).

### T4.D3.2b — Bootstrap withdrawal

The maintainer approved [T4.D3.2b](../tasks/t4-d3-2b.md) under DEV-01,
[ADR 009](adr/009.md) and [ADR 002](adr/002.md). Automatic dependency setup
is temporarily unavailable on 4.x development, with no replacement or
fallback. The four Make names explicitly refuse without provisioning or
altering installations. Prepare [dependencies explicitly](../../docs/user/install.md#development-dependency-setup)
or select stable 3.x separately. Published install, update and CI provisioning
are unchanged. This targets toolkit 4.0 only; YAML v1 and `VERSION` are unchanged.
See [Unreleased](../../CHANGELOG.md#unreleased).

### T4.D3.2a — Checkout installation withdrawal

The maintainer approved [T4.D3.2a](../tasks/t4-d3-2-local-install.md) under
DEV-01, [ADR 009](adr/009.md) and [ADR 002](adr/002.md). A checkout no longer
acts as a managed release or development installer; it cannot activate a
working tree as a release. Both Make targets and the direct script are absent,
with no fallback. Existing installations and published 3.x are unchanged.
This change targets toolkit 4.0 only, with YAML v1 and `VERSION` unchanged.
Use the [direct Go build example](../../docs/user/install.md#run-the-native-cli-from-a-development-checkout)
or choose the [pinned 3.x reference](baseline.md) explicitly for historical
recovery. See [Unreleased](../../CHANGELOG.md#unreleased). The task record
tracks refusal, installation preservation, and installed-locale evidence.

### T4.D2 — Draft development withdrawal

The maintainer approved [T4.D2](../tasks/t4-retire-draft.md) under DEV-01,
[ADR 009](adr/009.md) and [ADR 002](adr/002.md) to remove temporary YAML
synthesis and its Bash dispatch. Target major 4 only; stable 3.x, YAML v1 and
configured render are unchanged. Keep `VERSION` until release preparation.
See [migration and examples](../../docs/user/migration.md#quick-pdfs-on-the-development-branch)
and the [changelog](../../CHANGELOG.md#unreleased). Verify unknown-command
rejection without writes or fallback, localized render errors and packages.
A future native preview for loose Markdown or Studio could support ordered
inputs, a title and an explicit destination without synthesizing YAML.

### T4.D1b — Bookkit development withdrawal

The maintainer approved [T4.D1b](../tasks/t4-d1b.md) under DEV-01,
[ADR 009](adr/009.md) and [ADR 002](adr/002.md) to remove duplicate application
responsibility. Development rejects `book` as unknown and omits the direct
builder. The break targets major 4 only; stable 3.x and YAML v1 are unchanged.
Keep `VERSION` until release preparation. No bridge or release.
See the [migration and stable commands](../../docs/user/migration.md#bookkit-on-the-development-branch),
[example fixtures](../../examples/book-kit/README.md) and [changelog](../../CHANGELOG.md#unreleased).
Require [V4-015 parity evidence](../tasks/v4-015-bookkit.md) before restoring
the capability. Verify unknown-command rejection without writes and package
contents against the candidate tree. Require the T4.D1b gates before integration.

## First publication

**Approval:** [D1–D6](../tasks/native-first-publication.md) under
[ADR 002](adr/002.md), development toolkit 4.0 only, YAML v1 unchanged.

**Impact:** Unlike 3.x, bare render discovers a conventional file (D1).
Keep configured paths (D2) but reject every existing output directory (D3):
per-file updates cannot guarantee exclusive publication of a verified pair.
Limit execution to the qualified PDF profile (D4) and private physical parent
(D5). A broken output stream after commit must not invite a second write (D6).

**Identity:** [S1–S2](../tasks/publication-identity.md) add a verified
[`.skelepress` marker](compatibility-contract.md#first-pdf-publication) for
public native render only. The YAML schema and the two reported paths are unchanged.

**Migration:** As a one-time manual step for an older output (unmarked or v1),
leave it intact and choose an unused destination under the private project
(for example, change `output.dir` from `output` to `output-v4`), or archive
the entire old directory elsewhere before reusing its name. Run
`skelepress render -c skelepress.config.yaml` once for the new destination.
Do not retrofit a marker: even a marked existing destination is refused.
Use 3.x for other profiles. See [Unreleased](../../CHANGELOG.md#unreleased);
verify with `go test ./...` and external M2/M4
publication and refusal checks.

### Physical render configuration selection

**Approval (ADR 002, toolkit 4.0, YAML v1 unchanged):** The maintainer
approved two render-only exceptions to D.4 for first publication. Reading
a configuration for validation does not authorize executing its project.
Require physical traversal and a regular selected file without intermediate
or final symlinks to keep project ownership and relative origins unambiguous.
Reject CR and LF in the selector to keep execution paths single-line.
On Darwin ARM64 the final filename can contain `:` or `\` (for example,
`-c 'Edición: invierno.yaml'`). Directory and tool path restrictions still apply.

**Migration:** Pass the physical configuration path, for example
`skelepress render -c ./book.yaml`. Rename files containing line breaks
and check relative project paths when migrating from a link. Safe dot
components and repeated separators are accepted; missing or linked directories
cannot be erased by traversal. See [Unreleased](../../CHANGELOG.md#unreleased)
and `TestNativeRenderPhysicalSelection`. Neither exception changes validation,
other resources or Homebrew and MacTeX executable resolution.

## PDF tools in native doctor

**Approval:** Maintainer-approved [V4-011 PDF requirements](../tasks/v4-011-pdf-requirements.md)
under [ADR V4-002](adr/002.md), DOC-01. Toolkit 4.0 only; YAML v1 unchanged.

**Impact:** In 3.x a configured list could omit Pandoc or make its absence
a warning; PDF engine handling could group listed TeX names. Native #330
checked only listed commands. Both could miss a prerequisite of the qualified
PDF path. Native doctor now fails for missing Pandoc or the configured PDF
engine, even in lax mode. It neither substitutes engines nor drops explicit
requirements. No legacy Python or curl defaults are added.

**Migration:** For example, with `formats: [pdf]`, `pdf_engine: xelatex` and
`required_commands: []`, put both `pandoc` and `xelatex` on PATH before CI
runs doctor. See [Unreleased](../../CHANGELOG.md#unreleased) and the
[prototype usage](../../README.md). Run `go test ./internal/cli ./internal/preflight`
for availability, exit status and non-execution checks.

## Native PDF discovery: ASCII filenames for natural order

**Approval:** The maintainer individually approved this public toolkit 4.0
exception under [ADR V4-002](adr/002.md) for natural `*.md` discovery with an
empty explicit list. This decision is separate from the implementation review
(`review-3b021baabc5a70f7`, tree `a47b385ae895b2fe2feecb049d698d55125b5dd8`).

**Reason and impact:** Legacy accepts non-ASCII filenames, but Python 3.12.16
and 3.15.3 order `digit-11.md` and `digit-𐵂.md` differently: their Unicode
databases disagree about U+10D42. Rather than silently choose one chapter
sequence, the native planner rejects natural discovery if any matched filename
is non-ASCII. Alphabetical discovery and explicit lists are not subject to
that restriction. This is not approval for other discovery patterns or changes
to explicit selection, public render, or configuration contract `version: 1`.

**Migration:** See the [ordered-list example](../../docs/user/migration.md#native-pdf-chapter-discovery)
and [unreleased changelog](../../CHANGELOG.md). Use alphabetical order only when
its ordering is acceptable; otherwise list chapters explicitly.

**Verification:** On macOS ARM64/local APFS, `go test ./internal/renderplan`
on the reviewed candidate matched the legacy dry-run from two working
directories: 13 natural paths / 17 argv, 15 alphabetical paths / 17 argv,
and the explicit manual's 7 paths / 37 argv. Independent Python 3.12/3.15
checks confirmed rejection of the disputed pair without partial inputs and
preserved alphabetical and explicit controls. Guarded planning succeeded with
file creation, fork and external execution denied. The local repository gate
passed 1,200/1,200. This is not cross-platform qualification, complete
V4-012 acceptance, or evidence that Go generated a PDF.

## CFG-01 public compatibility decisions

The maintainer approved C1–C5 together as five named public exceptions under [ADR 002](adr/002.md). The default remains compatibility with both pinned legacy readers. Internal approval alone was not public approval. See the [paired evidence](../tasks/v4-007-config-differential-acceptance.md) and [4.0 migration examples](../../docs/user/migration.md#native-configuration-validation).

| Decision | Legacy → Go | Rationale and migration |
| --- | --- | --- |
| **C1 — YAML structure** | Both accepted duplicates (last value wins) and inline merges. PyYAML accepted aliases but rejected additional documents; Psych rejected aliases but read only the first document. Go rejects all four: duplicate keys, aliases, semantic merges and additional documents. | Use one mapping, unique keys and literal values. No reader-dependent structure. |
| **C2 — Scalars** | PyYAML and Go keep `YeS`, `nUlL` and `-.5` as strings; Psych resolved them as boolean, null and float. Both legacy readers interpreted `1:30` numerically but disagreed on its value. They also disagreed on short dates and fractional underscores. Go rejects unquoted sexagesimal, recognized date/timestamp forms and fractional underscores. | Quote intended text. Use plain `true`, `false`, `null` and ordinary decimal notation when those types are intended. |
| **C3 — Parser and numeric limits** | Both legacy readers accepted the 1 MiB + 1 byte, 50,000-item-plus-mapping and 129-digit witnesses; both rejected the depth witness later on item type. Go allows up to 1 MiB including BOM, composed depth 64 (scanner block and flow limits also 64 independently), and 50,000 nodes including the document wrapper. Numeric limits are 256 decoded bytes, 128 canonical integer or written mantissa digits, and absolute exponent 1,000. Decimal conversion is exact without binary floating point. | Flatten and reduce oversized configurations and simplify literals without changing meaning. `version: 01` remains an integer, while `version: 1.0` is rejected. |
| **C4 — Physical path resolution** | No matching legacy budget or paired threshold tuple was observed. Go allows up to 16,384 component steps and 1 MiB of cumulative input, probe-spelling and link-target bytes per physical resolution, using the existing redacted field diagnostic at rejection. Direct absolute resource checks and in-bound behavior are unchanged. | Shorten extreme paths or link chains. This is not a containment rule. |
| **C5 — Safe localized diagnostics** | Legacy validation reported exit 0/1 on stdout with empty stderr; it could include arbitrary keys, values, resolved paths and parser text. The empty-document message misleadingly reported no parser. Go preserves status, streams, safe schema fields and precedence where compatible with admission/parser checks, reuses localized catalogs, omits untrusted snippets, values and property names, sensitive paths and underlying causes, and reports empty YAML as invalid input. | Use exit status for automation. Display the diagnostic as-is; do not scrape its data or assume a machine-readable format. |

**Versions:** These observable differences are for toolkit 4.0. The authoritative schema and its `version: 1` contract are unchanged; the migration affects YAML decoding, admission, validation bounds, and CLI diagnostics, not required schema fields or the configuration version value. The separate A1/A2 approvals below remain bounded. G1 changes acceptance ownership only and is not a compatibility exception.

**Verification:** C1–C3 and C5 have named witnesses in the [31-case record](../tasks/v4-007-config-differential-acceptance.md). C4 has native boundary tests only; A2 likewise lacks an exact paired legacy platform tuple. Public Go results and the closure checklist belong in the same record; this entry is not a release or Linux/Windows qualification.

## Bounded public stylesheet admission

- **Decision:** Maintainer approved keeping standalone UTF-8 readability in
  native `validate-config`, rather than deferring that diagnostic. Allow only
  regular files on local APFS, with inclusive limits of 1 MiB per file and 8 MiB
  per invocation across distinct physical stylesheets. Reject detected size or
  metadata changes instead of resuming a read. No deadline or immutable
  snapshot is promised. Render-specific CSS syntax, imports and assets are
  outside standalone validation.
- **Impact:** The integrated CFG-01 check could accept larger stylesheets and
  readable regular files on mounts other than local APFS. Those may now be
  rejected. The existing localized, redacted `output.html.custom_css` index
  diagnostic, exit code and streams are unchanged. The checked-in stylesheet
  sample is 173 bytes; consumer sizes and native admission beyond macOS
  ARM64/local APFS are not qualified. This is a toolkit 4.0 change; the YAML
  schema and configuration contract `version: 1` remain unchanged.
- **Migration:** Copy stylesheets to a supported local volume and update the
  configured path. Remove, trim or minify oversized entries. See the
  [migration example](../../docs/user/migration.md#native-configuration-validation)
  and the [changelog](../../CHANGELOG.md).
- **Verification:** The [stylesheet hardening task](../tasks/v4-007-stylesheet-hardening.md)
  records public exact-boundary results, retained diagnostics, and evidence for
  the filesystem predicate and bounded reads. It is not complete stylesheet
  parity or release authorization.

## Tag-free YAML configuration

- **Decision:** Maintainer-approved for 4.0 in V4-007 B.3. Skelepress consumes a declarative configuration subset, not arbitrary YAML. Reject every explicitly tagged node, including bare `!`, rather than treating normalized tag identities as trustworthy. This supersedes explicit-tag admission and conversion, not the other structural protections.
- **Enforcement:** The pinned `go.yaml.in/yaml/v4 v4.0.0` native `Loader` preserves `TaggedStyle` for explicit specific tags and `Tag == "!"` for the non-specific form. This marker contract—not the original tag spelling—is required. The bounded gate checks the root, keys and values and returns only `explicit_tag_not_allowed` and a source position. Scanner/parser failures retain their existing classification. Unused `%TAG` directives and literal exclamation marks are not tagged nodes.
- **Impact:** No explicit tags were observed in the inspected in-tree configurations, examples, or consumer fixtures. External consumers were not inspected. Both fixed legacy backends accepted `!!int "01"` in the [extended matrix](../tasks/v4-007-config-differential-acceptance.md#extended-yaml-matrix). The legacy runtime and schema are unchanged. This is a major toolkit-version change for the 4.0 cutover; assess configuration contract versioning separately before public use.
- **Migration:** Replace `!!str 123` with `"123"`, and bare `! 123` with `"123"` when a string is intended. Replace `!!int "01"` with `1`, `!!bool true` with `true`, `!!seq [a, b]` with `[a, b]`, and `!!map {k: v}` with `{k: v}`. Arbitrary custom tags have no general replacement.
- **Verification:** `go test -count=1 -run '^TestYAML' ./internal/config` covers admission, redaction, and the unchanged parser limits. [V4-007 B.3](../tasks/v4-007-native-configuration.md#slice-b3--tag-free-yaml-configuration-internal-only) records the historical finding and internal proof. The legacy and Go internal result does not replace public differential acceptance, migration guidance, updated examples, or a changelog entry at cutover. It does not authorize publication.

## Local configuration-file admission

- **Decision:** V4-007 D.4 approves native configuration-file loading only for explicitly selected, admissible regular files on qualified local filesystems. Reject special files and unsupported or unclassifiable filesystems rather than performing unrestricted reads. This is a local CLI policy, not confinement or a rule for every resource path. Ordinary relative and absolute paths and admissible file links retain native interpretation; the effective configuration parent is not the physical target's parent. Trailing separators follow native open behavior and are not stripped to match the fixed legacy reader.
- **Initial scope:** D.4.1–D.4.2 admit only local APFS on macOS, with type and filesystem preflight, read-only nonblocking/no-controlling-terminal open, and checks on the actual descriptor before reading. The 1 MiB limit includes BOM; one lookahead byte detects excess. Errors are redacted; failure returns no bytes. Preflight cannot prevent every replacement/open-time effect. No hard deadline or immutable snapshot is promised. Neither Linux nor Windows is supported by this candidate; no ordinary-open fallback. Future Windows admission excludes device/pipe and raw namespaces, reserved DOS aliases, UNC/network shares, alternate streams, and unsupported reparse points (including junctions and cloud placeholders).
- **Impact and migration:** External consumers were not assessed. For a configuration on an unsupported filesystem or object, select an ordinary file on a supported local volume instead. Affected paths may have worked in the legacy CLI; the current legacy runtime and schema are unchanged. Public migration guidance, changelog, and compatibility verification are cutover work, not publication authorization.
- **Verification:** `go test -count=1 ./internal/config` and the [D.4 task record](../tasks/v4-007-native-configuration.md#slice-d41d42--bounded-local-configuration-loading-internal-only) distinguish native observations from compile-only evidence.

## Rejected argument diagnostics

- **Decision and rationale:** Maintainer-approved V4-006 correction R1-001 for toolkit 4.0. Shell-dependent replacement, line breaks and terminal controls are unsafe in reported argument values: they can alter the apparent message or terminal state. This approval does not cover changes to other wording, parsing or CLI contracts.
- **Affected contract:** The pinned 3.x Bash CLI can rewrite `&` to a placeholder and display embedded controls literally. Native top-level unknown-command and `info` unknown-argument diagnostics insert printable argument text, including spaces, `&`, and interpolation-like syntax, as data. Unsafe controls use visible escapes; for example, an embedded newline displays as `\n`, carriage return as `\r` and escape as `\x1b`. Invalid UTF-8 bytes use `\xNN`. Existing trailing LF omission, message wording, exit 1 and stdout-only routing are preserved. Legacy runtime behavior is unchanged.
- **Migration:** Invocation syntax and argument bytes are unchanged. Consumers that compare raw diagnostic values should expect the new display representation; do not treat diagnostic text as a reversible encoding of argv. Exit and stream checks can remain unchanged. V4-008 must preserve safe value rendering when locale selection is introduced. This is a toolkit 4.0 change, not a configuration-contract version change. User-facing migration examples and the changelog entry remain delivery work for 4.0, not publication authorization.
- **Verification:** `go test -count=1 -run '^TestRejectedArgumentDisplay$' ./internal/cli` pins exact ordinary and escaped diagnostics on both routes. The [CLI-01 differential commands](compatibility-contract.md#native-prototype--initial-cli-01-slice) compare control and interpolation cases against pinned Bash versions with exact streams and status; the [V4-006 task record](../tasks/v4-006-native-cli.md) records the observed results and rejection isolation evidence.
