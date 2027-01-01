# AGENTS.md — Skelepress 4.x migration

## Mission and branch scope
Build a standalone, local-first, MIT-licensed publishing CLI for PDF, EPUB and HTML across consuming repositories. Keep the declarative configuration model and one repository. `main` remains the stable release line until approved 4.0.0 cutover; `3.x` is the long-term 3.x maintenance branch. Freeze 3.x functionality except for critical security, data integrity and blocking compatibility patches. Port relevant fixes deliberately. Base migration feature branches on `4.x-dev` and target it for integration. Do not publish, merge, commit, push, create branches/issues/PRs, install dependencies or change external settings without explicit authorization for that operation.

## Engineering principles

All contributors and AI agents must read and follow [ENGINEERING.md](./ENGINEERING.md) before planning, implementing, testing or reviewing changes.

These shared principles complement repository-specific requirements and governance. They do not override approved security guarantees, public contracts or mandatory review obligations.

Report conflicts and request maintainer clarification.

## Migration rules
- Go lives at the repository root. [ADR 009](odd/migration/adr/009.md) separates development retirement from stable replacement. Keep the legacy application until explicit T4 authorization and equivalent controls for retained behavior. Go exposes a bounded public PDF workflow, not full parity. Stable 4.0.0 requires a complete Go runtime and validated interchangeable adapters, not replacement of Pandoc, TeX, Mermaid or cwebp. Add native engines progressively later; remove superseded external adapters only after demonstrated native parity and explicit cutover approval.
- Preserve behavior by default. Breaking public CLI, configuration or default behavior requires a major toolkit bump. Obtain explicit approval, document impact and migration, verify the change, and record it in the [breaking-change register](odd/migration/breaking-change-register.md), examples and changelog. Assess the configuration contract version independently. Do not drop legacy capabilities merely because they are difficult to migrate.
- Target macOS, Linux and Windows on AMD64 and ARM64. Record cross-compilation, native execution and real toolchain acceptance separately. Follow [ADR 005](odd/migration/adr/005.md) for the exact module minimum and CI toolchain; see [foundation evidence](odd/tasks/v4-005-go-foundation.md) for observed and pending checks.
- Prefer the standard library, composition, explicit dependency injection and small consumer-owned interfaces at real capability boundaries. Verify dependency license compatibility with MIT before adoption. Keep application/domain logic independent of engines and adapter selection internal pending public contract approval. No silent engine fallback, DI frameworks, dynamic plugin systems, speculative packages or unnecessary infrastructure.
- Design for a read-only plan, bounded shell-free subprocesses, validated paths, explicit trust boundaries, safe temporary files and atomic publication. No telemetry, analytics, tracking or implicit network use by default. Render offline when requirements are available locally; document network-dependent operations explicitly. The existing trusted-config assumption remains until separately approved hardening.

## Existing contracts
- No hardcoded machine paths, client data or consumer-specific structure. CLI must serve humans, CI and automation. Mandatory preflight before rendering. Validate schema before execution.
- schemas/skelepress-config.schema.json remains authoritative; version is mandatory and independent of toolkit VERSION. No defaults baseline to merge. Existing validator supports type, properties, required, additionalProperties, items, minItems, minLength, minimum, enum and anyOf; extend tests before changing keywords. Preserve safe YAML semantics and Python/Ruby equivalence while legacy remains.
- Legacy entrypoint bin/skelepress; renderer scripts/runtime/render-native.py; preflight and validate-config in scripts/runtime; schema_runtime used for configuration validation. Do not remove these while legacy tests need them. Legacy tests/run.sh sources tests/l1 area files; register new test functions. Preserve two-consumer-repository acceptance and documented migration.
- English code, comments, commits, docs and ODD notes; localized product messages in i18n/locales with matching placeholders. No hardcoded user-facing prose. Machine identifiers and JSON keys are not translated. Preserve historical changelog.

## Work protocol
Read [contributor guidance](CONTRIBUTING.md), [legacy architecture](docs/dev/architecture.md), the [internal migration plan](odd/migration/README.md) and [ODD index](odd/v4-index.md). Track pending work in issues and evidence in PRs when authorized. Task notes are English technical summaries, not conversations, prompts, approval replies or transcripts. Never stage private data, local paths or `.atl` state. Before coding, identify contract impact and define compatibility and security tests in the owning slice. Use red/green evidence for behavior and the docs gate for documentation. Keep PRs small, use sibling worktrees, and distinguish observed evidence from planned work. Do not mark a task complete without its acceptance evidence.

## Sources of truth

- Current implementation and historical decisions: [legacy architecture](docs/dev/architecture.md). Target and accepted decisions: [internal migration plan](odd/migration/README.md). The prototype is not a release.
- User guides stay under `docs/user/`; internal planning stays under `odd/`, outside the public docs and its shared sidebar/PDF order. [Release history](CHANGELOG.md) is not part of the migration plan.
- [Security policy](.github/SECURITY.md) and the [migration threat model](odd/migration/security-model.md) distinguish current trust assumptions from desired safeguards. The [release isolation task](odd/tasks/v4-036-release-channel-isolation.md) blocks experimental tagging or publication; no readiness decision grants delivery authority.
