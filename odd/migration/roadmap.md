# Roadmap

Use the [V4 index](../v4-index.md) for task status and dependencies. Choose work
by the next usable outcome, not by task number. One increment may span several
PRs. Each should deliver a result that can be verified, reviewed and integrated
independently, with its tests and documentation. Splitting work does not change
review obligations.

## Editorial priorities

Advanced PDF comes first. The numbered sections below are outcomes, not
claims of availability. After [development retirement](adr/009.md), resume
editorial increments without waiting for all tooling consolidation.

- Extend physical dimensions, margins, binding, pocket formats, front and
  back covers, automatic composition, navigation, contents, indexes and
  numbering. Keep safe regeneration distinct from first publication.
- Separate reusable declarative styles, fonts and text sizes from LaTeX
  templates. Support custom templates, Mermaid and emoji as verified outcomes.
- Retain EPUB, HTML with the advanced interactive reader, Bookkit and
  editorial collections. Replace the functionality of `tools/skelebook`.
  Prove both volumes of a real series without publisher-specific code or data.
- Progressively qualify platforms, installation, updates and distribution.
  Evaluate SkeleSign alongside the future SkeleUpdate assessment; neither is
  adopted here. Skelepress Studio remains a separate future initiative.

## Consolidation

T5 consolidates residual tests, developer tools, Make targets and CI; advances
native delivery; and reviews obsolete guidance, sample projects, unused
translations and fixtures. Prefer one Markdown source for the site and PDF
manual. Active security and delivery blockers cannot wait for this cleanup.

## 1. Everyday editorial use

An editor can run `skelepress render` from a compatible local project, or select
a file with `--config proyecto.yaml` or `-c proyecto.yaml`. See the [first publication contract](compatibility-contract.md#first-pdf-publication)
for the supported subset.

Demonstrate the workflow on macOS ARM64 with two real project layouts, including
an illustrated book. With prerequisites available locally, the editor needs no
Go toolchain, qualification script, manual runtime setup or network access.
Validate the configuration and run mandatory preflight before rendering. Report
missing requirements without installing anything. Verify the PDF and consolidated
Markdown, regenerate only recognized publications and preserve previous output
on failure. Internal qualification alone does not meet this goal.

## 2. First experimental distribution

An opted-in user can obtain a verified build for a qualified target and return
to a working installation without changing stable 3.x, its discovery endpoints
or Pages. Prove artifact identity, installation ownership, activation and
rollback under [ADR 007](adr/007.md) and [ADR 008](adr/008.md).
Verify [channel isolation](../tasks/v4-036-release-channel-isolation.md) before
any experimental tag or publication. A local compatibility model is not proof
of live isolation.

Evaluate SkeleUpdate before implementing equivalent installation or update
mechanisms. Check what it actually supports against the toolchain, dependency
policy and ownership requirements. This is not a dependency decision. Local
rendering must not require SkeleFoo, SkeleUpdate or SkeleHub to be installed.

## 3. Beta.1

Demonstrate the complete Go command set without Bash, Python or Ruby at runtime.
Use validated adapters for the existing engines. Combine the differential
evidence collected with each increment across PDF, EPUB and HTML. The
[beta assessment](../tasks/v4-020-beta1-gate.md) also requires platform results,
reproducible packages, installation and update rollback, and verified isolation.

## 4. Stable 4.0.0

Prove real publishing across macOS, Linux and Windows on AMD64 and ARM64.
Cross-builds do not establish native acceptance. Verify compatibility and
approved exceptions, security, migration guidance, reproducible packaging
and rollback against the [release criteria](release-strategy.md). Readiness
does not authorize cutover, tagging or publication at any stage.

## 5. Later evolution

After separately approved stable cutover, consider replacing an external engine
only for a demonstrated benefit. A spike does not commit the project to a writer
or adapter. Require parity and explicit cutover approval before retiring an
existing adapter. [ADR 006](adr/006.md) defers native engine choices;
4.0.0 does not require replacing the existing engines. Use [targeted measurements](../tasks/v4-034-performance-benchmarks.md)
at any stage when a concrete performance question warrants them.
