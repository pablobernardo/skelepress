# Dependency inventory

| Capability | Existing implementation | 4.0 direction | Later 4.x |
| --- | --- | --- | --- |
| CLI, updater | Bash, curl, checksum tools | Go | Go |
| YAML, validation | Python/PyYAML, Ruby | Go; library decision deferred | — |
| Render, bookkit | Python | Go | Go |
| Document conversion | Pandoc, Lua filters | External adapter | Document model and writers spikes |
| PDF | XeLaTeX and other configured TeX engines | External adapter | Retain initially |
| Diagrams | mmdc, Node, Puppeteer, Chromium | External adapter | Native Mermaid spike |
| HTML WebP | cwebp (opt-in) | External adapter | Native codec spike |
| Test tooling | Bash, Python, Poppler, browser, EPUBCheck | Development only | Evaluate separately |

This is a preliminary source inventory, not installed-tool evidence. Verify bootstrap, schemas, templates, transitive dependencies, and OS availability in the [dependency audit](../tasks/v4-003-dependency-audit.md). The existing cwebp path encodes PNG losslessly and JPEG at lossy quality 85; only smaller copies are kept. Mermaid compatibility includes background and failure behavior.

No candidate library is selected here. Before adoption, review direct and transitive licenses for compatibility with the project's MIT license, plus maintenance, known vulnerabilities, CGO, offline behavior, and measured size. See [ADR 005](adr/005.md) for toolchain and dependency policy.
