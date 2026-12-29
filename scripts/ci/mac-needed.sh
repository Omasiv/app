#!/usr/bin/env bash
# Prints false when the Mac's checks would tell nothing new, and true when they have to run (ADR 0268).
# HEAD is a pull request's merge, or a push to main, with its parents fetched. When in doubt it says true.
#
#   mac-needed.sh pull_request|push
set -euo pipefail

# The site and the documents are no part of the apps.
only_pages() {
  git diff --quiet HEAD^1 HEAD -- . ':(exclude)site' ':(exclude)docs' ':(exclude)pnpm-lock.yaml' ':(exclude,glob)*.md'
}

# The ids of the runs of ci that passed for a commit.
passed_runs() { # commit, event
  gh api "repos/$GITHUB_REPOSITORY/actions/workflows/ci.yml/runs?head_sha=$1&event=$2&status=success" --jq '.workflow_runs[].id'
}

# main has exactly the pull request's files, and the Mac's checks ran and passed there. Skipped ones are not enough.
passed_in_pull_request() {
  local head run
  head=$(git rev-parse --verify --quiet 'HEAD^2') || return 1
  git diff --quiet HEAD^2 HEAD || return 1
  for run in $(passed_runs "$head" pull_request); do
    if [ "$(gh api "repos/$GITHUB_REPOSITORY/actions/runs/$run/jobs" --jq '[.jobs[] | select(.name == "mac" and .conclusion == "success")] | length')" -gt 0 ]; then
      return 0
    fi
  done
  return 1
}

# Only pages changed since a commit of main that passed: a failure there must not turn green here.
same_apps_as_passed_main() {
  only_pages && [ -n "$(passed_runs "$(git rev-parse HEAD^1)" push)" ]
}

case "$1" in
  pull_request) if only_pages; then echo false; else echo true; fi ;;
  push) if passed_in_pull_request || same_apps_as_passed_main; then echo false; else echo true; fi ;;
  *) echo true ;;
esac
