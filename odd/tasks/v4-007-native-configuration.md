# V4-007 — Native configuration

Status: Open; slice A is internal only.

## Objective

Port safe YAML decoding and validation against the existing authoritative JSON Schema. Evaluate YAML/parser and schema-validator library choices, compatibility, license and failure behavior before adoption.

## Scope and dependencies

Depends on V4-002, V4-003, V4-005. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Compare valid and invalid configurations through the slice: required version, unknown properties, scalar types, `anyOf`, and the other currently supported keywords. Preserve independent schema versioning and Python/Ruby parity where the reference supports both; add no defaults layer.
- Exercise unsafe tags, aliases and expansion limits, duplicate-key behavior, malformed YAML, and path diagnostics. Verify rejected configurations cannot proceed to execution or create outputs. Route any intentional incompatibility through [the register](../migration/breaking-change-register.md).

## Slice A — bounded YAML syntax

- The parser takes bytes and returns a YAML mapping tree, not Go configuration values. It accepts a single UTF-8 document with an optional BOM and inert anchors. It rejects duplicate or non-string keys, aliases, semantic merge keys, and unsupported tags. Quoted `"<<"` is an ordinary string key. Scalar spelling, tag, and style remain available for later conversion.
- The 1 MiB cap includes any BOM and is checked before invoking YAML. The upstream scanner caps its block-indent stack and flow nesting independently at 64; it does not expose a combined pre-composition counter. The walk caps combined collection depth at 64 (root mapping = 1) and accepts at most 50,000 nodes, including the document wrapper, keys, values and sequence entries. The node ceiling is checked after composition. Alias references are disabled during composition, without external sources.
- Rejections return no tree and include only a stable category and, when available, a one-based position. No parser text, key, value, or wrapped cause is returned. These controls are not filesystem policy, sandboxing, or a complete resource-exhaustion guarantee.
- The [breaking-change register](../migration/breaking-change-register.md#native-yaml-structural-policy-internal-only) records the approved internal policy and the public exposure gate. Schema validation, scalar conversion, defaults, paths and CLI integration are not part of this slice.

### Dependency record

- [go-yaml v4.0.0](https://github.com/yaml/go-yaml/releases/tag/v4.0.0), module `go.yaml.in/yaml/v4`, uses the built-in Go parser and has no module dependencies. The release tag peels to `f2f9563503f11b7a60da0c532175dcc693ce8d5a`; both entries in `go.sum` match the Go checksum database.
- For redistribution, include upstream [Apache-2.0 LICENSE](https://github.com/yaml/go-yaml/blob/v4.0.0/LICENSE), [NOTICE](https://github.com/yaml/go-yaml/blob/v4.0.0/NOTICE), and [MIT terms](https://opensource.org/license/mit) for the NOTICE-listed libyaml-derived files (Copyright 2006–2010 Kirill Simonov). Retain applicable Canonical Ltd and go-yaml contributor attributions and mark any distributed modifications as required. Skelepress remains MIT-licensed. This slice does not link the parser into a public command or redistribute it.

### Local verification

- On Go 1.27.4 / macOS ARM64, the parser tests failed against the non-implementing stub (exit 1) and passed against the implementation (exit 0). The full Go unit suite, race run, vet, formatting/whitespace, docs check, `go mod verify`, and `go mod tidy -diff` passed.
- CGO-disabled `go build -mod=readonly ./...` passed for Linux, macOS, and Windows on AMD64 and ARM64. Only the macOS ARM64 host executed tests; the other targets have compilation evidence only.

## Slice B.1 — nested sequence tag coverage

- Committed-range R3-001 is covered by a nested custom-tagged sequence test: no tree, exactly `unsupported_tag at 2:10`, and no wrapped upstream error. The case passed on its first run against the unchanged parser; the focused parser and Go unit suites passed on Go 1.27.4.
- Workspace R3-001 remains open. In go-yaml v4.0.0, standard `!!str` and verbatim local `!<!!str>` compose to the same shortened tag. No supported provenance-preserving remedy was found in the focused upstream assessment. This does not block independent internal implicit-scalar work, but complete tag-policy enforcement must be verified before public CLI exposure or production configuration consumption.

## Slice B.2 — implicit scalar conversion

- T1: Convert structurally validated, untagged YAML trees into JSON-compatible values. Keep decoded strings and keys, preserve integer versus float tokens, bound exact numeric work, and return no partial result or configuration content on rejection. Defer explicit tags and bare `!` at the conversion boundary.
- T2: Record approved legacy divergences and verification. Keep the candidate internal, uncommitted, and combined with B.1; follow the expanded candidate's review assessment. Workspace R3-001 remains a public and production gate.
- The [compatibility register](../migration/breaking-change-register.md#native-implicit-scalar-policy-internal-only) records the approved text interpretations, rejection of unquoted sexagesimal, fractional underscores, and date/timestamp forms recognized by either legacy reader, and backend evidence limits. The five added fractional-underscore rejection cases failed before the change and passed afterward.
- Numeric limits are 256 decoded bytes, 128 canonical integer digits or written mantissa digits, and absolute exponent 1,000. Signs, radix prefixes, separators and exponent syntax count toward bytes; only mantissa digits count toward mantissa length. Integer conversion is bounded and exact; floats preserve a decimal marker without binary floating point or expansion.
- On macOS ARM64 / Go 1.27.4, the focused conversion tests failed against a non-implementing stub (exit 1) and passed with the converter (exit 0). The focused configuration package, uncached unit and race suites, and Go vet passed. CGO-disabled builds passed for Linux, macOS and Windows on AMD64 and ARM64; only the macOS ARM64 host executed tests.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
