# V4-034 — Performance benchmarks

Status: Proposed

## Objective

Benchmark time, peak memory, artifact size and quality against the pinned legacy and Go-runtime evidence. Own the still-deferred PDF toolchain optimization decision; measurement does not authorize an optimization.

## Scope and dependencies

Depends on V4-018. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Capture exact versions, commands, platform, offline inputs, repeated runs, and representative small/large fixtures. Collect a reusable baseline before native work completes; native slices can then report comparable measurements.
- For PDF, check editorial/visual quality and compatibility alongside speed and size. Record resource-limit observations and exclude private inputs. Route an optimization or dependency change for separate review before adoption.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
