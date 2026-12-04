# V4-004 — Go spike

Status: Complete

## Objective

Investigate whether the approved Go toolchain and target combinations are available and usable for the experimental foundation; do not reopen toolchain policy or advance the supplied module and CI here.

## Scope and dependencies

Depends on V4-001. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Against [ADR 005](../migration/adr/005.md), record official Go `1.27.4` and verified Node 24 setup action availability, candidate runner availability, and any bootstrap limitations. Do not substitute another Go version or an unverified action.
- Record the exact toolchain and platform of native and cross-build feasibility probes separately. Missing runner evidence is a gap, not release parity.

## Observed evidence

On 2026-12-04, the official [Go release history](https://go.dev/doc/devel/release) and [download manifest](https://go.dev/dl/?mode=json) listed Go `1.27.4` as the current 1.27 security patch. Official archives and the [Actions toolcache manifest](https://github.com/actions/go-versions/blob/main/versions-manifest.json) listed all six targets. The installed `GOTOOLCHAIN=local go version` reported `go1.27.4 darwin/arm64`.

| Upstream release | Full verified commit |
| --- | --- |
| [checkout v7.0.1](https://github.com/actions/checkout/releases/tag/v7.0.1) | `3d3c42e5aac5ba805825da76410c181273ba90b1` |
| [setup-go v7.1.0](https://github.com/actions/setup-go/releases/tag/v7.1.0) | `d8cbb8045d7f43706b9177cceb36c1f91a6644d5` |

Upstream tag refs matched these commits, GitHub's commit API reported verified signatures, and both `action.yml` files declare Node 24. Upstream documents the Actions Runner minimum as v2.327.1 for Node 24. The [hosted runner images](https://github.com/actions/runner-images#available-images) list `ubuntu-latest` and `windows-latest` as AMD64 and `macos-15` as ARM64. That verifies published runner compatibility, not a hosted run or runner capacity. Local executable and six-build results are recorded in [V4-005](v4-005-go-foundation.md).

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
