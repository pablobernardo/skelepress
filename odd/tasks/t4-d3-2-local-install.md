# T4.D3.2a — Retire local installation from a development checkout
Base 7da99f8a7051370c7bc40a9d657151ecfd964fa1. Development only, staging only.
## Specs
S1. Withdraw both local checkout installation modes and their Make targets. No replacement installer.
S2. Preserve existing stable, development and historical installations, links, modes and rollback state.
S3. Reject former operations without downloads, extraction, writes, activation or fallback.
S4. Keep historical payload identity, integrity and channel safeguards unchanged.
S5. Reconcile active consumers, tests and instructions; retain regional locale coverage on a real payload.
S6. Preserve remaining CLI, publication, packaging, security and PDF acceptance behavior.
S7. Record the development difference, direct Go build alternative and historical recovery references. No stable release or channel changes.
## Tasks
T1 S1–S7 — worker: remove checkout installer and reconcile consumers; no commit
T2 S1–S7 — independent verification and committed-content-free workspace review; no commit
## Log
L1. Approved first independent slice only. Deletion limits: 739 delivery, 650 update, 600 exclusive tests/resources; engineering 350; overall 2339. No future distribution design.
L2. T1 focused verification in private clones on Darwin ARM64: RED 0/4 (exit 1), with unchanged sentinel state; GREEN 33/33 (exit 0), including four refusals, both installed regional locales through Bash and Python, and retained rename and registration checks. Packaging and payload code are unchanged. Broader gates and independent verification remain pending.
