# Checkpoint CI and releases

Pull requests into `main` run the `checkpoint-checks` job. It verifies Go modules, runs the tests and vet, builds the CLI, and checks both packaged demo outcomes.

A merged same-repository PR that adds `releases/vX.Y.Z.md` triggers the release pipeline. The pipeline requires a successful `checkpoint-checks` result and matching evidence, then runs the same checks on the exact merged commit. Only the publishing job has write access. It uses the versioned note as the GitHub release body and refuses an existing tag at a different commit.

To retry after a workflow fix, run **Checkpoint release** from `main` and supply the merged PR number. The retry uses that PR's merge commit and applies the same checks.

To enforce the merge gate, protect `main` and require the `checkpoint-checks` status from GitHub Actions. Require the branch to be up to date and apply the rule to administrators. GitHub currently rejects protection for this private repository with HTTP 403. Until the account supports private branch protection, verify the PR check before merging.
