#!/usr/bin/env bash
set -euo pipefail

go mod verify
go test -count=1 ./...
go vet ./...

smoke_dir=$(mktemp -d)
trap 'rm -rf -- "$smoke_dir"' EXIT
go build -trimpath -o "$smoke_dir/arg" ./cmd/arg
cd "$smoke_dir"

env -i PATH= ./arg demo > starter.log
strict_exit=0
env -i PATH= ./arg demo --policy strict > strict.log || strict_exit=$?
cat starter.log strict.log
test "$strict_exit" -eq 1
grep -Fx 'Verdict: Allow with warning' starter.log
grep -Fx 'Verdict: Block' strict.log
for report in starter.log strict.log; do
  grep -Fx 'Coverage: verified' "$report"
  grep -Fx '  android.permission.CAMERA' "$report"
done
