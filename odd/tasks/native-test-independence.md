# Native test independence (T2)
Base a4f03f5; staged only, 450 changed lines maximum.
## Specs
S1. Preserve discovery and assembly guarantees without live legacy execution, conditional interpreter skips or product changes.
S2. Compare isolated cases and negative controls; retain private checksummed evidence and a cutover matrix. No retirement, installs, hosted actions or delivery.
S3. Verify Go, race, docs, isolated legacy and native gates independently; assess RDD and stop on mandatory findings.
## Tasks
T1 S1 inline — replace both live oracles; no commit
T2 S2–S3 parent and verifier — qualify and record; no commit
T3 S3 parent — assess staged candidate; no commit
## Log
L1. Clean canonical baseline matches live origin. Estimated 150–220 lines. No configuration or compatibility changes.
L2. T1 verified: baseline failed without the CLI and skipped both comparisons without Python. Both reference tests now pass all 20 leaf cases without the application or other executable images. Focused package passed.
