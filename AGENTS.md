# Repository Guidelines

## Project Structure

Android Release Guard (`arg`) is an offline Go CLI for comparing Android releases. The MVP checks added source-manifest permissions and newly missing translations in configured locales. Read `PROJECT_FOUNDATION.md` for product constraints and `DEVELOPMENT_PLAN.md` for checkpoint scope and acceptance cases.

The Cobra CLI entry point lives in `cmd/arg/`. Add snapshot readers, inspectors, policy evaluation, and reporters under `internal/` as they are implemented. Keep test fixtures in package-level `testdata/` and embedded demo snapshots with the package that owns them. Record checkpoint evidence in `evidence/INDEX.md` and linked checkpoint notes.

## Build, Test, and Run

Run these commands from the repository root with the Go version specified in `go.mod` or newer. The first build may download modules.

- `go fmt ./...` formats Go packages using standard Go indentation.
- `go test ./...` runs package checks and any checkpoint tests.
- `go build -o /tmp/arg ./cmd/arg` builds a local binary.
- `/tmp/arg demo` runs the bundled permission demo. Add `--policy strict` to exercise the blocking outcome.

## Coding Conventions

Use short lowercase package names and Go's `MixedCaps` for identifiers. Keep command parsing, inspection, policy evaluation, and reporting separate. Reuse the same inspector for embedded fixtures and local Git snapshots. Use stable finding order and repository-relative evidence paths. Keep Git reads local and read-only. Never fetch, check out revisions, or run Android build scripts during inspection.

## Testing Guidelines

Use Go's `testing` package with `*_test.go` files and `TestXxx` functions. Cover clean comparisons, detected regressions, and incomplete evidence. Use synthetic Android fixtures and temporary Git repositories. Exercise the public CLI and its exit codes where applicable. Preserve existing assertions and report any failures before merging.

## Commits, Pull Requests, and Checkpoints

Use short, imperative commit subjects such as `Add offline permission demo`. In pull requests, name the checkpoint and phase, summarize behavior and coverage limits, include verification commands and results, and link the issue or evidence note when available. Include sample CLI output when it helps reviewers verify a change. Use synthetic or public fixtures and sanitize published evidence.

Use the [checkpoint workflow](CHECKPOINT_WORKFLOW.md) and its evidence template. Work through one lifecycle phase within one checkpoint at a time. Verify that `checkpoint-checks` passed on the current PR head before merging into `main`. The current private repository plan cannot enforce that merge gate.

Use the repository skill [`$releaseguard-checkpoint`](.agents/skills/releaseguard-checkpoint/SKILL.md) to start, resume, or check the status of a checkpoint phase.

Follow [the release convention](releases/README.md) for versioned notes and evidence. A merged release PR triggers verification of the exact merge commit before publishing. See [CI and releases](.github/README.md) for retry instructions.
