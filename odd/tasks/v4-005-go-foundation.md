# V4-005 — Go foundation

Status: Local verified; hosted pending

## Objective

Review and align the root Go module and experimental foundation CI with [ADR 005](../migration/adr/005.md); keep the legacy runtime authoritative.

## Scope and dependencies

Depends on V4-004. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Set the module minimum and exact CI toolchain to Go `1.27.4`; verify the installed version, use `GOTOOLCHAIN=local`, and default production builds to `CGO_ENABLED=0`. Confirm that a toolchain mismatch fails without downloading a newer one. Keep the standard-library preference; proposed exceptions and toolchain upgrades need explicit decisions, with dedicated validated Go security-patch PRs.
- Replace the existing `actions/setup-go` pin with the full verified commit SHA of an upstream Node 24 release of `actions/setup-go`. Record its release-to-SHA mapping and runtime metadata; fail rather than using a floating tag, unverified SHA, or older runtime.
- Record each cross-build separately: `darwin/amd64`, `darwin/arm64`, `linux/amd64`, `linux/arm64`, `windows/amd64`, and `windows/arm64`. Separately record real runner OS/architecture, formatting/vet/tests, and `version` and `info --json` native smoke. Cross-builds, smoke, and real release acceptance are different evidence.
- Record platform evidence gaps; defer product minimum OS versions to V4-021 native validation. The foundation gate does not establish functional parity or publishing acceptance.

## Observed local results

On macOS ARM64 with the installed Go `1.27.4` (`GOTOOLCHAIN=local`), formatting (`gofmt -l cmd internal`), `go vet ./...`, all four existing tests (`go test -count=1 -v ./...`), and the local `CGO_ENABLED=1 go test -race -count=1 ./...` passed. `go list -m all` showed only the main module. A disposable module requiring a newer Go returned exit 1 with `GOTOOLCHAIN=local`, without falling back to an automatic install. The built native executable returned `4.0.0-dev`, `foundation` identity on `darwin/arm64`, and exit 2 with empty stdout/stderr for `render`.

All six targets built successfully with `CGO_ENABLED=0`: `linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`, `windows/amd64`, and `windows/arm64`. `go version -m` confirmed the target and CGO settings for each artifact. Only `darwin/arm64` was executed. Workflow assertions, strict YAML lint, ShellCheck and PowerShell parsing passed; the independent verifier found no scope or trigger blocker. No hosted job ran.

## Hosted CI plan

The [foundation workflow](../../.github/workflows/go-foundation.yml) runs only for PRs targeting `4.x-dev`, with no push or manual dispatch trigger. Ordinary opened, reopened and synchronized PRs get one Linux AMD64 job: formatting, vet, unit tests, race (the only CI step enabling CGO), six cross-builds and a native Linux executable smoke check. For first foundation acceptance or relevant platform and release evidence, a maintainer can apply the existing `github_actions` label to a non-draft PR to request macOS ARM64 and Windows AMD64 native tests and executable smoke checks. Adding the label does not rerun Linux; unrelated label changes schedule no runner. Job concurrency cancels superseded checks per PR and runner.

Estimated, not measured: one routine runner job (roughly 2–5 runner-minutes) or three jobs when native evidence is requested (roughly 6–15 runner-minutes total). Allow for setup and queue variability. Hosted Linux tests/race/smoke and native macOS/Windows checks remain pending authorization and execution. Other native architectures, real publishing toolchains, and install/update acceptance remain separate. A branch-only push does not match the legacy `v*` tag or `main` Pages push filters. [V4-036](v4-036-release-channel-isolation.md) still blocks experimental tags and publication; manual legacy release and Pages entry points are unchanged.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
