#!/usr/bin/env bash
# Review one slice in a FRESH Claude session (Matt Pocock: never review from
# the session that wrote the code). The reviewer can read and run tests but
# cannot edit files.
# usage: ralph/review.sh issues/01-ping-echo.md
set -euo pipefail

if [[ $# -ne 1 || ! -f "$1" ]]; then
  echo "usage: ralph/review.sh issues/NN-name.md" >&2
  exit 1
fi
issue="$1"
cd "$(git rev-parse --show-toplevel)"

# issues/01-ping-echo.md -> issue-01
id="issue-$(basename "$issue" | cut -d- -f1)"

# Base = parent of the first commit that refs this issue. If none yet, HEAD
# (so only uncommitted work is reviewed).
first=$(git log --reverse --format=%H --grep="Refs: $id" | head -n 1)
if [[ -n "$first" ]]; then
  base=$(git rev-parse "$first^" 2>/dev/null || git hash-object -t tree /dev/null)
else
  base=HEAD
fi

# --flag=value form so the variadic flag can't swallow the prompt.
claude --disallowedTools="Edit,Write,NotebookEdit" \
  "Review this slice. Your instructions and standards are below (pushed, not pulled).

Issue file: $issue ($id)
Base for the diff: $base   (run: git diff $base   and   git log --oneline $base..HEAD)

$(cat .claude/skills/review/SKILL.md)

## Issue
$(cat "$issue")

## CLAUDE.md
$(cat CLAUDE.md)"
