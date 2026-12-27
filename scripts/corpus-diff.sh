#!/usr/bin/env bash
# Usage: corpus-diff.sh [base-ref]
# Prints, as Markdown, how the findings on real modules differ between the
# merge base with base-ref (default origin/main) and the working tree.
# A difference exits 0. A module that does not load exits non-zero.
set -euo pipefail
export LC_ALL=C GOWORK=off

# Each version is immutable and checked against sum.golang.org.
modules=(
  github.com/google/go-github/v94@v94.0.0 # generated accessors, ordinary types
  github.com/samber/mo@v1.16.0            # generic types
  github.com/rs/zerolog@v1.35.1           # ordinary types, default exclusions
)

cd "$(dirname "$0")/.."
base=$(git merge-base "${1:-origin/main}" HEAD)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

mkdir "$work/src"
git archive "$base" | tar -x -C "$work/src"
go build -C "$work/src" -o "$work/base" ./cmd/recvcheck
go build -o "$work/head" ./cmd/recvcheck

cd "$work" # outside any module, so that go mod download leaves go.sum alone
table=
for module in "${modules[@]}"; do
  go mod download "$module"
  dir=$(go list -m -f '{{.Dir}}' "$module")
  for side in base head; do
    # Without -json, the exit code for findings (3) hides the one for a load error (1).
    # With it, an analyzer error is {"error": ...} instead of a list, which jq rejects.
    (cd "$dir" && "$work/$side" -json ./...) >"$side.json"
    jq -r --arg module "$module" --arg dir "$dir/" \
      '.[].recvcheck[] | "\($module)/\(.posn | ltrimstr($dir)): \(.message)"' "$side.json" |
      sort -u >"$side.module"
    cat "$side.module" >>"$side.txt"
  done
  table+="| $module | $(wc -l <base.module) | $(wc -l <head.module) |"$'\n'
done

# comm indents the lines that only head has.
comm -3 <(sort base.txt) <(sort head.txt) | sed -e $'s/^\t/+ /' -e t -e 's/^/- /' >diff.txt

cat <<EOF
### Corpus findings: +$(grep -c '^+' diff.txt || true) -$(grep -c '^-' diff.txt || true) against ${base:0:7}

| Module | Base | Head |
| --- | ---: | ---: |
$table
\`\`\`diff
$(cat diff.txt)
\`\`\`
EOF
