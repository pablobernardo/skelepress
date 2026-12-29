# V4-017 — Borrowed toolkit for controlled M1
Base: 74c97b4ad3413ced122689782d5dfb7951bb1365. Internal macOS ARM64/local APFS only.
No public CLI, dependency, V4-009, V4-012, V4-013, distribution or installation changes.

## Specs
- S1. The maintainer-operated qualification environment independently provisions and exclusively assigns one fresh private root per execution with existing templates and filters directories. Keep ancestors and mounts stable and consumers read-only through all descendants. No automatic reuse after failure; retire unverifiable workspaces. Never create or remove borrowed directories. Independently check physical root, descriptor-relative containment and identities, ownership, permissions, ACL and ownership-enforcing local APFS. Reject symlinks, collisions and unsupported targets. No claims against hostile same-user, privileged or mount mutation.
- S2. Keep Inspect read-only and reuse complete bounded archive validation against an independently trusted digest. Before writing require unique regular templates/default.tex, filters/inline-code-breaks.lua and filters/heading-page-break.lua. Exclusively create only these files with exact bytes. No partial qualification. Only the executor releases after all consumers finish; cancellation or child exit is insufficient. Invalidate all views and clean only verified owned entries on release or failure. Preserve substitutions and surface cleanup failures.
- S3. Isolate Darwin D01 F_GETPATH buffer and D02/D03 fgetattrlist request and response pointer conversions. Document safety, lifetime, bounds, return validation and failure semantics. Remove D04 unsafe.Sizeof. Preserve CGO-disabled builds. Test native admission, content, minimal planner compatibility, lifetime, cleanup, substitution and failures without executing engines.
- S4. Obtain real pinned Semgrep SARIF for revised source before implementing recognition. Keep full raw SARIF. Permit only three unique warning findings for reviewed D01–D03 bound to exact scanner, rule, severity, source identity, operation and finding range. Fail closed on ambiguity or altered native boundary. No automatic refresh, suppressions, blanket exclusions, generic framework or weaker thresholds. Changes to enforcement and exception identities require explicit security review. Report raw, reviewed and remaining counts separately. Maintain Gitleaks enforcement.
- S5. Positive and negative gate controls: exact findings, unrelated unsafe in another file or same file, modified approved source, duplicates, wrong rule or severity, absent or malformed evidence, Gitleaks. Verify Go suite, race, vet, format, modules, cross-compilation, actual security scans, make gate, independent security verification and mandatory native workspace review. Preserve any correction request without submitting a plan.

## Scoped project-mode decision

Internal `pdfqual` project mode may use only the directly embedded default
PDF template and two always-on filters, with independent reviewed per-file
SHA-256 pins, when both archive options are absent. Verify all embedded bytes
before materialization; never fall back between sources. This extends the
resource source, not S1–S2 workspace admission, lifetime or cleanup. Fixture
mode and an explicit external pair retain full archive inspection. Embedded
pins identify only three source files, not a V4-017 external archive or a
V4-036 release; the legacy payload is unchanged. Redistributed copies or
substantial portions must retain the [MIT copyright and permission notices](../../LICENSE).

## Tasks
- T1 · S1–S3 · bounded writer · resource implementation and focused tests · passed
- T2 · S4–S5 · parent and bounded writer · scanner evidence, enforcement and controls · passed locally
- T3 · S5 · parent and verifier · definitive staged checks and native review

## Log
- L1. One workspace review candidate, no commits or publication. Pandoc permitted only within the documented repository gate. Historical candidates and administrative proofs remain separate.
- L2. Darwin ARM64 focused tests passed after RED against historical directory allocation. Borrowed roots and branches survive release. No engine execution.
- L3. Semgrep OSS 1.86.0 reported D01–D03 at 23:11–35, 44:11–34, 45:11–36. Severity is the rule default. Match IDs survived source changes, so the checker also pins the full source SHA-256. Exact original SARIF: 3 raw, 3 reviewed, 0 blocking. Additional unsafe code elsewhere blocked 1; in the same file blocked 4; source-only drift blocked 3. Explicit security review is required for changes to the checker or approved identities. No automatic renewal.
