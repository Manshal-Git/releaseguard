# Android Release Guard

`arg` compares Android releases locally. It reports permissions added to a module's main source manifest and newly missing translations in required locales. The release policy determines the verdict.

## Build and run the demo

Install Go 1.27.1 or newer. The first build may download Go modules. Build from the ReleaseGuard checkout:

```sh
arg_bin="$(mktemp -d)/arg"
go build -o "$arg_bin" ./cmd/arg
"$arg_bin" demo
"$arg_bin" demo --policy strict
```

Both demo runs report verified coverage and one added permission, `android.permission.CAMERA`. The starter policy allows with a warning. The strict policy blocks. Once built, the demo runs without Go, Git, an Android SDK, or network access.

## Compare two local commits

Run from the Android repository root with Git that supports `--no-lazy-fetch`. Both revisions and their required objects must be available locally. Pass the module directory relative to the repository root, or use `.` for the root module.

Create a policy file with `version` and `profile`. Use `starter` to warn on permission additions or `strict` to block them.

```yaml
version: 1
profile: strict
```

To require translations, add the optional `translations` mapping:

```yaml
version: 1
profile: starter
translations:
  resource_roots: [src/main/res]
  required_locales: [values-hi, values-fr]
```

Resource roots are relative to the selected module. Use exact locale folders such as `values-hi` or `values-pt-rBR`. A newly missing translation blocks under either profile. An unverified required check takes precedence and requests manual review. See the [runnable translation example](releases/v0.3.0.md#try-it).

With local refs named `stable` and `candidate` and a policy saved as `release-policy.yml`, run:

```sh
"$arg_bin" compare --base stable --head candidate --module app --policy release-policy.yml
"$arg_bin" compare --base stable --head candidate --module app --policy release-policy.yml --format json
```

The default text report and JSON output show the resolved commits, selected policy, findings, coverage, and verdict. JSON schema version 1 includes stable rule IDs, repository-relative evidence paths, and the policy file's SHA-256. Repeating the comparison with the same commits and policy bytes produces byte-identical JSON. Project files are read from Git objects, so staged, unstaged, and untracked changes to those files have no effect.

For a release gate, let a trusted CI workflow select the baseline commit and materialize its approved policy into a runner-owned file outside the candidate checkout. Pass that file explicitly via `--policy`. Treat candidate-selected policies as advisory previews. If the trusted policy is unavailable, fail the release job.

## Exit codes

| Exit | Outcome |
|---|---|
| `0` | Allow, including allow with warning |
| `1` | Block under the selected policy |
| `2` | Invocation, configuration, or tool error |
| `3` | Manual review required under either profile |

Completed comparisons write reports to stdout, including blocks and manual-review outcomes. A missing or unusable manifest or unusable required translation evidence produces unverified coverage and identifies the affected revision, source path, and reason. Unavailable Git objects and invalid configuration produce diagnostics on stderr with empty stdout. Git reads stay local. The CLI does not run Android build scripts.

## Coverage

The permissions check reports added literal `uses-permission` names in the main source manifest. Merged manifests, library and variant contributions, permission attribute changes such as `maxSdkVersion`, and runtime behavior are outside its scope.

The opt-in translation check compares simple string keys in `values` and the required locale folders. An absent locale counts as empty. Existing gaps and nontranslatable defaults produce no finding. Plurals, arrays, aliases, typed string items, nested markup, variant overlays, extra qualifiers, and locale fallback are outside its scope.

## Checkpoint releases

- [v0.3.0 release notes](releases/v0.3.0.md) and [checkpoint 3 evidence](evidence/v0.3.0.md)
- [v0.2.0 release notes](releases/v0.2.0.md) and [checkpoint 2 evidence](evidence/v0.2.0.md)
- [v0.1.0 release notes](releases/v0.1.0.md) and [checkpoint 1 evidence](evidence/v0.1.0.md)
- [Release documentation convention](releases/README.md)
