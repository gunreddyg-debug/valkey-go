#!/usr/bin/env bash
# Makes the valkey-go trees behind results/runs-closehook and results/runs-closehook-main, under src/: the PR before
# and after its last commit (2 December, third review: the close hook calls lazyRefresh again, as on main), each
# merged into main 215a50d as GitHub tests a pull request, and that main. Needs git and network access.
#
# Run it in a fresh checkout of the test bed: setup-trees.sh uses the same names for the trees of the earlier runs.
#
#   src/r2        the PR before its last commit: the close hook calls errorRefresh
#   src/r2big     the same with nodeCount() fixed at 1000
#   src/r2fix     the PR with its last commit: the close hook calls lazyRefresh
#   src/r2fixbig  the same with nodeCount() fixed at 1000
#   src/m2        upstream main 215a50d
#   src/m2vd      main 215a50d + ClusterOption.MaxRefreshDelay (Vardhaman's draft), run with -max-refresh-delay 30s
#                 to emulate main at 1000 nodes
#
# Idempotent: a tree that exists is left alone. Pushing is disabled in every tree.
set -euo pipefail
cd "$(dirname "$0")"
REPO=${REPO:-https://github.com/valkey-io/valkey-go}
MAIN=${MAIN:-215a50d95dbce6bba2c034fdb6590d9786d8ae60}
BEFORE=${BEFORE:-905a5413291bb4068d542a1476d75b29fe94960f} # the PR's head before the third review
AFTER=${AFTER:-6295380bd96a2172240d07bb74afdbdab2cdbdcc}   # the PR's head after it
GIT_ID=(-c user.name=testbed -c user.email=testbed@localhost)
mkdir -p src
tree() { # tree NAME PR_COMMIT|- [PATCH]; with "-", main alone
  local t=$1 ref=$2 patch=${3:-}
  [[ -d src/$t/.git ]] && { echo "src/$t exists, kept"; return; }
  git clone -q "$REPO" "src/$t"
  git -C "src/$t" remote set-url --push origin no-push
  git -C "src/$t" fetch -q origin "$MAIN"
  git -C "src/$t" checkout -q --detach "$MAIN"
  if [[ $ref != - ]]; then
    git -C "src/$t" fetch -q origin "$ref"
    git "${GIT_ID[@]}" -C "src/$t" merge -q --no-edit "$ref"
  fi
  [[ -n $patch ]] && git -C "src/$t" apply "$PWD/patches/$patch" && git "${GIT_ID[@]}" -C "src/$t" commit -q -am "testbed: $patch"
  echo "src/$t: $(git -C "src/$t" log --oneline -1)"
}
tree r2 "$BEFORE"
tree r2big "$BEFORE" emulate-1000-nodes.patch
tree r2fix "$AFTER"
tree r2fixbig "$AFTER" emulate-1000-nodes.patch
tree m2 -
tree m2vd - vardhaman-pr9-maxrefreshdelay.diff
