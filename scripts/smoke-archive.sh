#!/usr/bin/env bash
set -euo pipefail

archive=$1
target=$2
case "$(uname -s):$(uname -m):$target" in
  Darwin:arm64:darwin_arm64|Linux:x86_64:linux_amd64) ;;
  *) echo "A native runner is required for $target" >&2; exit 1 ;;
esac

expected=$(printf '%s\n' LICENSE README.md arg starter.yml)
actual=$(tar -tzf "$archive" | LC_ALL=C sort)
test "$actual" = "$expected"

install_dir=$(mktemp -d)
trap 'rm -rf -- "$install_dir"' EXIT
tar -xzf "$archive" -C "$install_dir"
cd "$install_dir"
test -x ./arg

env -i PATH= ./arg demo > starter.log
strict_exit=0
env -i PATH= ./arg demo --policy strict > strict.log || strict_exit=$?
test "$strict_exit" -eq 1
grep -Fx 'Verdict: Allow with warning' starter.log
grep -Fx 'Verdict: Block' strict.log
for report in starter.log strict.log; do
  grep -Fx 'Coverage: verified' "$report"
  grep -Fx '  android.permission.CAMERA' "$report"
done
