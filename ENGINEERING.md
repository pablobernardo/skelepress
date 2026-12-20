# Skele Engineering Principles

Policy version: 1.0

## 1. Purpose

Deliver useful, integrated software through the simplest implementation that satisfies approved requirements.

Optimize for correctness, security, maintainability, functional delivery and short feedback loops.

Do not optimize for unnecessary complexity, maximum test counts, exhaustive documentation or hypothetical future requirements.

## 2. Core principles

- Local First.
- Security by Design.
- Security by Default.
- Privacy by Design.
- Pragmatic Clean Architecture.
- Native First.
- Minimal Dependencies.
- Internationalization where applicable.
- KISS: Keep It Simple.
- YAGNI: You Aren't Gonna Need It.
- Risk-Proportionate Engineering.
- Progressive Qualification.
- Working Software First.

## 3. Simplicity

Prefer direct, readable and maintainable implementations.

Introduce abstractions only when demonstrated requirements justify them.

Avoid speculative extensibility, unnecessary infrastructure, generic frameworks without concrete consumers and premature optimization.

Do not reimplement established general-purpose capabilities without a justified requirement.

Simplicity must not weaken correctness or security.

## 4. Functional delivery

Prefer coherent vertical slices that deliver observable functionality.

Before introducing a prerequisite, establish why it is necessary for the current milestone.

Do not require completion of an entire subsystem when a bounded implementation satisfies the approved contract.

Distinguish first working implementation, complete feature acceptance and production readiness.

Do not present prototypes as production-ready software.

## 5. Risk-proportionate engineering

Apply security, testing and review effort according to actual behavior, trust boundaries, data sensitivity and consequences of failure.

Maintain rigorous controls for security-sensitive operations.

Do not silently expand the approved threat model.

Do not treat every local application or internal component as a privileged, hostile multi-user or network-facing service.

Document material assumptions and residual risks.

Never weaken an existing security guarantee without explicit maintainer approval.

## 6. Verification

Prioritize meaningful evidence of required behavior, acceptance criteria, security properties, relevant boundaries, demonstrated regressions and real integration behavior.

Avoid redundant tests that establish no additional useful property.

Reuse valid candidate-specific evidence when repository governance permits.

Repeat verification when changes affect its validity or mandatory policy requires it.

Distinguish observed failures, source-based findings and hypothetical concerns.

Do not use test quantity as a substitute for meaningful coverage.

## 7. Review

Review changes against their approved requirements, contracts and threat model.

Distinguish blocking correctness or security defects, material acceptance failures, non-blocking improvements, future hardening and out-of-scope concerns.

Blocking findings should identify the violated requirement, relevant conditions, practical consequence and supporting evidence.

Provide reproducible evidence where practical.

Do not dismiss legitimate source-based findings solely because reproduction is difficult.

Do not expand implementation scope unnecessarily to address optional improvements.

Respect mandatory reviews, review authority and correction allowances.

When findings conflict with reproducible evidence, preserve candidate identities and seek legitimate adjudication.

Do not bypass terminal review verdicts.

## 8. Progressive qualification

Establish the first functional milestone on one qualified reference platform when appropriate.

Expand qualification progressively according to actual requirements.

Preserve final supported-platform commitments.

Do not claim compatibility without evidence.

Cross-compilation is not native execution evidence.

Do not require the entire release platform matrix for every internal increment unless its contract, risk or mandatory governance requires it.

Reuse authorized SkeleLab qualification and evidence where applicable.

## 9. Development efficiency

Prefer coherent increments over excessive fragmentation.

Complete and integrate existing work before accumulating additional implementations.

Normally maintain no more than one or two active implementation increments per project.

When blocked, identify the actual cause and the shortest legitimate recovery path.

Reuse existing evidence and avoid repeating unsuccessful diagnostics.

Do not create alternative candidates merely to bypass existing review verdicts.

Avoid repeatedly requesting approval for routine actions already covered by explicit authorization.

## 10. Documentation

Document durable decisions, public contracts, security assumptions and important operational requirements.

Keep documentation concise, accurate and useful.

Avoid duplicating requirements, decisions and evidence across multiple files.

Do not create ADRs for routine implementation choices.

Do not create permanent documentation solely to record conversational progress.

Keep task registers aligned with integrated functionality and remaining acceptance criteria.

## 11. Governance

These principles complement repository-specific architecture, security requirements, public contracts, acceptance criteria and governance.

They do not authorize changes to approved security guarantees, compatibility commitments, mandatory verification, review authority or delivery requirements.

Where a conflict exists, report it and request maintainer clarification.

Preserve explicit authorization requirements for external actions, security-sensitive changes, commits, pushes, merges and releases.

## Guiding principle

Build what is needed.

Secure what matters.

Verify what is claimed.

Deliver what works.
