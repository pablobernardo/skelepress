# Differential testing strategy

Use the [fixed legacy source and published archives](baseline.md) as separate oracles. Add only the focused public-interface comparison required by each implementing slice; keep `make gate` and the L1/L2/L3 suites until the [T4 control mapping](adr/009.md#required-evidence-before-retiring-controls) is approved and verified. For ordinary native tests prefer independent expectations with pinned provenance and negative controls; use the live procedure below for targeted historical qualification. [V4-018](../tasks/v4-018-differential-tests.md) aggregates the [fixture matrix](compatibility-contract.md#fixture-matrix), rather than introducing a second framework or taking ownership of every slice test.

## Minimal execution loop

1. **Pin two executables.** Record the exact legacy source commit or archive digest and candidate commit/binary. Use a disposable real Git checkout for commands that enumerate tracked files or package from `HEAD`. An archive is sufficient only for Git-independent operations such as the baseline help, identity and validation probes.
2. **Prepare the same input twice.** Copy the selected public fixture to independent writable roots. Set the same working-directory shape, locale and tool versions, with isolated HOME, config/cache, temp and output directories. Use deterministic dependency stubs and a local release API fixture where the test calls for them; never use a real consumer checkout or managed install.
3. **Run the public commands.** Capture argv, effective environment inputs (not secrets), exit status, stdout, stderr, output inventory, and whether relevant files or external actions changed. Set an appropriate timeout. Keep diagnostic bytes unmodified; normalize a separate comparison copy when a rule below permits it. Compare rejected cases as well as successes.
4. **Compare only what the fixture promises.** A version or path field can be candidate-dependent without being arbitrary. Check expected schema, relative meaning, type, cardinality and error placement before any allowed normalization. Use existing format checkers first; record artifact and visual evidence outside Git, not binary goldens in the repository.
5. **Record and route differences.** Label each rule as matched, different, or unverified. A missing tool, skipped platform or unavailable reader is unverified, not equivalent. Unapproved differences go to the owning slice. Never rebaseline away a behavior change.

A minimal slice can run each command twice and use `cmp` for streams, Python stdlib for JSON/XML/HTML structure, and the existing [conformance cases](../../tests/conformance/) for plans. Only add an adapter or harness when repeated real comparisons show that it is needed. The initial seven [probes](baseline.md#observed-cli-evidence) were bounded identity/validation checks, not a full differential or publication run.

## Comparison rules

| Class | Compare | Allow only |
| --- | --- | --- |
| **Exact contractual** | CLI grammar, flags/defaults, exit codes, stdout vs. stderr and newlines, locale and diagnostic fields, on-disk contract names, declared ordering and rejection side effects. For published bytes verify actual SHA-256 against the pinned artifact and checksum list. | Substitute the recorded sandbox prefixes only where a path is inherently different. Retain relative path semantics, meaningful whitespace, stream and status. Expected product version differences must be explicit, not filtered globally. |
| **Semantic** | JSON/schema and plan values by type and meaning: required keys, path resolution, chapter/argv/filter order and declared effects. For PDF compare text, page size/roles/order, links and fonts. For EPUB compare package metadata, manifest, spine, navigation and links, then EPUBCheck where available. For HTML compare DOM, links, resource embedding, theme, reader/browser and no-JS behavior. | JSON object serialization order, documented archive timestamps/order/compression, or volatile format metadata only when the fixture explicitly records why. Never mask array order, missing links/resources, meaningful IDs, document metadata, layout dimensions or wrong platform content. |
| **Visual/editorial** | Inspect PDF raster/pages, opening/parity/header roles and links; inspect EPUB in the applicable reader and HTML reader across intended viewport and theme states. Name pages/viewports, tool versions, criteria and reviewer observations. | Per-fixture, justified tolerances. The book-style checker’s paper-size tolerance is 0.01 pt for that check; it is not a general raster tolerance. Neither equal text nor successful rendering establishes visual acceptance. |
| **Approved breaking change** | A precise behavior delta with compatibility impact, migration guidance, updated tests/examples and changelog, and the version decisions required by policy. | Only an individually approved entry in the [breaking-change register](breaking-change-register.md); V4-002 grants none. |

Do not require raw PDF, EPUB or HTML file equality as a general migration rule. First inspect volatility with the same engines and fixture twice; document any exact field/path/metadata exclusion. Retain the raw artifacts or small structured extracts for manual review. Do not normalize a difference just because it is inconvenient.

## Evidence still needed

| Gap | Evidence owner |
| --- | --- |
| Two distinct public layouts across commands/formats and an actual two-consumer acceptance run | V4-012, V4-013, V4-015 and V4-018 |
| Both YAML backends under controlled versions; additional malformed YAML and platform path cases | V4-007, V4-009, V4-011, V4-014 |
| Native Windows drive/UNC policy, Unicode, subprocess cancellation, file locks and install/update; native platform coverage beyond bootstrap smoke | V4-009, V4-016/017, V4-021 |
| Real PDF/EPUB/HTML engine and reader/editorial acceptance, approved per-fixture visual criteria and minimum OS versions | V4-010, V4-013, V4-018, V4-021 |
| Published install/update, rollback and stable-client isolation with controlled policy fixtures | V4-016/017 and V4-036; no production action |

Record commit, tool versions, OS/architecture, commands, exact results, artifacts and visual inspection in the evidence belonging to the slice. Cross-build, native execution, differential comparison and release acceptance are separate claims. Passing any one does not prove the others. V4-036 remains mandatory before experimental tagging or publication.
