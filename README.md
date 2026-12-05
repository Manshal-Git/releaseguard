# Android Release Guard

`arg` is a release-check CLI for Android maintainers. Checkpoint 1 ships a source-manifest permission demo with two synthetic snapshots embedded in the binary.

## Run the demo

Install Go 1.27.1 or newer. The first build may download Go modules. From the repository root, run:

```sh
go build -o /tmp/arg ./cmd/arg
/tmp/arg demo
/tmp/arg demo --policy strict
```

Both policies report verified coverage for `app/src/main/AndroidManifest.xml` and one added permission, `android.permission.CAMERA`. The default starter policy reports **Allow with warning**. The strict policy reports **Block**. Once built, the demo runs without Go, Git, an Android SDK, or network access.

| Exit | Demo outcome |
|---|---|
| `0` | Allow, including allow with warning |
| `1` | Block under the selected policy |
| `2` | Invocation or tool error |
| `3` | Manual review required |

For missing, malformed, or unsupported evidence, the report identifies the affected snapshot, source path, and reason. Validate that evidence before deciding whether to proceed.

## Coverage

The demo compares literal `uses-permission` names in the bundled main source manifests. Merged manifests, contributions from libraries and variants, changes to attributes such as `maxSdkVersion`, and runtime permission behavior are outside its scope.

## Checkpoint releases

- [v0.1.0 release notes](releases/v0.1.0.md)
- [Checkpoint 1 verification evidence](evidence/v0.1.0.md)
- [Release documentation convention](releases/README.md)
