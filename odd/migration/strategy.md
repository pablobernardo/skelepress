# Migration strategy

Keep one repository: `main` remains the stable line until explicit 4.0.0 cutover approval, the existing `3.x` branch is for long-term maintenance (critical security, data integrity, and blocking compatibility fixes only), and `4.x-dev` is for integration. Port applicable fixes deliberately. Work in sibling worktrees and keep stable releases and Pages unchanged during migration.

Build Go at the repository root for macOS, Linux and Windows. Under
[ADR 009](adr/009.md), advance by verified guarantees rather than waiting
for complete parity before editorial work. Keep the application until explicit
T4 approval. Preserve the [fixed reference](baseline.md) independently and
compare outputs in separate temporary roots.

4.0.0 requires a complete Go runtime and validated interchangeable adapters; it does not require replacing Pandoc, TeX, Mermaid, or cwebp. [V4-019](../tasks/v4-019-runtime-interpreter-independence.md) must still prove installed runtime independence. Its retention rule applies until T4; after that, use pinned historical source and tests. Add native implementations progressively in later 4.x; remove a replaced external adapter only after demonstrated parity and explicit cutover approval. See [release gates](release-strategy.md) and the [ODD task index](../v4-index.md).
