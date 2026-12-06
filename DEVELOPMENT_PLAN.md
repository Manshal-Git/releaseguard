# ARG development plan

Android Release Guard is a Go CLI for Android maintainers comparing a candidate with a stable release. Manshal-Git is the intended GitHub owner. The approved MVP checks added source-manifest permissions and newly missing translations. Release targets are macOS arm64 for local use and Linux amd64 for CI.

## Checkpoints and dependencies

Budget 6.5 developer-days plus 1.5 days for fixes and release verification. Estimates include all eight lifecycle stages. Each tag must build and run from its documented instructions.

### 1. Offline permission demo · v0.1.0 · 1.5 days

**Complete.** [v0.1.0](https://github.com/Manshal-Git/releaseguard/releases/tag/v0.1.0) shipped privately from merge commit `eb6f1cb`. The [checkpoint 1 record](evidence/v0.1.0.md) and [evidence index](evidence/INDEX.md) link the phase results, tag, and successful release workflow.

Start after plan review. Embed two synthetic snapshots. Read the selected module’s src/main/AndroidManifest.xml, compare literal uses-permission names, evaluate an embedded policy and print the evidence and verdict through arg demo. Identify the inspected source path and the limitation around merged manifests.

Acceptance cases: identical permission sets allow, reordered declarations allow, and a newly declared CAMERA permission warns under the starter policy and blocks under a strict policy. A missing or malformed required manifest, or an unsupported declaration that prevents reliable comparison, produces unverified coverage and a **manual review required** outcome under either policy. Report the affected snapshot, source path and reason so the maintainer can validate the evidence and decide whether to proceed. Exercise the packaged demo without Git, Go, SDK or network. Review the result against the XML by hand, document one runnable example and automate the demo smoke cases.

### 2. Compare local releases · v0.2.0 · 2 days

**Complete.** [v0.2.0](https://github.com/Manshal-Git/releaseguard/releases/tag/v0.2.0) shipped privately from merge commit `10cab10`. The [checkpoint 2 record](evidence/v0.2.0.md) links the verified release and acceptance results. `arg compare` takes explicit base, head, module and policy inputs. It resolves both revisions once, inspects local Git objects with the demo inspector, validates the policy, and emits versioned JSON with resolved commits, module, rule IDs, coverage, evidence and verdict.

Acceptance cases: dirty and untracked edits have no effect, repeated runs yield identical JSON, unknown refs and invalid config produce actionable errors, missing local objects never trigger a fetch. Confirm HEAD, index and files are unchanged and project build scripts never run. Review policy selection in CI and missing-object handling. Document exit codes and automate tests using a temporary Git repository plus all checkpoint 1 cases.

### 3. Required translations · v0.3.0 · 1.5 days

Depends on checkpoint 2. For each explicitly configured locale folder, compare the set of missing simple translatable string keys across revisions. Read values XML files across the configured main resource folders. Report newly introduced gaps with locale, resource key and evidence. Document treatment of plurals, aliases, variant overlays and unsupported qualifiers.

Acceptance cases: a deleted Hindi translation and a new untranslated default key each produce a finding. An existing gap, a renamed XML file with identical keys, a removed default key and translatable="false" produce no new finding. Malformed relevant XML yields unverified. Review the expected results independently against the fixture. Automate the matrix and rerun prior tests. Compare with manual Git diff inspection under the same rules. Record setup steps, times, fixture size, false positives, missed findings and evidence gaps. Treat the two-minute setup and five-second scan as measurement targets.

### 4. Installable release and CI example · v0.4.0 · 1.5 days

Depends on checkpoint 3, chosen license, repository slug and confirmed contest submission requirements. Package checksummed macOS arm64 and Linux amd64 downloads. Provide quickstart, starter policy, coverage limits and a Linux GitHub Actions example using a trusted policy and both revisions available locally.

Acceptance cases: download, unpack and run the demo on each target. On Linux run the documented comparison against allowing and blocking candidates and verify process exits. Review the exact archives, README commands, evidence links and public fixture contents before publication. Automate archive construction and native smoke tests. Deliver public source, history, project AGENTS.md, tests, release URL and evidence index.

## Architecture and proposed policy contract

Use Cobra for commands, flags and help, with Go's standard testing package. Keep the CLI thin. A snapshot reader exposes relative file paths and bytes from embedded fixtures or a local Git commit. Android inspectors emit findings and per-rule coverage independently of policy. One evaluator computes the verdict consumed by both reporters. Stable ordering and repository-relative paths keep output reproducible. Add YAML parsing when external policies arrive in checkpoint 2.

Proposed defaults for owner review before freezing the interface: permission additions warn and new required-locale translation gaps block. Optional unverified checks remain visible. Use not_applicable only when the configured scope establishes why a check does not apply. Proposed exit codes are 0 for allow, 1 for block, and 2 for invocation, configuration or tool errors. The checkpoint 1 demo uses exit code 3 for manual review. Policy options and the CI contract beyond the demo remain open. A policy example and expected outcomes for each status should accompany the first review.

## Lifecycle and evidence for every checkpoint

Use the [checkpoint workflow](CHECKPOINT_WORKFLOW.md) for phase completion criteria, release handoff, and the evidence template.

1. Understand the maintainer’s question using one concrete fixture or workflow.
2. Plan supported inputs, expected verdicts and exclusions before coding.
3. Build the smallest end-to-end change using the normal CLI entry point.
4. Test positive, negative and incomplete evidence plus all shipped checkpoint cases.
5. Review the diff and actual CLI output against the acceptance cases. Record findings, fixes and reruns before tagging. Report existing test failures and preserve their assertions.
6. Document the new command or behavior and its coverage limits alongside the code.
7. Ship a runnable versioned tag with reproduction instructions.
8. Automate the recurring verification described for that checkpoint. Run it against the shipped revision and link the result.

Maintain one evidence/INDEX.md row per tag and one short checkpoint note linking the eight stages to actual commits, tests, review, docs, tag and CI run. Record date, task, capability, actual model and reasoning effort (unknown if unavailable), selection rationale, outcome and verification. Use higher reasoning for policy edge cases and fresh review, a fast coding model for fixture and CLI iteration, and shell execution for repeatable evidence. Sanitize published excerpts.

Checkpoint 1 set up CI before Ship so the first release could use it. Reuse the [release convention](releases/README.md) and existing workflows for later checkpoints. Verify the latest PR check manually while GitHub branch protection is unavailable on the current private repository plan. The release workflow separately requires green PR CI and verifies the exact merge commit before publishing.

## Owner decisions and schedule controls

For checkpoint 1, the owner approved manual review for missing or unverifiable evidence. The maintainer decides whether to proceed after validation. Before checkpoint 2, settle policy and exit-code semantics. Before publication, confirm the GitHub slug, license, and official contest brief and deadline. Check the brief as early as possible so submission requirements can shape evidence collection. Lint report import is the first optional increment only after release readiness and a fresh estimate within the eight-day ceiling. Defer HTML, Windows, APK size, Room and version-code inspection.
