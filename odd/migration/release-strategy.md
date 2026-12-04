# Release strategy and gates

The supplied foundation is experimental, not a release. Keep `VERSION` unchanged until authorized release preparation; the prototype identity is separate from the published 3.x tag and from the [fixed source baseline](baseline.md).

- [Beta.1 gate](../tasks/v4-020-beta1-gate.md): all runtime commands in Go, no Bash/Python/Ruby runtime dependency, existing engines behind validated capability adapters, differential tests, installation/update isolation, and platform evidence. A beta readiness result does not authorize publication.
- [Stable hardening](../tasks/v4-021-stable-hardening.md) and [4.0.0 readiness](../tasks/v4-022-stable-release-readiness.md): complete Go runtime, validated interchangeable adapters, approved compatibility exceptions, security review, real PDF/EPUB/HTML acceptance on macOS, Linux, and Windows, reproducible packaging evidence, documentation, and rollback. Native engine replacement is not required for 4.0.0. Readiness is evidence for a separate cutover/publication decision, not a release action.

## Release and Pages barrier

[V4-036 — Release channel isolation](../tasks/v4-036-release-channel-isolation.md) is a high-priority blocker before any experimental 4.x tag or publication. Stable 3.x install and update clients must never discover or install a 4.x experiment automatically, be silently downgraded, or switch channels. Verify stable default selection and explicit-tag behavior, distinguish artifacts by channel, version, OS, and architecture, and require the selected tag, checked-out ref, declared version, and artifact identity to agree. Exercise failure and rollback before opening a channel.

The [legacy release workflow](../../.github/workflows/release.yml) accepts `v*` tags and manual dispatch with a tag input. A tag input is not proof that the checkout targets that tag. Do not use this workflow for 4.x or assume prerelease labeling alone protects stable clients. Foundation CI is not a publication path.

Keep stable Pages unchanged. The [Pages workflow](../../.github/workflows/docs.yml) is triggered by documentation changes on `main` and also supports manual dispatch; the branch filter on pushes does not prove that a manual dispatch from an experimental ref cannot deploy. The isolation task must account for both paths and identify any required stable-branch or repository-settings changes for separate approval. This record neither changes nor authorizes workflows, tags, dispatch, repository settings, or publication.
