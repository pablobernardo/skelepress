# Engineering principles

- Keep Skelepress MIT-licensed. Review direct and transitive dependency license compatibility before adoption. Prefer the standard library, small cohesive packages, and explicit errors.
- Deliver a standalone, local-first CLI driven by declarative configuration. Rendering must work offline with its local requirements installed. Do not track users by default; document which operations use the network, why, and how they are requested.
- Apply Clean Architecture pragmatically: use composition and explicit dependency injection to keep application and domain code separate from engines. Build interfaces from actual consumer needs. Do not add frameworks, dynamic plugins, services, unnecessary infrastructure, packages, or stubs. Keep adapter selection internal pending contract approval, with no silent fallback.
- Plan deterministically and read-only; bound execution and fail visibly. Internationalize product prose through the existing JSON catalogs. Define compatibility and security tests with each slice. Preserve capabilities and put any approved break in the [breaking-change register](breaking-change-register.md).
- Record exact observations separately from plans in the relevant [ODD task](../v4-index.md) and PR. A cross-build is not native execution; a build is not parity; generated output is not editorial or visual equivalence; unit tests are not release acceptance. Do not mark a task complete without evidence for its acceptance criteria.

See [testing](testing-strategy.md) and the [security model](security-model.md). These principles do not authorize Git delivery, installation, or scope expansion.
