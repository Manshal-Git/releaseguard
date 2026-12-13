#!/usr/bin/env python3
import argparse
import gzip
import os
from pathlib import Path
import re
import shutil
import subprocess
import tarfile
import tempfile


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("tag")
    parser.add_argument("target", choices=["darwin_arm64", "linux_amd64"])
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    if not re.fullmatch(r"v[0-9]+\.[0-9]+\.[0-9]+", args.tag):
        parser.error("expected a release tag such as v0.4.0")

    root = Path(__file__).resolve().parents[1]
    goos, goarch = args.target.split("_")
    env = dict(os.environ, GOOS=goos, GOARCH=goarch, CGO_ENABLED="0")
    args.output.mkdir(parents=True, exist_ok=True)
    archive_path = args.output / f"arg_{args.tag}_{args.target}.tar.gz"

    with tempfile.TemporaryDirectory(dir=args.output) as directory:
        staging = Path(directory).resolve()
        binary = staging / "arg"
        subprocess.run(
            ["go", "build", "-trimpath", "-buildvcs=false", "-o", str(binary), "./cmd/arg"],
            cwd=root, env=env, check=True,
        )
        for source in ("LICENSE", "README.md", "examples/starter.yml"):
            shutil.copyfile(root / source, staging / Path(source).name)
        archive = staging / archive_path.name
        with archive.open("wb") as output, gzip.GzipFile(filename="", fileobj=output, mode="wb", mtime=0) as compressed:
            with tarfile.open(fileobj=compressed, mode="w", format=tarfile.USTAR_FORMAT) as bundle:
                for name in ("arg", "LICENSE", "README.md", "starter.yml"):
                    with (staging / name).open("rb") as contents:
                        entry = tarfile.TarInfo(name)
                        entry.size = os.fstat(contents.fileno()).st_size
                        entry.mode = 0o755 if name == "arg" else 0o644
                        bundle.addfile(entry, contents)
        archive.replace(archive_path)
    print(archive_path)


if __name__ == "__main__":
    main()
