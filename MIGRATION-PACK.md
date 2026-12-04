# Skelepress 4.x migration overlay

**Revision 3 — V4-004/V4-005 foundation correction.** Apply only to a clean `4.x-dev` checkout at source baseline `8e391a106e10cc1d1bb5c94b27fef57f7f960129` (`VERSION` remains `3.12.0`). Before applying, check `git branch --show-current`, `git rev-parse HEAD`, and `git status --porcelain`. Stop on mismatch. Inspect the pack and manifest before overwriting files. This is not a release, installer, or authorization to mutate Git or install dependencies.

## Revision history

| Revision | Scope |
| --- | --- |
| 1 — original starter pack | Added the Go foundation and migration guidance, with internal notes under `docs/dev/migration/`. Its manifest SHA-256 is recorded in the corrected manifest. |
| 2 — governance correction | Moves migration notes to [`odd/migration/`](odd/migration/README.md), outside the public docs and its shared sidebar/PDF order. Reconciles branch, security and release guidance, decisions, and the [ODD graph](odd/v4-index.md). Kept the original Go settings and legacy behavior. |
| 3 — foundation correction | Pins Go 1.27.4 in the module and dedicated PR workflow, verifies Node 24 action pins and records local native and cross-build evidence. Go source, legacy behavior, and release and Pages workflows remain unchanged. The manifest identifies revision 2 by SHA-256 and preserves the original pack identity and withdrawn paths. |

Revision 3 is a complete overlay relative to the same Git baseline, not an incremental patch. The paths withdrawn after revision 1 are not deletions relative to the Git baseline. Applying the overlay from a clean baseline avoids leaving superseded planning files in the tree. Never delete unrelated local work.

## Verification

- Compare every manifest `sha256` with the exact file bytes. `replace` means the path exists at the fixed baseline; `add` means it does not. The manifest excludes itself from hashing. Check that the actual worktree delta is exactly the manifest-listed paths plus the manifest and that no withdrawn path remains.
- Run the legacy `make gate` in an isolated Git checkout with the overlay. It verifies documentation coverage and sidebar/PDF agreement as well as legacy behavior. See [V4-001](odd/tasks/v4-001-migration-governance.md) for what was actually observed.
- The executable prototype only reports identity (`version` and `info --json`, plus version aliases). The [foundation task](odd/tasks/v4-005-go-foundation.md) records the verified Go `1.27.4` and action pins, the local native and build evidence, and which hosted checks have not run.
- [Release-channel isolation](odd/tasks/v4-036-release-channel-isolation.md) blocks experimental tags and publication. The existing legacy workflow must not be used for 4.x.
