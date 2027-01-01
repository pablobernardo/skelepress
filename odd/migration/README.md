# Skelepress 4.x migration

This is internal planning, outside the public `docs/` tree. It does not change the public documentation coverage assertion or the shared web/PDF reading order.

The fixed [source baseline](baseline.md) is main commit `8e391a106e10cc1d1bb5c94b27fef57f7f960129` (`VERSION` is `3.12.0`). The 3.x release reference is tag `v3.12.0`, which points to a different commit. Neither establishes that the legacy gate passed on the source baseline.

- Direction: [strategy](strategy.md), [roadmap and pending decisions](roadmap.md), [ODD task index](../v4-index.md).
- Contracts: [compatibility](compatibility-contract.md), [breaking-change register](breaking-change-register.md), [capability boundaries](adapter-contracts.md), [dependency inventory](dependency-inventory.md).
- Evidence and delivery: [engineering principles](engineering-principles.md), [security model](security-model.md), [testing strategy](testing-strategy.md), [risk register](risk-register.md), [release gates](release-strategy.md).
- Decisions: [001 — Runtime and branch](adr/001.md), [002 — Compatibility](adr/002.md), [003 — Capability adapters](adr/003.md), [004 — Platforms and releases](adr/004.md), [005 — Go toolchain](adr/005.md), [006 — Native engines (deferred)](adr/006.md), [007 — Opt-in filesystem layout](adr/007.md), [008 — Experimental distribution boundary](adr/008.md), and [009 — Development cutover](adr/009.md).

Use the [repository policy](../../AGENTS.md) for branch scope and the [existing architecture record](../../docs/dev/architecture.md) for legacy behavior and historical decisions. The supplied Go foundation is experimental; the legacy entrypoint and renderer remain the production reference until approved cutover.
