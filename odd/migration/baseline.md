# Legacy compatibility references

Use the **fixed Git source** for executable differential checks and the **published release** for delivery checks. They both report `3.12.0`, but neither the version string nor the release title identifies a Git tree or an archive.

| Reference | Pinned identity | Role |
| --- | --- | --- |
| Legacy source on `main` | Commit `8e391a106e10cc1d1bb5c94b27fef57f7f960129`; tree `882264ef68d1437ced1f40862aa9f92b5dfb67fb` | Legacy CLI, configuration, fixtures and tests |
| Published tag | Annotated `v3.12.0` object `eb12eb9ef3f794871f88ab892b4fab014aa283ab`; peeled commit `0467b6e216f914a134e8317a60cb3b1442621fe1`; tree `4d762b274287e90934b39bd17fcea84ad44ed40d` | Source of the release, not evidence that an artifact was installed |
| Hosted release | [v3.12.0](https://github.com/pablobernardo/skelepress/releases/tag/v3.12.0), release ID `466736284`, published `2026-12-02T18:52:19Z`, neither draft nor prerelease | Published checksums, packaged tree and actual install/update baseline |
| 4.x integration at baseline capture | Commit `5fa25d07d0330f82d33cef3c56dbde216cef512c`; tree `088fcf96952cd0f9f7cca9495eb8557965d3c645` | Where the migration work is based; not the legacy oracle |

## Source and release differences

The tag commit is an ancestor of the pinned source. Its diff to the source touches only `.github/workflows/security.yml` (CodeQL action pin), `README.md`, `docs/brand/README.md`, `docs/brand/logo/skelepress-logo-readme.svg`, and `site/.vitepress/config.mts` (documentation branding and hosting). No changes occur in `VERSION`, the legacy CLI, runtime or delivery scripts, schema, catalogs, templates, filters, examples, or tests. Workflow and website changes are not a new legacy runtime contract. The source/tag probes below do not prove that the shipped archive contains the full Git tree.

## Verified published assets

Downloaded all five assets; their byte lengths and SHA-256 digests match the hosted metadata. All four archive entries match `checksums.txt`. The four named archives have identical bytes; the inspected archive contains 58 regular files. Do not infer native execution, install/update acceptance, a Windows asset, or a reproduced build from that result.

| Asset | Hosted asset ID | Bytes | SHA-256 |
| --- | ---: | ---: | --- |
| `checksums.txt` | 823667793 | 386 | `dc7e31363f42f7112278c63e14c921a141fc1be84895752e8b47b09b2de3c2be` |
| `skelepress_darwin_amd64.tar.gz` | 823667782 | 148707 | `714abfb5fa158d064095b52b8e27354b75ea77f962b0d261b9da616b85ec140c` |
| `skelepress_darwin_arm64.tar.gz` | 823667779 | 148707 | Same archive SHA-256 |
| `skelepress_linux_amd64.tar.gz` | 823667807 | 148707 | Same archive SHA-256 |
| `skelepress_linux_arm64.tar.gz` | 823667789 | 148707 | Same archive SHA-256 |

Recheck with `git ls-remote origin refs/tags/v3.12.0 'refs/tags/v3.12.0^{}'`, `gh api repos/pablobernardo/skelepress/releases/tags/v3.12.0`, and `gh release download v3.12.0 --repo pablobernardo/skelepress --dir <empty-scratch-directory>`. Compare the calculated digests to both this record and the hosted list. Do not substitute `latest` or silently move either reference after a hotfix.

## Observed CLI evidence

Ran each command via `./bin/skelepress` once per Git reference, using separate `git archive` exports and isolated HOME, XDG config/cache, TMPDIR and project-locale paths. The working directory was the export root, `LANG=en_US.UTF-8`, and `SKELEPRESS_LANG=en` except for the locale probe. This was macOS 27.2 ARM64, Git 2.54.0, system Bash 3.2.57 (PATH Bash 5.3.20), Python 3.15.2, Ruby 2.6.10 stdlib YAML, and Pandoc 3.14 available (no render invoked).

| Arguments | Exit on both | stdout | stderr |
| --- | ---: | --- | --- |
| `--help` | 0 | Usage, commands and options | Empty |
| `version` | 0 | `skelepress 3.12.0` plus newline | Empty |
| `info --json` | 0 | JSON identity, resolved paths, YAML backend and presence booleans | Empty |
| `locale show` with `SKELEPRESS_LANG=pt_BR` | 0 | `idioma: pt-br`, then `origem: SKELEPRESS_LANG` | Empty |
| `validate-config -c tests/fixtures/valid.config.yaml` | 0 | Success diagnostic | Empty |
| `validate-config -c tests/fixtures/invalid-missing-version.yaml` | 1 | Diagnostic naming `version` | Empty |
| `draft does-not-exist.md` | 1 | Empty | Missing-input diagnostic |

All seven exit/stdout/stderr tuples matched between the references after replacing only their isolated root prefixes. Keep raw streams when reproducing this check. This smoke does not require Git metadata inside the exports; packing and the full legacy gate do, so run those in real disposable checkouts if needed. No full source/tag gate, install, update, render, or visual review was rerun for V4-002.

The existing [legacy overlay gate](../tasks/v4-001-migration-governance.md) (1,199 passed, 0 failed on the migration overlay over the fixed source) is supporting regression evidence, not a separate execution on either pure Git reference or a published archive. See the [fixture matrix](compatibility-contract.md) and [fixture execution rules](testing-strategy.md) for what remains to be tested.
