# Migration security model

The [repository security policy](../../.github/SECURITY.md) documents the existing trusted-configuration boundary. It remains in force until a separately approved hardening change. Treat document content, paths, archives, and network responses as potentially hostile. Do not claim to sandbox arbitrary Lua, TeX, or external tools.

## Observed legacy boundaries

| Boundary | Observed behavior and limit |
| --- | --- |
| Executables and environment | Python commonly passes argv lists; the renderer inherits the environment and overlays planned `PANDOC_*` settings. PATH lookup may select a different executable; `runtime.required_commands` name checks are not executable authentication. The Pandoc path has no explicit timeout at the call site. The Mermaid Lua filter still calls an OS shell. Neither argv nor a bounded subprocess is isolation from filesystem, network or child processes. |
| Configuration, output and temp | Legacy render dispatch validates the configuration; it does not invoke the full `doctor` path. Execution includes separate targeted guards. Dry-run is distinct. Merged Markdown, caches and ordinary output can be written during rendering; staged HTML/CSS and generated Bookkit config use temporary files, but staging is not universal. Schema/path validation is not path containment, race protection or sandboxing. |
| Publishing formats and network | Trusted Lua/templates and raw TeX may read files or invoke capabilities exposed by their engines. No repository-wide sandbox or guaranteed TeX shell-escape enforcement was demonstrated. Emoji preparation can fetch on cache miss; embedded external resources may reach engines. A browser's own sandbox is not a Skelepress process boundary. |
| Setup and delivery | Bootstrap may invoke networked package managers with elevation; release install/update downloads assets, checks digests and extracts into temporary storage. Update keeps rollback state, but checksum verification is not signature/provenance or a portable archive-containment proof. Registry packages, scripts, runner images and rule feeds are also trust inputs. |
| CI scanners | The [security workflow](../../.github/workflows/security.yml) mounts the checkout writable in tagged Semgrep and Gitleaks containers. The Semgrep registry ruleset and image base layers are separate trust inputs. The workflow evaluates SARIF thresholds; a tagged image or successful CI run is not an immutable dependency manifest or runtime sandbox. |

See the [dependency inventory](dependency-inventory.md) for call-site anchors. No live exploitation, scanner run, containment proof, or new vulnerability assessment was performed here.

## Native first PDF publication

In the private stage, public render creates `.skelepress` exclusively relative
to the open directory. It checks the exact entries, validates the marker's
file metadata and canonical v2 bytes, and recomputes both content hashes before
an exclusive rename. Hashing is cancellable. Internal recognition uses the
existing directory entries, not the current planned names, and requires the
same logical project binding and intact artifacts. Public render refuses
existing destinations without reading their contents. The marker is content
identification, not authentication or a
capability to replace a directory. The private, quiescent workspace assumption
still applies; this does not protect against a concurrent same-user process.

## Migration controls to verify

Validate configuration before execution and keep planning read-only. Where policy requires containment, guard against path escapes and symlink races; reject unsafe archive entries and oversized inputs. Use explicit argument vectors, a controlled environment, timeouts, cancellation, and bounded output. Keep TeX shell escape disabled by default; raw TeX and custom filters are privileged capabilities. Rendering must work offline with installed local requirements. No automatic network fetch or tracking by default. Document network-dependent setup, explicit installation, and updates. Keep secrets and private documents out of logs and evidence.

For updates, require release and platform identity checks, checksums, safe extraction, atomic replacement, and rollback; test Windows file locking. Do not silently downgrade or switch channels. Signing and provenance mechanisms remain deferred, not implied by checksums. The [release barrier](release-strategy.md#release-and-pages-barrier) protects stable clients and Pages before experimental delivery. Plan CI with least privilege, SHA-pinned actions, no publishing from PRs, and no secret-bearing execution of untrusted scripts. Assess dependency vulnerabilities before release; select verification tooling in the responsible slice.
