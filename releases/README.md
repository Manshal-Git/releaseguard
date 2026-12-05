# Checkpoint release documentation

Use the same tag for the Git ref, release title, release-note filename, and evidence filename. For checkpoint 1, the tag is `v0.1.0`.

| Path | Purpose |
|---|---|
| `README.md` | Current setup and usage instructions |
| `releases/<tag>.md` | User-facing notes for one release |
| `evidence/<tag>.md` | Lifecycle decisions, tests, review findings, and verification |
| `evidence/INDEX.md` | One row per shipped tag with the release notes, evidence, and CI run |

Release notes use the heading `# <tag> — <checkpoint title>`, followed by **Changes**, **Try it**, **Coverage limits**, and **Verification**. Include the build and run commands, expected output or exit codes, and the platforms actually verified. Keep the note self-contained so it can serve as the GitHub release body. Keep the detailed evidence in the repository.

## Ship handoff

Include one new versioned release note and the matching checkpoint evidence in the PR. Confirm the command and exit-code examples and verify that PR checks passed on the current head. A merge into `main` triggers verification of the exact merge commit. When verification passes, the workflow tags that commit and uses `releases/<tag>.md` as the release body. Confirm the tag and release after publishing.

## CI/CD handoff

Keep shipped checkpoint tests in CI and add smoke coverage for new release behavior before merging. Follow the [CI guide](../.github/README.md) to retry a failed release against the same merge commit. Link the verified commit, tag, release, and passing run in the [evidence index](../evidence/INDEX.md). The [checkpoint workflow](../CHECKPOINT_WORKFLOW.md) defines the full lifecycle.
