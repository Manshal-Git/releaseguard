"""Run the example gate's shell step with a local release archive."""
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile
import textwrap


ROOT = Path(__file__).resolve().parents[2]
POLICY = """version: 1
profile: starter
translations:
  resource_roots: [src/main/res]
  required_locales: [values-hi]
"""


def main():
    archive = Path(sys.argv[1]).resolve()
    digest = hashlib.sha256(archive.read_bytes()).hexdigest()
    workflow = (ROOT / "examples/release-guard.yml").read_text()
    step = re.search(r"^        run: \|\n((?: {10}.*\n|\n)+)", workflow, re.MULTILINE)[1]
    gate = textwrap.dedent(step)
    with tempfile.TemporaryDirectory() as temp:
        root = Path(temp)
        repo = root / "repo"
        repo.mkdir()
        shim = root / "bin"
        shim.mkdir()
        curl = shim / "curl"
        curl.write_text('''#!/usr/bin/env bash
set -eu
test "${*: -2:1}" = --output
test "${*: -3:1}" = "https://github.com/Manshal-Git/releaseguard/releases/download/v0.4.0/arg_v0.4.0_linux_amd64.tar.gz"
cp "$LOCAL_ARCHIVE" "${@: -1}"
''')
        curl.chmod(0o755)
        matrix(repo, root, shim, archive, digest, gate)


def matrix(repo, root, shim, archive, digest, gate):
    def git(*args):
        return subprocess.check_output(["git", *args], cwd=repo, text=True).strip()

    def commit():
        git("add", ".")
        git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid",
            "-c", "commit.gpgsign=false", "commit", "--quiet", "--allow-empty", "-m", "Fixture")
        return git("rev-parse", "HEAD")

    git("init", "-q", "--template=")
    resources = repo / "app/src/main/res"
    default = resources / "values/strings.xml"
    hindi = resources / "values-hi/strings.xml"
    for file in (default, hindi):
        file.parent.mkdir(parents=True)
        file.write_text('<resources><string name="help">Help</string></resources>')
    default.write_text('<resources><string name="help">Help</string><string name="legacy">Legacy</string></resources>')
    manifest = resources.parent / "AndroidManifest.xml"
    shutil.copyfile(ROOT / "cmd/arg/fixtures/baseline/app/src/main/AndroidManifest.xml", manifest)
    no_policy = commit()
    policy = repo / "release-policy.yml"
    policy.write_text(POLICY)
    base = commit()
    hindi.write_text("<resources/>")
    policy.write_text("version: 1\nprofile: starter\n")
    blocked = commit()
    shutil.copyfile(ROOT / "cmd/arg/fixtures/candidate/app/src/main/AndroidManifest.xml", manifest)
    hindi.write_text("<resources><string")
    incomplete = commit()
    policy.write_text("not: a valid policy\n")
    invalid_policy = commit()

    def check(name, start, head, expected, checksum=digest, setup_error=None):
        runner = root / name
        runner.mkdir()
        summary = runner / "summary"
        run = subprocess.run(["bash", "-c", gate], cwd=repo, capture_output=True, text=True, env=dict(
            os.environ, BASE=start, CANDIDATE=head, EXPECTED_SHA256=checksum,
            RUNNER_TEMP=str(runner), GITHUB_STEP_SUMMARY=str(summary), LOCAL_ARCHIVE=str(archive),
            PATH=f"{shim}:{os.environ['PATH']}",
        ))
        assert run.returncode == expected, (name, run.returncode, run.stdout, run.stderr)
        report = runner / "arg-report.json"
        assert f"(exit {expected})" in summary.read_text()
        if setup_error:
            assert setup_error in run.stderr and setup_error in summary.read_text()
            assert not report.exists()
            assert not list(runner.glob("arg.*/install"))
        else:
            assert report.exists() == (expected != 2)
            if expected == 2:
                assert "invalid policy" in run.stderr
        print(f"{name}: exit {expected}", flush=True)
        return json.loads(report.read_text()) if report.exists() else None

    clean = check("existing gap", base, base, 0)
    assert not clean["findings"]
    report = check("trusted policy blocks despite candidate edit", base, blocked, 1)
    assert report["policy_sha256"] == hashlib.sha256(POLICY.encode()).hexdigest()
    finding, = report["findings"]
    assert finding["locale"] == "values-hi" and finding["resource_key"] == "help"
    assert finding["evidence"] == {"commit": blocked, "path": "app/src/main/res/values/strings.xml"}
    assert finding["base_localized_evidence"] == {"commit": base, "path": "app/src/main/res/values-hi/strings.xml"}
    report = check("incomplete locale retains CAMERA", base, incomplete, 3)
    assert any(check["locale"] == "values-hi" and check["status"] == "unverified"
               for check in report["coverage"] if "locale" in check)
    assert any(finding.get("permission") == "android.permission.CAMERA" for finding in report["findings"])
    check("invalid trusted policy", invalid_policy, incomplete, 2)
    check("missing trusted policy", no_policy, blocked, 2, setup_error="Trusted baseline policy is unavailable.")
    check("unknown candidate", base, "a" * 40, 2, setup_error="is unavailable locally.")
    check("checksum mismatch", base, blocked, 2, checksum="0" * 64,
          setup_error="Release archive checksum verification failed.")


if __name__ == "__main__":
    main()
