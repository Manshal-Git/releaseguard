# Codex Evidence Pack

Android Release Guard gives Android maintainers a local release gate for new manifest permissions and newly missing translations. It compares committed Git snapshots. Each report shows what was checked, the source evidence and the verdict. A verified policy violation blocks the release, and unverified required coverage requests manual review.

## Lifecycle and results

| Checkpoint | Stages and decisions | Evidence |
|---|---|---|
| v0.1.0 · Offline permissions demo | Used embedded manifests to establish the evidence, coverage and verdict contract. Added fixture tests and an offline smoke run, documented the CLI, and verified the released commit. | [Checkpoint record](v0.1.0.md) · [PR #1](https://github.com/Manshal-Git/releaseguard/pull/1) |
| v0.2.0 · Local release comparison | Added explicit commits, module selection and trusted YAML policy input. Tested the compiled CLI with dirty files, missing Git objects and deterministic JSON. Reviewed, documented and shipped the verified commit. | [Checkpoint record](v0.2.0.md) · [PR #2](https://github.com/Manshal-Git/releaseguard/pull/2) |
| v0.3.0 · Required translations | Used the expected set difference from a Hindi fixture to plan the rule. Tested 12 scenarios under both profiles. Maintainer review used a separate French fixture. Shipped and verified the release with the shared CI action. | [Checkpoint record](v0.3.0.md) · [PR #4](https://github.com/Manshal-Git/releaseguard/pull/4) |
| v0.4.0 · Installable release and CI example | Defined the install and gate workflow, added checksummed archives and native CI checks, tested all four comparison exits on Linux, and recorded maintainer review. The checkpoint note tracks release verification and automation status. | [Checkpoint record](v0.4.0.md) · [PR #6](https://github.com/Manshal-Git/releaseguard/pull/6) |

The [release index](INDEX.md) links published tags to their verified commits, notes, and successful CI runs.

## Capabilities and why they fit

- **Repository inspection and the shell** made it possible to read XML and Git diffs independently of the CLI, then compare those expectations with compiled output, exit codes, and Git traces.
- **Temporary Git repositories** gave the acceptance tests controlled inputs for local revisions, policy changes and missing evidence. The translation smoke measured 132 ms to set up and 174 ms to scan an 88-byte synthetic fixture. [Fixture and measurements](v0.3.0.md#test)
- **GitHub Actions and GitHub CLI** verified PR heads and merged revisions and monitored publication. After a workflow token failed to read check details in Checkpoint 1, the release gate switched to the Actions REST API and the workflow retried the same revision. [Failure and retry](v0.1.0.md)
- **Maintainer walkthroughs** checked whether the examples and findings made sense outside the test harness. Checkpoint 4 also tested interrupted uploads against a simulated remote and retained the observed Linux CI failure and fix. [Test and review record](v0.4.0.md#test)

## Models and reasoning effort

| Checkpoint | Recorded model use | Reasoning effort |
|---|---|---|
| v0.1.0 | GPT-6 family for setup, build, test and release verification. Exact variant unknown. | Unknown |
| v0.2.0 | GPT-6 family for the initial fixture walkthrough. GPT-6.2 Sol recorded for documentation, shipping and automation. | Unknown |
| v0.3.0 | GPT-6.2 Sol recorded for Build and Test. Exact variants for other stages are unknown in the checkpoint record. | Unknown |
| v0.4.0 | GPT-6.2 Sol recorded for Build. Model metadata for the other stages is tracked where available in the checkpoint record. | Unknown |

Work was split by the kind of evidence each stage needed. Scope and policy decisions used the development plan and maintainer input. Implementation and failure diagnosis used executable fixtures and logs. Release verification relied on CI results and Git refs. The records distinguish recorded model use from unavailable session metadata.
