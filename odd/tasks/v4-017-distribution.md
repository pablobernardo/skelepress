# V4-017 — Distribution

Status: Proposed

## Objective

Assemble unpublished platform packages. Evaluate Windows installation mechanics with V4-016 and signing/provenance options subject to V4-036; do not treat checksums as signatures or authorize publishing.

## Scope and dependencies

Depends on V4-005. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

The distribution layout follows [ADR 007](../migration/adr/007.md) for future opt-in managed installs. Qualify versioned placement, launcher ownership and platform behavior there without changing package bytes, the released defaults, or the payload inspection and qualification boundaries below.

## Acceptance and evidence

- Record repeat-build evidence, intended asset layout, package identity by channel/version/OS/architecture, archive safety and checksums for six target combinations. Check that build output is from the declared ref, independent of local untracked files.
- Exercise local installation, clean paths and permissions, Unicode paths, and incorrect platform/version or tampered archives. Capture native Windows installation and hand artifacts to acceptance rather than claiming release readiness from packaging alone.

## Payload inspection and installation qualification

- V4-017 owns package-byte identity and, separately, future managed-install qualification. The internal inspector accepts an independent SHA-256 and one gzip member containing regular files and directories in the release packager's short-name tar layout. It returns the digest, UTF-8 `VERSION` with legacy newline/whitespace handling, and emoji-helper membership only after validating the complete stream. Unsupported or ambiguous input yields an error and no identity. A successful `false` means known absence.
- Names use portable ASCII letters, digits, dot, underscore and hyphen, without dot components, trailing dots, reserved device names or case aliases. Extended names, links and special records are outside this bounded profile. Limits are 2 MiB compressed, 4 MiB expanded (including headers and padding), 512 KiB per member and 512 entries. The baseline unpublished package uses 150,916 compressed bytes, 737,280 expanded bytes, 73 entries and at most 55,573 bytes per member. These caps provide growth room while bounding parsing even for unrelated members.
- V4-036 owns binding release/channel, declared ref, platform and binary identity to an authorized build. A digest match identifies bytes; it does not authenticate their publisher or prove that a directory is local, immutable or contains those bytes.
- A future issuer must bind a controlled physical installation or development snapshot to that payload for an enforceable lifetime. V4-016 owns replacement, rollback and qualification invalidation. The inspector issues no `QualifiedToolkit`; these ownership boundaries do not change task dependencies.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
