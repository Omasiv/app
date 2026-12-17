#!/usr/bin/env bash
# Builds a dummy omasiv site repository for measuring clone size (ADR 0004).
# Usage: make-site.sh <dir> [commits=500] [images=40] [image_mb=3]
# Text posts are edited in most commits; images are random bytes (they do not compress, like
# photos), added every commits/images commits so their blobs stay in history.
set -euo pipefail
dir=${1:?usage: make-site.sh <dir> [commits] [images] [image_mb]}
commits=${2:-500}
images=${3:-40}
image_mb=${4:-3}

rm -rf "$dir"
git init -q -b main "$dir"
cd "$dir"
export GIT_AUTHOR_NAME=Dummy GIT_AUTHOR_EMAIL=dummy@example.invalid
export GIT_COMMITTER_NAME=Dummy GIT_COMMITTER_EMAIL=dummy@example.invalid

printf 'name: Dummy Site\ngenerator: hugo\n' > omasiv.yml
mkdir -p content/posts static/images
every=$(( commits / images ))
for i in $(seq 1 "$commits"); do
  printf -- '---\ntitle: Post %s\n---\n%s\n' "$i" "$(head -c 400 /dev/zero | tr '\0' 'x')" > "content/posts/p$(( i % 50 )).md"
  if (( i % every == 0 )); then
    head -c $(( image_mb * 1024 * 1024 )) /dev/urandom > "static/images/img$i.jpg"
  fi
  git add -A
  git commit -q -m "Commit $i"
done
echo "built $dir: $(git rev-list --count main) commits, $(du -sk .git | cut -f1) KB of .git, $(find static -type f | wc -l | tr -d ' ') images"
