# Migration strategy

Keep one repository: `main` remains the stable line until explicit 4.0.0 cutover approval, the existing `3.x` branch is for long-term maintenance (critical security, data integrity, and blocking compatibility fixes only), and `4.x-dev` is for integration. Port applicable fixes deliberately. Work in sibling worktrees and keep stable releases and Pages unchanged during migration.

Build Go at the repository root, targeting macOS, Linux, and Windows. Keep the legacy entrypoint, runtime, and tests as the production reference until cutover. Use a fixed [reference checkout](baseline.md) and compare outputs in separate temporary roots. No new product features before parity.

4.0.0 requires a complete Go runtime and validated interchangeable adapters; it does not require replacing Pandoc, TeX, Mermaid, or cwebp. [V4-019](../tasks/v4-019-runtime-interpreter-independence.md) proves runtime interpreter independence and retains the legacy source and tests as the reference. Source removal requires a separately approved cutover. Add native implementations progressively in later 4.x; remove a replaced external adapter only after demonstrated parity and explicit cutover approval. See [release gates](release-strategy.md) and the [ODD task index](../v4-index.md).
