# V4-036 phases 1–2.1: release channel compatibility
Local characterization only. Base 4.x-dev 6c79cf2ad31a9ef8729de4fbe1f7884dd058af30.
No CLI, schema, installer, release or workflow changes. Keep RDD enabled and M3 frozen.
## Specs
S1. Compare released 3.x clients and current stable selection contracts, including installed clients.
S2. Exercise real public commands with isolated simulated Releases responses: stable, alpha, beta, RC, prerelease, draft, simultaneous channels, date and version order, missing or incompatible assets, incomplete responses, errors and withdrawal.
S3. Report observed matrix, reproduction, risks, publisher guarantees, possible stable fixes, minimal design, ADR 007 coexistence including skelepress-next, rollback, decisions and next estimate.
S4. Simulate independent discovery, overlapping publication, outage, withdrawal, no fallback, cross-channel rejection and preservation with unchanged 3.x clients.
S5. Record the approved distribution split and provisional skelepress-next identity. Propose ADR 007-compatible coexistence, authenticated artifact binding, least privilege, withdrawal and controlled cutover.
S6. Stage only V4-036 tests and documentation, assess the complete local candidate, and distinguish simulation from deployment.
S7. Phase 2.1: verify advertised checksum bytes and final archive names, explicit missing preview tag HTTP 404 on stable with no fallback, and immediate other-channel state preservation after every operation. Use only existing local synthetic fixtures.
S8. Amend ADR 007 and align ADR 008: one product root with channels/next/; preserve precedence, exclusive ownership, reversible cutover and minimum future acceptance gates.
## Tasks
T1 S1 inline done — inventory clients and release contracts; no commit
T2 S2 inline done — offline fixtures and observations; no commit
T3 S3 inline done — evidence and decisions; no commit
T4 S4 inline done — offline two-origin policy probes; no commit
T5 S5 inline done — architecture decision and limits; no commit
T6 S6 inline done — staged evidence approved; preserved in the phase 1–2 commit (L9)
T7 S7 worker done — strengthen isolation probes only; no commit
T8 S8 inline done — align channel ownership and acceptance; no commit
T9 S7–S8 independent verification and staged RDD; record outcome externally after freeze; no commit
## Findings: keep experimental publication closed

Neither shipped client enforces a 3.x channel. An unexpected numeric 4.x
response with compatible assets crosses the boundary. Even a rejected
prerelease can execute before rollback. These tests describe exposure,
not the probability of GitHub serving a particular response.

### Reproduce offline

Use Bash in this worktree on Darwin ARM64 with Python 3.9+ and the local
release tags. No real release archives, credentials or network are needed.
Only run trusted historical client sources. From the repository root:

```bash
(
set -eo pipefail
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
for tag in v3.0.0 v3.12.0; do
  mkdir "$tmp/$tag"
  git archive "$tag" VERSION bin/skelepress scripts/runtime/i18n.sh scripts/delivery/install.sh i18n/locales/en.json | tar -xf - -C "$tmp/$tag"
  python3 tests/acceptance/release-channels/characterize.py "$tmp/$tag"
done
)
```

Observed: exit 0, 60 public calls per client, 120 total on Darwin ARM64.
The [probe](../../tests/acceptance/release-channels/characterize.py)
checks exit status, output presence and diagnostic stream, selected version
messages, exact request sequence, stub execution, installed target and
rollback links/bytes. A passing characterization includes unsafe outcomes.
Not a release gate. No production fix or new contract to test red/green.

- v3.0.0: 95ee3d8fa3ae564a14d80a62f24789a1815d9816
- v3.12.0: 0467b6e216f914a134e8317a60cb3b1442621fe1
- Stable main: 8e391a106e10cc1d1bb5c94b27fef57f7f960129.
  All 22 local 3.x tags plus main and the phase baseline share installer
  blob a9f075fa9198857c2ccbc99c98b4cc3a3db10245 and byte-identical
  updater selection from parse_semver up to the first install mkdir.
  Compare those sections with git show for each ref. The later checksum
  confirmation is not a selection change. Intermediate tags were inspected,
  not executed. The local development installer does not select releases.

### Observed matrix

The [installer](../../scripts/delivery/install.sh) uses /latest directly.
The [CLI](../../bin/skelepress) checks /latest, but update fetches
/tags/<tag> again. Explicit --to skips /latest. None lists releases.
The fixture maps endpoint responses, not GitHub ranking logic. It uses
the clients' default API URLs, a PATH curl double, disposable managed
roots and executable shell markers in checksum-matched archives.
The stable patch v3.12.1 and all 4.x identities are synthetic.

| Simulated response | Fresh install | update --check | update --yes |
| --- | --- | --- | --- |
| Stable alone, or stable selected with 4.x newer, older or same date | Stable | Available | Stable |
| Latest numeric v4.0.0 | 4.x | Available | 4.x |
| Same with prerelease or draft flag forced into latest | 4.x | Available | 4.x |
| v4.0.0-alpha.1, -beta.1 or -rc.1 | 4.x | Comparison error | Executes then rolls back |
| 4.x missing checksums or matching platform name | Reject | Available | Reject before download |
| Matching name, only bin/skelepress-next inside | Reject | Available | Reject before activation |
| Stable tag, checksum-valid stub reports 4.x | Links 4.x under stable tag | Available | Executes then rolls back |
| Missing tag or HTTP 404 | Reject | Reject | Reject |
| Latest v3.1.0 | 3.1.0 | Available on 3.0.0; local newer on 3.12.0 | Both activate 3.1.0 |
| After withdrawal: stable latest, 4.x tag absent | Stable | Available | Stable |

For --to, both forms of the stable patch (with and without v) work.
Numeric 4.x activates; RC runs then rolls back. Returning 4.x metadata
for the requested stable tag also runs the wrong stub before rollback.
A withdrawn explicit 4.x tag returns 404 without fallback. Withdrawal
models the resulting catalog, not repair of previously switched machines.
The default update was confirmed with --yes; no claim of unattended
installation without consent. Flags on /latest are adverse inputs, not an
observation of GitHub exposing drafts. The simulator tests Python-backed
parsing and POSIX links, not actual binaries, Windows or live publication.

### Phase 1 options (superseded by ADR 008, not implemented)

Keep development in one source repository. Reserve its Releases namespace
for stable only. Prefer a separate experimental distribution repository
or independent non-Releases origin: no experimental v* tag, latest object,
asset or mutable bootstrap on the legacy route. A different asset name
alone can stop activation but still break stable discovery. Prerelease flags
alone cannot contain a misclassification. An independent origin protects
unchanged default clients only if publishing rights and both triggers
enforce the boundary; custom endpoints and already replaced clients are
outside that guarantee. Bind stable latest to a non-regressing approved
3.x release, immutable tag, exact checkout, VERSION and platform payload.
Never reuse the stable checksum set for experimental files.

- Stable main: consider a separately approved blocking compatibility patch
  validating allowed tags, flags, response identity and downgrade policy
  before download. Authenticate platform and version before activation
  or execution; a checksum from the same source alone is insufficient.
  Preserve intentional stable pins. This cannot retrofit installed scripts.
- [ADR 007](../migration/adr/007.md): keep skelepress, skelepress-dev,
  stable current, legacy overrides and existing locale behavior unchanged.
  The accepted layout gives skelepress-next a channels/next/ subtree
  under the same product root but a separate launcher and release origin.
  Respect pins; reject collisions, manager-owned targets and ambiguous
  ownership before writes. Do not silently share configuration, migrate,
  search PATH for replacement authority or add a new default layout.
- [Release strategy](../migration/release-strategy.md): guard tag pushes
  and dispatch independently; bind checkout to the resolved tag. Keep
  production Pages permissions, environment and concurrency out of previews.
  These controls and repository rules have not been verified or changed.
- Withdrawal: stop experimental publication and discovery; retain audited
  hashes and last known good packages. Re-select only a verified experimental
  payload or deactivate its owned launcher. Restore stable discovery and
  verify both clients. If stable was contaminated, notify affected users,
  verify ownership, reinstall a trusted exact 3.x via an independent path
  and verify launcher, version and resources. Do not rely on a withdrawn
  tag or automatic downgrade to undo execution. Rehearse separately.

### Phase 1 recommendation (historical)

Phase 2 accepted an independent experimental origin and provisional
skelepress-next identity. Estimate 2–3 engineering days for an offline
publisher policy prototype: define identities and fixtures, check both
trigger/ref combinations and reject channel substitutions, then simulate
withdrawal and stable continuity. Excludes real infrastructure, workflow
edits, stable patches, native platform qualification and publication.
[V4-036](v4-036-release-channel-isolation.md) remains open.

## Phase 2 — two-origin experiment

[ADR 008](../migration/adr/008.md) separates the accepted boundary from
unapproved implementation choices. To run only this increment, use the
same two-tag Bash block above, replacing its Python invocation with:

```bash
  python3 -B tests/acceptance/release-channels/isolation.py "$tmp/$tag"
```

[Simulation](../../tests/acceptance/release-channels/isolation.py): exit 0
for both unchanged clients on Darwin ARM64. Phase 1 was not repeated.

| Input | Observation in the isolated fixture |
| --- | --- |
| Same timestamp, stable patch and higher 4.0.0 preview | Stable check reports only the patch. Exact experimental lookup returns only the preview. |
| Both online | Stable install and update request only stable metadata and patch assets. Only the patch marker executes during update. |
| Explicit 4.x via stable | Stable tag request fails, without discovery on the other origin. |
| Stable latest missing | Stable install and update stop. Preview metadata remains reachable. |
| Experimental tag withdrawn | Exact preview lookup fails; stable check still finds the patch. |
| Foreign metadata or renamed archive with recomputed checksum | Simulated publisher rejects both directions using separately expected build digests. |

Assertions check ordered URLs, results, execution markers and snapshots
of modes, bytes and links for managed payloads, launchers and preferences.
Checks and failures preserve both trees. Successful update changes stable
selection only; fresh installation targets separate disposable paths.

The preview lookup is a fixed fixture request, not an installed client.
Absence of preview fallback is a policy example, not implementation proof.
The expected digests are computed from the known fixture pair before
substitution. No real trust anchor, release service, platform qualification,
concurrency, path collision, Pages, permissions or rollback drill was tested.
The unchanged legacy client still trusts any wrongly admitted stable asset.
Phase 2.1 accepts the [ADR 007 amendment](../migration/adr/007.md).
[ADR 008](../migration/adr/008.md) defines future evidence requirements;
no live distribution, trust configuration or migration is authorized.

## Log
L1. Independent sibling branch test/v4-036-channel-compat. Only local tests with synthetic payloads and documentation. No real installs, delivery, remote writes, Actions or authority changes. Stop before isolation implementation.
L2. All 22 local v3 tags, main and baseline share the installer blob and identical selection code from parse_semver through the update dry-run branch. Use exported v3.0.0 and v3.12.0 client files; no runtime behavior change or meaningful RED against a requested fix.
L3. Darwin ARM64: 60 isolated calls per endpoint client (120 total), exit 0. Both selected a numeric v4.0.0; suffixes triggered rollback only after stub execution. No public service contacted by probes.
L4. Documentation gate passed (168 files). No tracked edits. Only the characterization and this note are new. No release readiness or delivery authorization.
L5. Phase 2 limited to local simulation, documentation and scoped staging. Keep phase 1 tests unchanged. No production, delivery, installation, external settings or M3 operations.
L6. Offline RED: checksum-only admission accepted renamed foreign bytes. GREEN: bound origin, tag, platform name and trusted expected digest; both 3.0.0 and 3.12.0 passed the two-origin simulation on Darwin ARM64.
L7. ADR 008 records the accepted split and conditional layout amendment. Documentation check passed (169 files). Phase 1 probe unchanged. Hold all real delivery.
L8. Workspace review approved; separate incremental follow-up on fixtures and layout only.
L9. Phases 1–2 preserved in 01e7808b3bc6b33b6f806300d0fc14fb3cec9bd3, exact approved tree 8c33aba1f717a5589973422668f9f876626ec723. Range review approved. Phase 2.1 only local tests and documents, no delivery.
L10. Phase 2.1: RED on the advertised preview checksum and on the wrong transport error. GREEN on both tagged clients (10 offline operations each). The probe reads the named checksum fixture, asserts the missing-tag HTTP 404 diagnostic and compares state immediately after each command. Synthetic evidence only.
