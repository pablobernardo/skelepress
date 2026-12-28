# V4-036 — Release channel isolation

Status: In progress, publication blocked. See [ADR 008](../migration/adr/008.md)
and [local evidence](v4-036-compatibility.md). No live isolation is proven.

Priority: High — blocks every experimental 4.x tag and any experimental publication.

## Objective

Prove that an experimental 4.x release cannot change what existing stable 3.x clients discover, install, or update to, or overwrite stable Pages. Keep publication on hold until the isolation evidence is verified and the maintainer separately authorizes a specific delivery operation. This task does not authorize even a test tag or dispatch on the production repository.

## Scope and dependencies

Depends on V4-001. This barrier can be designed and verified with controlled inputs independently of the 4.x runtime. Coordinate updater and package contracts with V4-016 and V4-017; V4-020 and V4-022 require the barrier for release readiness. See the [release strategy](../migration/release-strategy.md) and [security model](../migration/security-model.md).

Inspect both tag-push and manual dispatch paths. The current [release workflow](../../.github/workflows/release.yml) accepts `v*` tags and a dispatch tag input; the input alone does not bind checkout to the tag. The current [Pages workflow](../../.github/workflows/docs.yml) limits pushes to `main` but also allows manual dispatch. The stable [installer](../../scripts/delivery/install.sh) and [updater](../../bin/skelepress) consume GitHub release endpoints; prerelease labeling alone is not proof of client isolation.

## Acceptance and evidence

- Use local release API fixtures with actual legacy clients, including already-installed 3.x that cannot gain a new guard retroactively. With old and new stable releases and experimental releases present, prove default install, update and update checks see only the appropriate stable 3.x release; preserve normal 3.x updates. No implicit upgrade into 4.x, downgrade, or channel switch. Include a misclassified or unexpected latest response and show how the channel design keeps it away from unchanged clients, not just how a future client would reject it.
- Exercise existing explicit 3.x tag selection, including supported normalization of the leading `v`, and the separately documented experimental opt-in path if allowed. Exact supported tags select only the requested release. Unsupported, missing, malformed, or response-mismatched tags fail visibly with no fallback to latest, another tag, or another channel. Explicit selection must not silently change the installation's subsequent default channel.
- For both release triggers, require an allowed channel/tag, a checkout at the exact commit resolved from that tag, and agreement between that ref, the committed `VERSION`, and archive and binary identities (channel, version, OS, architecture). Verify asset names, metadata and checksums from the same authorized build; reject wrong refs, moving refs, dirty/untracked input, tampered assets, and cross-channel or platform substitutions before any release write or installation.
- Exercise failure and recovery in isolation: a checksum or post-install identity failure, interrupted replacement, or Windows file lock leaves or restores the previous runnable installation, version and channel. Record how to stop experimental delivery and recover from a misrouted release or Pages deployment without changing stable defaults; prove the recovery procedure with local fixtures or an isolated authorized environment, not production.
- Verify stable Pages still deploys only from the authorized stable source; experimental branches, tags, and manual dispatch cannot publish to, cancel, or replace its deployment. Any approved experimental preview must have independent destination, credentials, and deployment concurrency, with no production privileges.
- Record exact inputs, refs, commands, platforms, expected and observed results, and remaining gaps. Identify separately authorized changes that may be needed on current stable `main` (release/docs workflow guards or stable client compatibility fixes), on 4.x workflows, and in repository settings (tag and branch rulesets, Actions permissions, GitHub Pages source and `github-pages` environment deployment restrictions). Do not apply those changes under this task definition; distinguish work in code from externally configured controls. Stable-side fixes alone cannot protect already-installed 3.x clients.

## Stop conditions

Hold all experimental tagging and publication while protection is unverified, a workflow or repository-settings change is unapproved or unapplied, or rollback/Pages isolation is unproven. Do not tag, dispatch, publish, or modify repository settings here.
