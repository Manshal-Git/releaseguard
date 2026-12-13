# Checkpoint CI and releases

Pull requests into `main` build and smoke-test the archives on native macOS arm64 and Linux amd64 runners. The Linux job also tests the release gate example and simulated publisher retries. The `checkpoint-checks` job depends on both package jobs. It verifies Go modules, runs tests and vet, builds the CLI, and checks both demo outcomes.

A merged same-repository PR that adds `releases/vX.Y.Z.md` triggers the release pipeline. The pipeline requires a successful `checkpoint-checks` result and matching evidence, then runs the same checks on the exact merged commit. Only the publishing job has write access. It uses the versioned note as the GitHub release body and refuses an existing tag at a different commit. Starting with v0.4.0, the publisher waits for both native packages built from the merge commit, generates `SHA256SUMS`, and verifies the uploaded files before publishing the draft.

To retry after a workflow fix, run **Checkpoint release** from `main` and supply the merged PR number. The retry uses that PR's merge commit and applies the same checks. If the first upload left a matching draft, the publisher verifies completed uploads and fills in missing assets before publishing. A conflicting asset or tag fails the run.

To enforce the merge gate, protect `main` and require the `checkpoint-checks` status from GitHub Actions. Require the branch to be up to date and apply the rule to administrators. GitHub currently rejects protection for this private repository with HTTP 403. Until the account supports private branch protection, verify the PR check before merging.
