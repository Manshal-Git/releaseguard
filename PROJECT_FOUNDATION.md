# ReleaseGuard — Project Foundation

Status: Initial foundation for Codex | Stage: Understand

## 1. Product intent

ReleaseGuard is an Android-first, offline-first CLI for release assurance. It compares a release candidate with a stable baseline, identifies release risks, consolidates available verification evidence, and evaluates configurable release policies.

**Value proposition:** One command. One policy. One release decision.

Target users: independent Android developers, mobile engineering teams, and CI/CD maintainers who want a simpler release verification workflow.

Problem: existing tools such as Android Lint, APK Analyzer, Room migration tests, Danger, and custom CI scripts address parts of release verification. Configuring, running, and interpreting these checks across releases creates friction.

Differentiation: progressive adoption, minimal prerequisites, release-aware comparisons, unified policies, actionable evidence, and explicit identification of unverified checks. Do not attempt to replace mature analyzers or claim novel static analysis.

## 2. Agreed direction and constraints

- CLI-first, deterministic, Android-first, with a platform-neutral core where practical.
- Core inspection works offline without an account, API key, AI runtime, Android SDK, or backend.
- Read local Git revisions without switching branches. Git is required for Git-based comparisons, not the bundled demo.
- Prefer read-only inspection. Do not execute project build scripts implicitly.
- Support lightweight built-in checks and optional import of existing tool reports. Report generation by external tools is outside the offline-core guarantee.
- Make results reproducible, explainable, and suitable for CI. Never treat missing evidence as a pass.
- New public repository, synthetic/public fixtures only, no employer code, customer data, or credentials.
- Budget: 6–8 development days. Prioritize a working release and lifecycle evidence over feature count.

## 3. MVP scope

| Priority | Capability | Acceptance condition |
|---|---|---|
| Must | Git snapshot comparison | Read baseline and candidate locally; no checkout or remote fetch required. |
| Must | Built-in Android inspectors | Detect supported regressions with file-level evidence and documented limitations. |
| Must | Release policies | Configure which findings block a release. Surface incomplete evidence and document how it affects the release decision. |
| Must | Evidence completeness | Distinguish pass, warning, failure, and unverified; distinguish not-applicable where appropriate. |
| Must | Terminal and JSON reports | Explain findings, coverage, and policy verdict; provide documented CI exit codes. |
| Must | Bundled offline demo | Run without Git, SDK, network, or language runtime if distributed as a standalone binary. |
| Should | Configuration initialization | Generate a usable starter policy with minimal setup. |
| Should | Android Lint report import | Normalize a supplied XML report; identify missing or invalid evidence. |
| Should | HTML report | Generate a standalone readable report. |
| Should | GitHub Actions integration | Demonstrate policy enforcement in CI. |

Candidate inspector rules (validate before freezing): newly missing required translations, new manifest permissions, Room exported schema changes, version-code progression, and optional APK size growth. Prefer fewer reliable rules over five fragile rules.

Known boundaries: source manifests are not merged manifests; Room schema differences do not prove migration correctness; dynamic Gradle values may be unresolved; APK comparisons require existing artifacts; translations may be intentionally omitted. Surface these limitations as evidence or applicability states, not false passes.

## 4. Proposed engine and CLI

Flow: snapshot provider → platform adapter → independent inspectors → normalized findings/evidence → policy evaluator → reporters.

- Snapshot provider: local Git revisions and bundled fixture directories.
- Inspectors: isolated deterministic rules with stable IDs and explicit applicability.
- Findings: rule ID, status, severity, baseline/candidate evidence, location, explanation, recommended action.
- Policy evaluator: project-specific requirements and release verdict. Keep detection separate from enforcement.
- Reporters: terminal, JSON, optional HTML; CI-friendly exit codes.

Illustrative commands (not final API):

```sh
releaseguard demo
releaseguard init
releaseguard scan
releaseguard compare --base v1.0 --head HEAD
```

Progressive adoption: demo → lightweight scan → baseline comparison → optional external evidence → CI enforcement. Do not require all integrations up front.

## 5. Validation and success criteria

Problem existence is supported by examples of fragmented Android verification workflows. Market demand, differentiation against direct release-comparison tools, and actual friction reduction remain unverified. Recheck Android Lint baselines/custom rules, APK Analyzer, Danger, Diffuse, and relevant mobile release auditors. Do not claim uniqueness or superiority without evidence.

Run a controlled comparison against a conventional workflow using a synthetic Android project with known regressions. Record setup steps, configuration effort, execution time, detection accuracy, false positives, and missing-evidence behavior. Compare equivalent verification scope; disclose unsupported cases.

Proposed targets (not measured or committed): setup under 2 minutes; starter config under 30 lines; one command for configured verification; lightweight scan under 5 seconds on a documented fixture; detect all supported seeded regressions with no false passes. Record environment, fixtures, and actual results.

## 6. Contest lifecycle and deliverables

Required stages: Understand, Plan, Build, Test, Review, Document, Ship, Automate.

| Stage | Focus / evidence |
|---|---|
| Understand (day 1) | Problem, users, alternatives, assumptions, validation plan. |
| Plan (day 1) | Approved MVP, architecture, decisions, AGENTS.md, tasks. |
| Build (days 2–4) | Incremental implementation, commits, runnable vertical slice. |
| Test (day 5) | Unit/integration tests, seeded fixtures, negative cases, benchmark results. |
| Review (day 6) | Codex PR review where available, findings, fixes, security and correctness review. |
| Document (day 7) | README, setup, policy guide, limitations, architecture. |
| Ship (day 7) | Public runnable release, verified setup, platform binaries as feasible. |
| Automate (day 8) | CI checks, release automation, final evidence index. |

Stages overlap; capture evidence throughout. Contest submission: public GitHub repository with source, commit history, AGENTS.md and tests; Codex evidence pack; live URL or runnable release with setup instructions. Optional additions include @codex PR review, skills, scheduled tasks and GitHub Actions.

For each meaningful Codex session record: stage, date, task, capability, actual model/reasoning effort (or unknown), selection rationale, outcome, verification, and commit/PR/artifact reference. Never fabricate evidence. Sanitize logs before publishing.

## 7. Pending decisions — owner approval required

These are proposals, not settled requirements. Codex should research or prototype where useful, present trade-offs, and request owner approval before committing to consequential choices.

| ID | Decision | Proposed default | Owner decision |
|---|---|---|---|
| D01 | Language and distribution | Go, standalone cross-platform binaries | Go approved for the local CLI setup. |
| D02 | CLI/config/report stack | Cobra for commands and flags. YAML for external policies. | Cobra approved for checkpoint 1. |
| D03 | License | MIT | MIT approved on 13 December 2026. |
| D04 | Exact inspector set and supported Android layouts/variants | Small source-based subset; explicit limitations | TBD |
| D05 | Policy schema, default severity, missing-evidence behavior, exit codes | Report unverified coverage and explain the reason. | Checkpoint 1 approved: missing or unverifiable evidence requires manual review (demo exit code `3`). The maintainer validates the evidence and decides whether to proceed. Broader policy and exit codes are TBD. |
| D06 | Baseline selection and scan semantics | Explicit Git refs; define working-tree behavior separately | TBD |
| D07 | External report integration and evidence freshness | Android Lint XML first; define provenance/freshness checks | TBD |
| D08 | Release platforms and CI scope | macOS arm64 and Linux amd64. GitHub Actions for PR checks and releases. | Checkpoint 1 verified the demo on macOS arm64 and in Linux CI. Downloadable binaries remain in checkpoint 4. |
| D09 | Product name availability and repository ownership | ReleaseGuard (working name) | Private repository established as `Manshal-Git/releaseguard`. Public publication remains a separate decision. |
| D10 | Success targets and final must/should prioritization | Section 5 targets; adjust after validation | TBD |

### Add a decision (copy this template)

```markdown
### DXX — <decision title>
- Status: Proposed / Approved / Rejected / Deferred
- Context:
- Options and trade-offs:
- Recommendation:
- Owner decision:
- Rationale:
- Date / evidence link:
- Impact on scope or architecture:
```

## 8. Out of scope

- Cloud backend, mandatory network access, accounts, telemetry, or AI-powered runtime analysis.
- Automatic code fixes, emulator/device testing, visual regression testing, or full migration correctness verification.
- Reimplementing comprehensive Android Lint, vulnerability scanners, or build systems.
- Web dashboard and additional platform adapters (iOS, Flutter, web) for the contest MVP.
- Running external verification tools automatically unless explicitly approved.

### Add an exclusion (copy this template)

```markdown
- Item:
  - Reason:
  - Status: Excluded / Deferred / Reconsider
  - Revisit condition:
  - Owner approval/date:
```

## 9. First instructions for Codex

1. Read this foundation; treat approved constraints as requirements and proposals as open decisions.
2. Start with Understand, not full implementation. Verify competitor overlap and inspect representative public/synthetic Android project structures.
3. Produce a concise problem/validation brief, prioritized rule candidates, and a decision list with recommended defaults and trade-offs.
4. After owner approval, create the Plan deliverables: architecture, acceptance criteria, test plan, AGENTS.md, and incremental implementation tasks.
5. Keep the first build a vertical slice: two snapshots → one reliable inspector → policy verdict → terminal output → tests. Expand only after verification.
6. Maintain a lightweight evidence index and meaningful commits from the first stage. Flag scope changes, blockers, assumptions, and unverified claims rather than silently resolving them.

Suggested repository layout: `README.md`, `AGENTS.md`, `docs/` (product, architecture, decisions), `evidence/` (eight lifecycle stages), `.github/`, and implementation/tests/fixtures organized after stack approval.
