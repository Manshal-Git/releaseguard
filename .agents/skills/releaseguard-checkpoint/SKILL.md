---
name: releaseguard-checkpoint
description: Start, resume, or check the status of a ReleaseGuard development checkpoint using its eight-phase workflow. Use when the maintainer asks to begin a checkpoint, proceed with its current or next phase, or check whether a phase is ready.
---

# ReleaseGuard checkpoint

Work from the ReleaseGuard repository root. Read [the development plan](../../../DEVELOPMENT_PLAN.md) for scope and dependencies, [the checkpoint workflow](../../../CHECKPOINT_WORKFLOW.md) for phase completion criteria and the evidence template, and [the evidence index](../../../evidence/INDEX.md) for shipped checkpoints. For the active version, read its checkpoint note and inspect the branch and working tree. Check PR, CI, or release status when it affects the phase.

## Resolve the current phase

- Use the checkpoint and phase named by the maintainer. For “continue” or “next phase,” take the first unfinished phase of the active checkpoint. Treat a heading or planned task as intent and require recorded evidence or a maintainer confirmation to count the phase as complete.
- If the last checkpoint is complete and the maintainer asks to start the next one, begin at Understand. Use the branch naming and note template in the workflow. Preserve existing work and reuse the active checkpoint branch.
- Answer readiness or status questions with the current phase, evidence, and blockers. For an execution request, handle one phase. Check its prerequisites first, surface unresolved owner decisions, and complete independent work while they are pending.

## Execute and hand off

Apply the workflow's completion criteria for the selected phase. Update `evidence/<tag>.md` with actual outcomes, relevant commits or runs, and checks still pending. Preserve previous acceptance tests and disclose failures. After the phase, report what changed, what was verified, and what the next phase needs. Stop at the phase boundary.

For Document or Ship, read [the release convention](../../../releases/README.md). For Ship or Automate, read [the CI guide](../../../.github/README.md). Check that PR CI is green on the current head before an authorized merge. Watch the release run through completion and confirm the tag points to the verified merge commit. If publishing fails after merge, use the documented retry for that same revision after diagnosing and fixing the failure. Existing authorization governs commits, pushes, merges, publishing, and visibility changes.
