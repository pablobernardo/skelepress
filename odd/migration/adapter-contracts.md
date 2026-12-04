# Capability boundaries

The CLI calls application use cases, which call capability ports. Wire concrete implementations in the composition root through explicit dependency injection. Keep application and domain logic independent of engines, subprocesses, OS details, and vendor-specific flags. Define small consumer-owned interfaces at real call sites, not in anticipation of future engines.

Start with a render-job boundary around Pandoc; its integrated PDF invocation is not a separate typesetter. Extract a typesetter boundary when a native writer requires it. Introduce diagram and image ports when actual call sites can move without double-processing Lua filters.

| Capability | Initial adapter | Future (deferred) |
| --- | --- | --- |
| Render job (PDF/HTML/EPUB) | Pandoc | Native writers |
| Diagram | Mermaid CLI | Native renderer |
| Image encoding | cwebp | Native codec |
| Typesetting | TeX via Pandoc initially | Direct TeX |
| Process execution | Go standard library | Controlled runner |
| Release source | GitHub | Same |

Require context cancellation, explicit inputs and outputs, typed failures, and explicit capability discovery. Never construct shell command strings or silently fall back to another adapter. Selection stays internal pending public contract approval. Remove an external adapter only after demonstrated native parity, migration notes, and explicit cutover approval. See [ADR 003](adr/003.md).
