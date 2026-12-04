# Capability boundaries

The CLI calls application use cases, which call capability ports. Wire concrete implementations in the composition root through explicit dependency injection. Keep application and domain logic independent of engines, subprocesses, OS details, and vendor-specific flags. Define small consumer-owned interfaces at real call sites, not in anticipation of future engines.

Start with a render-job boundary around Pandoc: keep format-specific dependency discovery, ordered template/filter/resource arguments and output checks with the job. Pandoc's integrated PDF invocation is not a separate typesetter. Split it only when a native writer makes TeX a direct caller. Today diagram generation is inside the Mermaid Lua filter; WebP conversion is a separate application step before Pandoc, with Lua rewriting its mapping. Move those call sites only when the original path can be disabled or bypassed without double-processing. Treat emoji/cache preparation as resource work with an explicit network policy, not a speculative engine API.

| Capability | Initial adapter | Future (deferred) |
| --- | --- | --- |
| Render job (PDF/HTML/EPUB) | Pandoc | Native writers |
| Diagram | Mermaid CLI | Native renderer |
| Image encoding | cwebp | Native codec |
| Typesetting | TeX via Pandoc initially | Direct TeX |
| Process execution | Go standard library | Controlled runner |
| Release source | GitHub release metadata and artifact bytes | Same; own verification and installation separately |

Configuration/locale, planning and Bookkit are application responsibilities, not publishing adapters. The [observed graph](dependency-inventory.md) justifies these boundaries; no Go interface or public selector is specified here.

Require context cancellation, explicit inputs and outputs, typed failures, and explicit capability discovery. Never construct shell command strings or silently fall back to another adapter. Selection stays internal pending public contract approval. Remove an external adapter only after demonstrated native parity, migration notes, and explicit cutover approval. See [ADR 003](adr/003.md).
