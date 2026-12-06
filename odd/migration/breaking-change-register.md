# Breaking-change register

**Approved for 4.0: rejected-argument diagnostic representation only.** Proposed changes are not exceptions to the [compatibility contract](compatibility-contract.md).

Use this register as the single index for individually approved breaking changes. Each entry must record:

- The decision and rationale, why preserving the contract was not viable, and the approval reference.
- The affected contracts, old and new behavior, and consumer impact.
- Migration instructions, updated examples, the changelog entry, and toolkit and configuration contract version impacts.
- Verification commands and results, including compatibility and security coverage where relevant.

## Native YAML structural policy (internal only)

- **Decision:** Maintainer-approved for the internal V4-007 A parser only. Reject ambiguous mappings, aliases, semantic merges, unsupported tags, invalid UTF-8, additional documents, and inputs above the recorded byte, depth, or node limits. Report only a safe category and source position. Bounded deterministic input and redacted diagnostics take precedence over backend-dependent acceptance.
- **Impact:** Some legacy inputs can be accepted or interpreted differently by PyYAML or Psych. The current CLI, schema version, and legacy runtime are unchanged. Before exposing this policy publicly, verify the differential impact, obtain public-contract approval under [ADR 002](adr/002.md), determine toolkit and contract version impacts, and include migration guidance, updated examples, and a changelog entry. Expected migration for affected inputs is to use one UTF-8 mapping, write values explicitly instead of using aliases or merges, and remove duplicate or non-string keys.
- **Evidence:** [V4-007 A](../tasks/v4-007-native-configuration.md#slice-a--bounded-yaml-syntax) and `go test -count=1 ./internal/config` cover the internal behavior, not public parity.

## Rejected argument diagnostics

- **Decision and rationale:** Maintainer-approved V4-006 correction R1-001 for toolkit 4.0. Shell-dependent replacement, line breaks and terminal controls are unsafe in reported argument values: they can alter the apparent message or terminal state. This approval does not cover changes to other wording, parsing or CLI contracts.
- **Affected contract:** The pinned 3.x Bash CLI can rewrite `&` to a placeholder and display embedded controls literally. Native top-level unknown-command and `info` unknown-argument diagnostics insert printable argument text, including spaces, `&`, and interpolation-like syntax, as data. Unsafe controls use visible escapes; for example, an embedded newline displays as `\n`, carriage return as `\r` and escape as `\x1b`. Invalid UTF-8 bytes use `\xNN`. Existing trailing LF omission, message wording, exit 1 and stdout-only routing are preserved. Legacy runtime behavior is unchanged.
- **Migration:** Invocation syntax and argument bytes are unchanged. Consumers that compare raw diagnostic values should expect the new display representation; do not treat diagnostic text as a reversible encoding of argv. Exit and stream checks can remain unchanged. V4-008 must preserve safe value rendering when locale selection is introduced. This is a toolkit 4.0 change, not a configuration-contract version change. User-facing migration examples and the changelog entry remain delivery work for 4.0, not publication authorization.
- **Verification:** `go test -count=1 -run '^TestRejectedArgumentDisplay$' ./internal/cli` pins exact ordinary and escaped diagnostics on both routes. The [CLI-01 differential commands](compatibility-contract.md#native-prototype--initial-cli-01-slice) compare control and interpolation cases against pinned Bash versions with exact streams and status; the [V4-006 task record](../tasks/v4-006-native-cli.md) records the observed results and rejection isolation evidence.
