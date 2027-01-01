# Contributing

Start with the branch that owns the change and follow the scope in
[`AGENTS.md`](AGENTS.md).

| Work | Base and target |
| --- | --- |
| Approved stable patch before the 4.0.0 cutover | `main`, the stable release line |
| Long-term 3.x maintenance | Existing `3.x`; critical security, data integrity and blocking compatibility patches only |
| 4.x migration slice | `4.x-dev`, the integration branch; use the [internal plan](odd/migration/README.md) and [ODD index](odd/v4-index.md) |

The legacy setup and gate remain required for their current scope.
`make gate-native` checks first PDF publication on macOS ARM64, not full
parity. [ADR 009](odd/migration/adr/009.md) does not switch these checks. Use the [roadmap](odd/migration/roadmap.md)
for functional outcomes and the [V4 index](odd/v4-index.md) for integrated scope.
Keep internal migration notes out of `docs/` so the published sidebar and
documentation example keep the same scope and order.

## Legacy setup

```bash
git clone <your fork>
cd skelepress
make bootstrap   # pandoc, a TeX engine, mermaid-cli and the Python helpers
make test        # the whole suite
```

`make bootstrap` installs system dependencies and is slow the first time. For
everything except an actual render, `make test` needs no extra setup.

For managed local installations, the `skelepress-dev` development symlink and
bootstrap options (dry-run, non-interactive and CI), see
[development installation](docs/user/install.md#development-installation-from-the-repo).
`make install-release` installs the latest published release instead of the
working copy.

## Commands you will use

| Command | What it does |
| --- | --- |
| `make test` | Runs `bash tests/run.sh`, the whole suite |
| `make gate` | Everything a pull request is verified with: suite, catalogs, docs, plan conformance |
| `make validate CONFIG=path/to/skelepress.config.yaml` | Validates a configuration against the schema |
| `make doctor` | Checks the local toolchain |
| `make epubcheck FILE=path/to/publication.epub` | Validates a finished publication with EPUBCheck. Optional, needs a JVM; see [dependency policy](docs/dev/dependency-policy.md) |
| `make install-local-dev` | Puts the working copy on `PATH` for manual testing |
| `python3 scripts/dev/check-i18n.py` | Catalog parity and placeholders |
| `python3 scripts/dev/check-docs.py` | No document points at something missing |

`make gate` is the gate: run it before opening a pull request. When CI cannot start
(an account without Actions minutes is the usual reason), it is the verification:
put its output in the pull request so the decision to merge is recorded rather
than assumed.

The suite is one process: `tests/run.sh` sources active areas under `tests/l1/`
(and, for rendering and EPUB, every file in their subject directories) and
runs them in order. There is no per-area flag, so when you touch one area, read
its file and expect the whole suite to tell you what else broke.

### Opt-in real EPUB reader proof

The isolated [Calibre/Xvfb probe](tests/acceptance/epub-reader/README.md) uses
Docker to observe the four prepared public EPUB fixtures, activate actual native
TOC items and live links, and capture paginated evidence without accessing the
host desktop. It is opt-in and
separate from the normal suite; it does not replace EPUBCheck or establish
four-publication visual acceptance by itself. See its guide for safe mounts,
sandbox prerequisites, bounded execution and evidence interpretation.

## Temporary test allocations

`new_test_tmpfile` and `new_test_tmpdir` in `tests/lib.sh` honor a nonempty
`TMPDIR` using an explicit template. Supply an existing, caller-owned absolute
root; spaces and a trailing slash are supported. An invalid root fails with
native diagnostics, without creating the root or falling back elsewhere.
Unset or empty `TMPDIR` preserves native `mktemp` / `mktemp -d` behavior.

This contract covers `new_contract_sandbox` in `tests/lib.sh` and direct shell
allocations in `tests/l1/render/native.sh`, `tests/l1/render/running-headers.sh`,
and `tests/l1/docs.sh`. It is not a global isolation guarantee: unconverted L1,
Python, and runtime allocations remain outside this scope.

## Test first

A behaviour change comes with a test that fails before it. The suite is shell,
with the assertions in `tests/lib.sh`:

- one assertion per rule the change introduces;
- for every existing command or option the change touches, one assertion that its
  previous behaviour still holds;
- observed red before the fix, green after it.

Documentation needs no behaviour test, but it must keep `check-docs.py` green.
When the guides change, regenerate the documentation PDF for visual review:

```bash
bin/skelepress render -c examples/documentation/skelepress.config.yaml
```

Running-header layout changes also need actual PDF acceptance (Pandoc, XeLaTeX
and Poppler required):

```bash
python3 tests/integration/check-running-headers.py --work .git/pdf-running-headers/review/normal
python3 tests/integration/check-running-headers.py --unbroken --work .git/pdf-running-headers/review/unbroken
```

The checker invokes public doctor/render commands and retains PDFs, per-page
PNGs, text/bbox assertions and a page-role manifest. Inspect both parities,
transitions and exceptional pages, not just extracted strings. The unbroken
stress tests header bounds; the ordinary fixture additionally checks complete
titles in title/TOC/heading content. Use `--disabled` for a default-off control;
compare same-path text and raster output against a capture made before edits.
Raw PDF hashes can differ even when text and pixels agree.

For configuration input, subprocesses or dependency changes, follow the review
guidance and trust model in [the security policy](.github/SECURITY.md).

## Messages

Never write a user-facing string in code. Add the key to every catalog in
`i18n/locales/` with identical placeholders, then run
`python3 scripts/dev/check-i18n.py`. Write the English wording first and
translate it for the other locales. See the [localization guide](docs/dev/i18n.md)
for locale selection and fallback.

## Where a change belongs

| Changing | Touch |
| --- | --- |
| The configuration contract | `schemas/skelepress-config.schema.json`, then `scripts/runtime/validate-config.py`, then `tests/l1/validate.sh` |
| The CLI surface | `bin/skelepress` and its catalog keys, then `tests/l1/help.sh`, then `docs/user/usage.md` |
| Rendering | `scripts/runtime/render-native.py`, plus the checks in `scripts/runtime/preflight.py`; the matching file under `tests/l1/render/` |
| A filter | `filters/<name>.lua`; a failure must be loud, never silent |
| Dependencies | `scripts/delivery/bootstrap.sh`, `.github/workflows/`, `docs/dev/dependency-policy.md` |
| A breaking change | The affected areas, an explicit migration guide when the change reaches a consumer other than the maintainer, updated examples and a `CHANGELOG.md` entry; apply the toolkit and contract version rules in `AGENTS.md` |

[`docs/README.md`](docs/README.md) maps every document to the question it answers.

## Commits and pull requests

- Use one feature or fix branch per change, with the explicit base and target
  shown above. Creating a branch or publishing changes requires authorization.
- Use a **sibling worktree**, not a directory inside the repository. For example,
  `git worktree add -b <branch> ../skelepress-<branch> <base>` uses an explicit
  base; replace `/` in the directory name with `-`. Keep the primary checkout
  on `main`. Use `git worktree list` to verify which checkout holds each branch.
  Remove the feature worktree and branch after merge when authorized.
- Conventional Commits: `feat:`, `fix:`, `docs:`, `test:`, `ci:`, `refactor:`.
- Tests and documentation belong in the same commit as the behaviour.
- Keep a pull request reviewable, around 400 changed lines; beyond that, split it.
  A PR dedicated to retiring one component may exceed this guideline only when
  splitting whole-file deletions would leave an incoherent intermediate state.
  Include only changes required for that retirement, never independent features.
  Identify the affected guarantees and preserve or replace those still required.
  Count deletions under all applicable budgets. The complete diff must fit within
  review capacity and undergo all required reviews and checks. This exception
  changes no external RDD or security requirements.
- Pull requests are squash-merged, so the commit message is the record, not the
  branch history.

## Language

The repository is written in English: code, comments, documentation, commit
messages and pull request descriptions. The only Spanish in the tree is the
message catalogs (`i18n/locales/es.json` and friends) and the example chapters,
which exist to prove that accents and punctuation render.

## Releasing

Maintain the [legacy release checklist](docs/dev/releasing.md) for the current
stable line. For 4.x, the [release gates](odd/migration/release-strategy.md)
separate release readiness from publication. Do not tag or publish experiments
until [V4-036](odd/tasks/v4-036-release-channel-isolation.md) is verified and the
specific delivery operation is authorized.

## CLI tests and CI levels

`make test` runs the suite. The integration runners, which the table above does
not list because they need a fuller stack:

```bash
bash tests/l2-local.sh
bash tests/l3-local.sh
```

Notes:
- `l2-local.sh` runs semi-real integration (without the full Mermaid stack).
- `l3-local.sh` requires `mmdc` and Chromium (`PUPPETEER_EXECUTABLE_PATH` if it is not auto-detected).
- `python3 tests/integration/check-table-numbering.py` renders captioned and
  captionless tables with the shipped PDF templates and checks that caption
  numbers stay consecutive. It needs Pandoc, XeLaTeX and `pdftotext`. Use
  `--engine` or `--template` to check another supported engine or shipped style.
- `python3 -Bu tests/integration/check-book-strikethrough.py` verifies visible
  Markdown strikethrough through the public CLI: all eight shipped book
  templates with pdfLaTeX, plus `book-novel` with XeLaTeX and LuaLaTeX.
  It needs Pandoc, those TeX engines with the book templates' packages, and
  Poppler's `pdftotext` (word positions) and `pdftoppm` (raster checks). It also
  checks the legacy LaTeX macro, default article, a custom template, and plain
  text without strikeout. Run it with a working LuaLaTeX font cache. Temporary
  projects and PDFs are cleaned up on exit.
- `python3 tests/integration/check-book-styles.py --work /absolute/path/to/evidence`
  renders all seven book styles with the public CLI. It needs Python 3, Pandoc,
  a working XeLaTeX installation with the book templates' packages, and Poppler's
  `pdftotext`. Choose an evidence root outside the checkout whose `book-styles/`
  subdirectory does not exist. The runner creates that subdirectory for its
  output and refuses to run if it already exists, leaving its contents untouched.
  It checks page counts, each chapter's body text, paper size on every page
  (within 0.01 pt per dimension), and distinct PDF hashes. It retains the PDFs,
  command logs, and JSON evidence. Run `python3 tests/integration/test-check-book-styles.py`
  to check rejection cases without TeX.

The active assertions under `tests/l1/` are the source of truth for suite coverage.
The suite runs automatically in GitHub Actions on Linux for every pull request
and push as **L1**. The same suite runs on macOS **weekly and on demand**, not on
every pull request: hosted macOS capacity can leave a job unacquired for fifteen
minutes and then fail it without running a single test, so it does not sit in the
path of a merge. A release candidate dispatches it and records the result.

CI levels:

- **L1 (fast, mandatory on PR/push):** `tests/run.sh` on Linux; the macOS job is
  weekly and on demand, and mandatory evidence for a release.
- **L2 (semi-real, manual):** real render on Ubuntu against integration fixtures.
- **L3 (full, manual or scheduled):** integration with the extended stack (includes the Mermaid CLI).
  - includes a real Mermaid fixture in `tests/integration/l3-mermaid-project/`.

Optional local integration runners (never part of `make gate`, they need real
external tools): `tests/integration/unicode-symbols.sh` exercises the PDF glyph
fallback with a real TeX toolchain, and `tests/integration/reader-browser.sh`
drives the rendered reader artifact in a real Chrome — fold/expand, both
themes, the narrow drawer and the no-JS arrangement (set `PUPPETEER_BASE` to
the mermaid-cli `node_modules` when it is not on the default paths).

Workflow and manual inputs:

- Workflow: `.github/workflows/ci.yml`
- `run_full_gate_macos=true` to run the [isolated full gate](#isolated-full-gate)
- `run_render_integration=true` to run **L2**
- `run_render_full=true` to run **L3**
- `run_example_acceptance=true` to enable **L3** and retain public manual and
  documentation PDF/PNG evidence without release acceptance

In the GitHub UI, open **Actions → CI → Run workflow** and enable the input
for the level you need. Or run from the CLI:

```bash
gh workflow run ci.yml -f run_render_integration=true
# or
gh workflow run ci.yml -f run_render_full=true

# Watch the runs
gh run list --workflow ci.yml
gh run view --log
```

### Native PDF acceptance (4.x development)

On Darwin ARM64 with local APFS, run `make gate-native`. It requires a pass
for each named case below, even when Go exits successfully. For diagnostics,
run the underlying test directly and check all four results manually:

```sh
GOENV=off GOFLAGS='' GOTOOLCHAIN=local go test -count=1 -v -tags nativepdf ./tests/native
```

Keep both environment overrides: an empty GOFLAGS alone lets Go load
persisted flags such as `-exec=true` that can bypass the test executable.
Require four subtest passes (invalid, destination, discovery and explicit),
not just an exit code of zero. The build inherits the same isolation.

Use the complete command, without test filters or short mode. This is separate
from both ordinary Go tests and the mandatory legacy gate. It needs Go,
Pandoc, XeLaTeX with the integrated template packages and xdvipdfmx, plus
Poppler (pdfinfo, pdfimages and pdftotext) for inspection only. Missing tools
fail the gate. The fresh public binary runs with only the three engine names
on PATH in a private fixture, not a sandbox against absolute paths.

| Evidence | Scope |
| --- | --- |
| Required native acceptance | Discovery and explicit YAML, invalid input and occupied destination, source and workspace integrity, retained Markdown and v2 file hashes, ordered body, caption, table, cover and illustration placement, A5, alternating bound margins, contents and folios |
| Existing Go regressions | Detailed cover geometry, binding and PDF navigation targets (including internal pdfqual); tool-dependent cases can skip. |
| Separate qualification | Visual comparison, high-resolution rasterization, larger publications and consumer projects |

For hosted evidence select `run_native_pdf` on the manual CI workflow.
Both gate inputs default off; select either or both (legacy first).
The native step uses pinned, checksum-verified TinyTeX in runner temp,
adds missing TeX packages without elevation, and uses Homebrew Poppler.
Record the actual tool versions and both results; neither implies the other.

### Isolated full gate

For the complete `make gate` in a disposable hosted macOS VM, select the
opt-in input on the branch containing the workflow:

```bash
gh workflow run ci.yml --ref <branch> -f run_full_gate_macos=true
```

The input defaults to false and does not change the existing CI levels.
The job installs Homebrew's available Pandoc package inside the disposable VM,
then requires the executable and logs its version before running the gate.
Dependencies installed in L2/L3 or on a developer machine are not inherited by
this job. Missing Pandoc must fail preparation, not silently omit its tests.
The job uses a real Git checkout: example enumeration and packaging require
Git metadata, and packaging intentionally reads committed `HEAD`. An archive
export is not a substitute. Temporary documentation fixtures use a fresh root
outside the checkout so negative checks cannot inherit its Git index.

The isolation boundary is the whole fresh hosted VM, not just `TMPDIR`.
Native-default tests intentionally unset or empty `TMPDIR`; their allocations
and the release tests' temporary checkout edits stay inside that VM. The job
isolates home/cache directories, records the commit, tree and platform, runs
the complete gate, and requires a clean checkout afterward. It does not install
or publish a release, alter temporary-allocation contracts, or establish all
release acceptance on its own. Record the exact run, head SHA and test results;
a runner that never starts is missing evidence, not a passed check.

### Public example PDF evidence without a release

Dispatch the branch containing the change with the default-off example input:

```bash
gh workflow run ci.yml --ref <branch> -f run_example_acceptance=true
```

This reuses the disposable Ubuntu L3 toolchain, runs public `doctor` checks,
then `FORMATS=pdf bash examples/render-all.sh` (including the documentation example).
It does not enable release acceptance, require a new version, install a toolkit
release, or publish anything. Existing CI levels are unchanged unless selected.

Download `examples-<commit>` from the run. It contains only the generated manual
and documentation PDFs, per-page PNGs, PDF metadata and extracted text, copied
under `RUNNER_TEMP`; no checkout or home directory is uploaded. Inspect the
manual's **Visual check** page for the original three-position indicator and the
bold **CHECK:** instruction prefix. Review the documentation PDF's examples and
consumer-extension guidance for wrapping and layout. Exit status and extracted
text alone do not establish visual acceptance. Record the run, exact SHA and
pages inspected; the full gate remains separate evidence.

### Candidate acceptance without publication

For an unpublished version newer than the latest stable release, dispatch the
candidate ref with the explicit release levels and acceptance input:

```bash
gh workflow run ci.yml --ref <candidate> \
  -f run_full_gate_macos=true -f run_l1_macos=true \
  -f run_render_integration=true -f run_render_full=true \
  -f run_release_acceptance=true -f run_epub_acceptance=true
```

`run_release_acceptance` defaults to false and enables L3 when selected. Its
additional step installs PDF inspection tools and the optional symbol font,
runs the complete gate with the Ubuntu rendering toolchain, then executes
`scripts/dev/check-release-candidate.py --out <external-evidence-directory>`.
The script refuses execution outside a disposable GitHub-hosted VM. It checks
four committed archives/checksums and a second build, installs real archives,
exercises upgrade from the published stable artifact, checksum rejection and
post-version-validation rollback over a local HTTP release-API fixture, and
retains PDF/PNG smoke evidence. No candidate tag or release is created.

Download the `candidate-<commit>` Actions artifact to inspect the PDFs and
review `result.json` and the exact command logs. Successful generation does not
establish visual acceptance. The actual candidate download path can only be
checked after publication; these checks do not claim otherwise.

## Repository housekeeping

To keep the toolkit clean and reusable:

- **Do not** add local system artifacts (`.DS_Store`, etc.).
- **Do not** reintroduce legacy scripts coupled to the consumer repository.
- Use `bin/skelepress` for legacy runtime tests and production examples; use the
  root Go command only for authorized foundation work.
- Keep examples and docs neutral (no private data or client paths).
