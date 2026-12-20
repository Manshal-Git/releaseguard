# ![Android Release Guard — Catch release risks before you publish.](docs/assets/banner.svg)

[![Latest release](https://img.shields.io/github/v/release/Manshal-Git/releaseguard?color=08775b)](https://github.com/Manshal-Git/releaseguard/releases/latest)
[![Checkpoint PR checks](https://github.com/Manshal-Git/releaseguard/actions/workflows/checkpoint-pr.yml/badge.svg?event=pull_request)](https://github.com/Manshal-Git/releaseguard/actions/workflows/checkpoint-pr.yml)
[![MIT license](https://img.shields.io/badge/license-MIT-42658b)](LICENSE)

**What changed since your last Android release that needs a second look before upload?**

⚠️ **The problem** — I added ads to an app and missed a related declaration in Play Console. I had to update the declaration and resubmit the build. I wanted a reminder while I was still reviewing the code.

✅ **How Release Guard helps** — `arg` runs offline. It compares two local Git commits, reports added permissions and newly missing translations, and gives your deployment script an exit code it can use to stop an upload.

🔎 **MVP limits** — v0.4.0 checks source XML. It cannot detect an ads SDK, inspect Play Console declarations or predict whether Google Play will approve a build. An SDK can add a permission through manifest merging that this version misses.

[Download v0.4.0](https://github.com/Manshal-Git/releaseguard/releases/tag/v0.4.0) · [Compare commits](#compare-two-local-commits) · [GitHub Actions](#gate-an-upload-in-ci) · [Review with an agent](#review-with-ai-agent-like-codex)

## Try the same change under two policies

The bundled demo adds `android.permission.CAMERA` to `app/src/main/AndroidManifest.xml`.

![Terminal demo showing the same CAMERA addition allowed with a warning under Starter (exit 0) and blocked under Strict (exit 1).](docs/assets/terminal-demo.gif)

Run these commands from the unpacked archive. No Android SDK, Git repository or network connection is needed.

```sh
./arg demo                  # Allow with warning (exit 0)
./arg demo --policy strict  # Block (exit 1)
```

- 🟡 **Starter** warns about a new permission and lets the build continue.
- 🔴 **Strict** blocks the release in an enforcing pipeline so the team can review the new permission.

<details>
<summary>Download, verify and unpack for macOS arm64 or Linux x86-64</summary>

Download the archive and `SHA256SUMS` from the [v0.4.0 release](https://github.com/Manshal-Git/releaseguard/releases/tag/v0.4.0). Choose the archive for your platform, verify it, and unpack it into a fresh directory. Run these commands from the download directory.

```sh
(
  set -eu
  case "$(uname -s):$(uname -m)" in
    Darwin:arm64) target=darwin_arm64 ;;
    Linux:x86_64) target=linux_amd64 ;;
    *) echo "Unsupported platform" >&2; exit 1 ;;
  esac
  archive="arg_v0.4.0_${target}.tar.gz"
  expected=$(awk -v name="$archive" '$2 == name {print $1}' SHA256SUMS)
  if [ "$target" = darwin_arm64 ]; then
    actual=$(shasum -a 256 "$archive")
  else
    actual=$(sha256sum "$archive")
  fi
  test "${actual%% *}" = "$expected" || { echo "Checksum verification failed" >&2; exit 1; }
  install_dir=$(mktemp -d)
  tar -xzf "$archive" -C "$install_dir"
  "$install_dir/arg" demo
  printf 'Executable and starter policy are in %s\n' "$install_dir"
)
```

Change into the printed directory to run the demo commands above. The archive includes `starter.yml`.

</details>

<details>
<summary>Build from source with Go 1.27.1 or newer</summary>

From the Release Guard checkout, run the following commands. The first build may download Go modules.

```sh
arg_bin="$(mktemp -d)/arg"
go build -o "$arg_bin" ./cmd/arg
"$arg_bin" demo
"$arg_bin" demo --policy strict
```

</details>

## What stops a release?

| Change or condition | 🟡 Starter | 🔴 Strict |
|---|---|---|
| No new findings and all required checks verified | Allow · 0 | Allow · 0 |
| Permission added to the main source manifest | Warn · 0 | Block · 1 |
| Newly missing translation in a required locale | Block · 1 | Block · 1 |
| Required evidence cannot be verified | Manual review · 3 | Manual review · 3 |

Translations are opt-in. If you require French and a translated `help` string disappears, both profiles block. A string already missing in French in the baseline produces no new finding. [Try the translation example](releases/v0.3.0.md#try-it).

Incomplete coverage takes precedence over a block. For example, if a required manifest is missing, `arg` asks for manual review and identifies the affected revision and path.

## Compare two local commits

Use the last approved release as `--base` and the proposed release as `--head`. Both commits and their Git objects must be available locally. Git must support `--no-lazy-fetch`. The CLI reads committed app files without checking out either revision or running Android build scripts. Staged, unstaged and untracked app changes are ignored.

For a local preview, save this permission-only policy as `release-policy.yml` in your Android repository. Change `profile` to `strict` to block added permissions.

```yaml
version: 1
profile: starter
```

To require Hindi and French translations, append this section to the same file. Resource roots are relative to the module. Use exact locale folder names such as `values-pt-rBR`.

```yaml
translations:
  resource_roots: [src/main/res]
  required_locales: [values-hi, values-fr]
```

An absent locale folder counts as empty. A missing configured resource root requires manual review (exit `3`).

Run from your Android repository root with `arg` on your PATH. Replace `stable` and `candidate` with your own tags, branches or commit SHAs. Use `.` for a root module.

```sh
arg compare --base stable --head candidate --module app --policy release-policy.yml
```

For `compare`, `--policy` takes a **file path**. Only the demo accepts a profile name directly. Add `--format json` for a machine-readable report. Schema version 1 includes resolved commits, stable rule IDs, source paths, coverage, verdict and the policy file’s SHA-256. Identical commits and policy bytes produce byte-identical JSON.

## Gate an upload in CI

Run the comparison before your Play upload step. Start with an advisory run to check coverage against a known release. Once you enable enforcement, let only exit `0` reach the upload step. Your pipeline controls deployment.

```mermaid
flowchart LR
    base[Approved release] --> compare
    head[Candidate commit] --> compare
    policy[Trusted policy] --> compare
    compare{arg compare} -->|0 · Allow| next[Continue release checks]
    compare -->|1 · Block| fix[Resolve findings]
    compare -->|2 · Error| setup[Fix setup and rerun]
    compare -->|3 · Review| review[Verify missing evidence]
```

| Exit | Outcome | Next step |
|---|---|---|
| `0` | ✅ Allowed, possibly with warnings | Review warnings and continue with your remaining release checks. |
| `1` | 🛑 Blocked by policy | Inspect the cited XML. Fix the regression or follow your team’s approval process. |
| `2` | 🛠️ Input, configuration or tool error | Check stderr, the policy file and local Git objects. Correct the setup and rerun. |
| `3` | 🔎 Manual review required | Inspect the coverage gaps. Restore missing evidence or escalate to the release owner. |

Completed comparisons write reports to stdout, including exits `1` and `3`. Invalid configuration or unavailable Git objects produce diagnostics on stderr with empty stdout.

🔒 **Keep the policy independent of the candidate.** A candidate could change its own profile from Strict to Starter and turn a block into a warning. Have a trusted workflow read the approved baseline policy into a runner-owned file outside the candidate checkout. Stop if that policy is unavailable.

### GitHub Actions example

1. Copy [the example workflow](examples/release-guard.yml) into `.github/workflows/` on your Android repository’s trusted default branch. Adjust `--module app` if needed.
2. Set the repository variable `ARG_V040_LINUX_AMD64_SHA256` to the reviewed Linux archive digest. Ensure the approved baseline contains `release-policy.yml`.
3. Run the workflow manually from the default branch with the approved baseline and candidate commit SHAs. Both must be reachable in the checkout.

The example verifies the download, runs the comparison and retains the JSON report when available. It does not upload a build.

## Review with AI Agent like Codex

Use this prompt in your Android repository with `arg` installed. The CLI supplies the verdict. Ask the agent to turn it into a checklist for the release owner.

> Compare my last approved release with the candidate using `arg compare --format json`. Ask for any missing commit references, module path or trusted policy file. Capture the exit code and report, or stderr if the command fails.
>
> For each warning, blocker or coverage gap, cite the relevant evidence and recommend **how I should proceed**. Tell me what to inspect, what to change if needed, which Play Console declarations to review and how to verify the result. Separate confirmed findings from possible follow-ups. If the checks pass, flag any relevant limits on coverage.
>
> Leave the app, policy and Play Console unchanged. If I want Starter for the next CI run, explain the scope of that change and ask for explicit approval before changing the trusted policy. Do not deploy.

**Example follow-up for a CAMERA block.** Check which feature needs camera access. If the permission was accidental, remove it, commit the fix and rerun the comparison. If intentional, verify what data the feature collects or shares and review the relevant [Play Console app content declarations](https://support.google.com/googleplay/android-developer/answer/9859455?hl=en). A manifest entry alone cannot establish how the app uses data.

Approving one permission does not create an exception in `arg`. Switching to Starter affects **all** added permissions. If the release owner approves that broader change, update the trusted policy through review and use the approved baseline for the next CI run. Required translation gaps still block.

Contributing to Release Guard? See [AGENTS.md](AGENTS.md) and the [checkpoint skill](.agents/skills/releaseguard-checkpoint/SKILL.md).

## Coverage

The permissions check reports added literal `uses-permission` names in the main source manifest. Merged manifests, library and variant contributions, permission attribute changes such as `maxSdkVersion`, and runtime behavior are outside its scope.

The opt-in translation check compares simple string keys in `values` and the required locale folders. An absent locale counts as empty. Existing gaps and nontranslatable defaults produce no finding. Plurals, arrays, aliases, typed string items, nested markup, variant overlays, extra qualifiers, and locale fallback are outside its scope.

## Possible future checks

The ads experience points to a gap in source-only inspection. Today, an explicit `AD_ID` addition in the main manifest is a generic permission finding. An [SDK can also contribute it through manifest merging](https://developer.android.com/about/versions/13/behavior-changes-13#advertising-id).

💡 **Proposed checks** — These ideas are outside v0.4.0.

| Signal | Possible policy response | What the release owner would review |
|---|---|---|
| New advertising SDK or library-supplied advertising ID permission | 🔴 Strict could block pending review | Inspect the merged release manifest and SDK configuration. Check the ads and advertising ID declarations separately. |
| A feature or SDK change that may affect data collection | 🟡 Starter could warn | Compare actual collection and sharing with the privacy policy and Data safety answers. |

## Built with Codex

Four checkpoints took the project from an offline demo to checksummed binaries and a CI example. The [Codex Evidence Pack](evidence/PACK.md) covers development decisions, tests and review. The [release index](evidence/INDEX.md) links each version to its notes, source revision and verification run.

[Release process](releases/README.md) · [MIT license](LICENSE)
