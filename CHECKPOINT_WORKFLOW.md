# ReleaseGuard checkpoint workflow

Use [the development plan](DEVELOPMENT_PLAN.md) to set the scope and target version. Start a branch from current `main` named `checkpoint-<number>/<short-scope>`. Use one rolling PR and keep phase commits separate where practical. Open `evidence/<tag>.md` during Understand and add evidence as each phase finishes. Pause at each phase boundary so the maintainer can review the result and decide when to continue.

## Phase checklist

| Phase | Work | Done when |
|---|---|---|
| Understand | Describe the maintainer's decision and walk through one concrete fixture or workflow. | The checkpoint note captures the problem, example, and open questions. |
| Plan | Define the CLI contract, supported scope, exclusions, and acceptance matrix. Include clean, regressed, incomplete, and invalid inputs where applicable. | Owner decisions needed for Build are recorded, including how reports and exit codes distinguish release outcomes from tool errors. |
| Build | Implement the smallest end-to-end slice through the public CLI. Reuse the existing inspector, evaluator, or reporting paths where applicable. | The command runs on the planned fixture and its output is recorded. |
| Test | Automate the new acceptance cases, run the existing suite, and smoke-test the compiled CLI. Check offline behavior where the checkpoint claims it. | Expected evidence and exits are verified. Existing assertions are preserved, and failures are reported or fixed in production code. |
| Review | Compare the diff and real CLI output with the fixtures and acceptance matrix. Check that evidence and scope are clear to the maintainer. | Findings, fixes, and reruns are recorded, or the reviewer confirms that the results match expectations. |
| Document | Update the root README and add `releases/<tag>.md` using the [release convention](releases/README.md). | Commands and expected outcomes have been tried, and the release note is ready to publish. |
| Ship | Check that `checkpoint-checks` passed on the current PR head, then merge once authorized. Watch the release workflow. | The release is available at the intended visibility, and its tag points to the exact commit that CI verified. |
| Automate | Confirm the released revision passed the automated checks and add the run and release to the [evidence index](evidence/INDEX.md). Capture any workflow fixes or handoffs. | The index links to the release, verified commit, and passing run, and the next checkpoint can reuse the checks. |

## Lessons from v0.1.0

- Put the checks needed for a release in CI before Ship. Keep Automate as the phase where we verify and record that the release pipeline worked. Run earlier checkpoint cases alongside new ones.
- Keep incomplete evidence explicit. In the demo, exit `3` requests manual review. Record new policy and CI decisions in the checkpoint note before relying on them.
- Check the latest PR result before merging while the private repository lacks enforced branch protection. The release job independently checks PR CI and retests the exact merged revision before publishing.
- If publishing fails, inspect the failing step, fix the workflow, and use the [merged-PR retry](.github/README.md) to verify and publish the same revision. Record the failed run and the successful retry.

## Checkpoint note template

Copy this into `evidence/<tag>.md` when the checkpoint starts. For each phase, record the date, task, capability, model and reasoning effort if known, selection rationale, outcome, and verification link as applicable.

```markdown
# Checkpoint <number> · <title> · <tag>

## Understand
Maintainer decision, example, and open questions.

## Plan
Supported inputs, acceptance matrix, exclusions, and owner decisions.

## Build
Commit, command, and observed result.

## Test
Commands, coverage, outcomes, and remaining gaps.

## Review
Reviewer, findings, fixes, and reruns.

## Document
README and release-note links, plus example verification.

## Ship
PR, verified merge commit, tag, and release link.

## Automate
PR and release runs, retry outcome if applicable, and evidence index entry.
```
