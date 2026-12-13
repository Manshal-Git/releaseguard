"""Exercise release publishing against a local GitHub CLI substitute."""
import json
import os
from pathlib import Path
import shlex
import shutil
import subprocess
import sys
import tempfile


ROOT = Path(__file__).resolve().parents[2]
TAG = "v0.4.0"
ARCHIVES = [f"arg_{TAG}_{target}.tar.gz" for target in ("darwin_arm64", "linux_amd64")]


def fake_github(args):
    assert args[0:1] == ["release"] and args[2] == TAG, args
    command = args[1]
    remote = Path(os.environ["MOCK_RELEASE"])
    metadata = remote / "release.json"
    state = json.loads(metadata.read_text()) if metadata.exists() else None

    def option(flag):
        return args[args.index(flag) + 1]

    if command == "view":
        if state is None:
            return 1
        if "--jq" in args:
            for name in state["assets"]:
                print(name)
        else:
            print(json.dumps(dict(state, assets=[
                {"name": name, "state": status} for name, status in state["assets"].items()
            ])))
        return 0
    if command == "create":
        assert state is None and "--draft" in args
        assert Path(option("--notes-file")).is_file()
        state = {"isDraft": True, "targetCommitish": option("--target"), "assets": {}}
    elif command == "upload":
        assert state["isDraft"]
        file = args[-1]
        assert file not in state["assets"]
        if file == os.environ.get("INTERRUPT_ASSET"):
            state["assets"][file] = "starter"
            metadata.write_text(json.dumps(state))
            return 1
        shutil.copyfile(file, remote / file)
        state["assets"][file] = "uploaded"
    elif command == "delete-asset":
        assert state["isDraft"] and state["assets"][args[3]] == "starter"
        del state["assets"][args[3]]
    elif command == "download":
        file = option("--pattern")
        shutil.copyfile(remote / file, Path(option("--dir")) / file)
    elif command == "edit":
        assert state["isDraft"] and "--draft=false" in args
        assert set(state["assets"]) == {*ARCHIVES, "SHA256SUMS"}
        git("tag", TAG, state["targetCommitish"])
        state["isDraft"] = False
    else:
        raise AssertionError(args)
    metadata.write_text(json.dumps(state))
    return 0


def git(*args, cwd=None):
    return subprocess.check_output(["git", *args], cwd=cwd, text=True).strip()


def main():
    with tempfile.TemporaryDirectory() as temp:
        root = Path(temp)
        for directory in ("releases", "dist", "bin", "remote"):
            (root / directory).mkdir()
        (root / f"releases/{TAG}.md").write_text("# Fixture release\n")
        for archive in ARCHIVES:
            (root / "dist" / archive).write_text(archive)
        gh = root / "bin/gh"
        gh.write_text(f'#!/bin/sh\nexec {shlex.quote(sys.executable)} {shlex.quote(str(Path(__file__).resolve()))} --fake-gh "$@"\n')
        gh.chmod(0o755)
        git("init", "-q", "--template=", cwd=root)
        for n in range(2):
            git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid",
                "-c", "commit.gpgsign=false", "commit", "--quiet", "--allow-empty", "-m", f"Fixture {n}", cwd=root)
        sha = git("rev-parse", "HEAD", cwd=root)
        previous = git("rev-parse", "HEAD^", cwd=root)
        metadata = root / "remote/release.json"

        def publish(name, want_success, revision=sha, interrupt=""):
            run = subprocess.run(["bash", str(ROOT / "scripts/publish-archives.sh"), "dist"], cwd=root,
                                 text=True, capture_output=True, env=dict(os.environ,
                                     PATH=f"{gh.parent}:{os.environ['PATH']}", RELEASE_TAG=TAG,
                                     RELEASE_SHA=revision, GITHUB_REPOSITORY="fixture/fixture",
                                     MOCK_RELEASE=str(metadata.parent), INTERRUPT_ASSET=interrupt))
            assert (run.returncode == 0) == want_success, (name, run.returncode, run.stdout, run.stderr)
            print(f"{name}: exit {run.returncode}", flush=True)

        publish("interrupted upload leaves a draft", False, interrupt=ARCHIVES[1])
        draft = json.loads(metadata.read_text())
        assert draft["isDraft"] and draft["assets"] == {ARCHIVES[0]: "uploaded", ARCHIVES[1]: "starter"}
        publish("wrong draft revision rejected", False, revision=previous)
        assert json.loads(metadata.read_text()) == draft
        publish("retry resumes the draft and publishes", True)
        assert not json.loads(metadata.read_text())["isDraft"]
        assert git("rev-parse", f"{TAG}^{{commit}}", cwd=root) == sha
        publish("same release retry is idempotent", True)
        publish("conflicting tag rejected", False, revision=previous)
        (metadata.parent / ARCHIVES[0]).write_text("different bytes")
        publish("conflicting published asset rejected", False)


if __name__ == "__main__":
    if sys.argv[1:2] == ["--fake-gh"]:
        sys.exit(fake_github(sys.argv[2:]))
    main()
