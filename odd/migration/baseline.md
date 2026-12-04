# Baseline

- **Fixed source snapshot:** main commit `8e391a106e10cc1d1bb5c94b27fef57f7f960129`; `VERSION` is `3.12.0`. Use this exact commit for legacy differential evidence.
- **Published 3.x release reference:** tag `v3.12.0`; the local tag resolves to commit `0467b6e216f914a134e8317a60cb3b1442621fe1`, not the source snapshot. Keep the tag, source snapshot, and their evidence separate. The local ref does not verify hosted release metadata or artifacts.

CI status, installed dependencies, legacy test results, and benchmarks are not established by this record. Capture those observations in [V4-002](../tasks/v4-002-compatibility-baseline.md) with commands, tool versions, and evidence from a separate checkout and public fixtures. Do not move the reference silently after hotfixes.
