#!/usr/bin/env bash
# Run the agent once on a single AFK issue, while you watch.
# usage: ralph/once.sh issues/03-expiry.md
set -euo pipefail

if [[ $# -ne 1 || ! -f "$1" ]]; then
  echo "usage: ralph/once.sh issues/NN-name.md" >&2
  exit 1
fi
issue="$1"
cd "$(git rev-parse --show-toplevel)"

claude --permission-mode acceptEdits "$(cat ralph/prompt.md)

## Issue ($issue)
$(cat "$issue")

## PRD
$(cat issues/prd-v1.md)

## Last 5 commits
$(git log -n 5 --oneline 2>/dev/null || echo 'none yet')"
