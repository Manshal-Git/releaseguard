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

Include the finalized release note and checkpoint evidence in the revision being tagged. Confirm the command and exit-code examples, then build and run them from a clean checkout of the tag. Use `releases/<tag>.md` as the release body when publishing the release. Record the actual tag and release links in the evidence index.

## CI/CD handoff

For a release run, resolve the exact tag, verify that `releases/<tag>.md` and `evidence/<tag>.md` exist at that revision, and build and test that revision. For checkpoint 1, run the Go suite and execute the compiled demo under both policies. Assert exit `0` with an allow warning and exit `1` with a block. Check that both runs report the added `CAMERA` permission. Link the passing run in the evidence index. A workflow added after the tag can run from the automation branch and explicitly check out the shipped tag.
