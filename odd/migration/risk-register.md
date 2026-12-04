# Risk register

| Risk | Mitigation / gate |
| --- | --- |
| Legacy contract drift | Fixed SHA, slice-owned differential tests, and approved exceptions in the [breaking-change register](breaking-change-register.md) |
| Pandoc integrated filters bypass ports | Keep the render-job boundary until responsibility moves to a real consumer |
| Windows toolchain or locking | Native CI and real acceptance; no cross-build-only claims |
| TeX or Lua executes trusted code | Explicit trust model, no sandbox claims, shell escape policy |
| Native Mermaid incomplete | Deferred corpus spike, no silent fallback |
| WebP quality regression | Lossless PNG and lossy JPEG comparison |
| Updater channel crossover or release identity drift | Stable client, explicit tag, artifact identity, and rollback evidence at the [release barrier](release-strategy.md#release-and-pages-barrier) |
| Experimental Pages deployment | Prove isolation of push and manual paths before experimental publication |
| Documentation drift | Internal planning outside the public tree; retain public coverage and web/PDF reading order |
| CI capacity | Record missing evidence; do not waive release gates |
