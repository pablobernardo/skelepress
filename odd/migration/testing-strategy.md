# Testing strategy

Define compatibility and security checks with each slice, including negative cases. Add public fixtures and executable-path differential checks beside the capability they verify. Use isolated temporary output roots and a pinned [legacy reference](baseline.md). Preserve `make gate` and the L1/L2/L3 legacy tests. The [differential tests task](../tasks/v4-018-differential-tests.md) assembles cross-format evidence; it does not own all slice tests.

Plan Go unit tests, vet, formatting checks, and native OS smoke checks; add fuzzing for parsers and race tests where concurrency exists. Native Windows acceptance must cover paths, drive letters, UNC policy, Unicode, subprocess cancellation, file locks, and install/update. Stable release requires real PDF, EPUB, and HTML acceptance on supported macOS, Linux, and Windows targets and two distinct consumer layouts. Follow the [compatibility contract](compatibility-contract.md) for output comparisons.

Record the commit, tool versions, OS/architecture, exact commands, exit codes, artifacts, and editorial/visual review; never upload private documents. Distinguish:

- **Cross-build**: a target binary compiled. This is not native execution.
- **Native execution**: a binary ran on the target. A build or smoke run is not parity.
- **Differential and editorial review**: compare the baseline and candidate contracts and format output; normalize only known volatile fields. Generating an artifact does not establish editorial or visual equivalence.
- **Release acceptance**: real toolchains and formats, install/update, channel isolation, and rollback under the [release gates](release-strategy.md). Passing unit tests does not establish release acceptance.

Record observations separately from planned or missing evidence. No task is complete until its criteria are met; this strategy reports no new gate result.
