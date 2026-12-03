#!/usr/bin/env bash
# Makes the valkey-go trees behind results/runs-fourth-review, under src/: the PR after its fourth review (3 December:
# the refresh timing and the singleflight changes removed, ShardsRefreshInterval caps the delay of a lazy refresh),
# merged into main 215a50d as GitHub tests a pull request, and that main. Needs git and network access.
#
#   src/m2      upstream main 215a50d, the same tree as setup-trees-closehook.sh makes
#   src/m2big   the same with the size of the cluster fixed at 1000 (patches/emulate-1000-nodes-main.patch), so that
#               the delay of a lazy refresh is up to 30s on the 6-node test cluster
#   src/r7      the PR after its fourth review, merged into main 215a50d. It still compared a MOVED with the node that
#               sent it; the final PR follows redirects as on main. r7 is the final PR's head with
#               patches/redirect-back-r7.patch, which puts those lines back: the same product code as in the runs.
#   src/r7big   the same with patches/emulate-1000-nodes-main.patch
#
# Run it in a checkout without the trees of setup-trees.sh, which uses the name m2 for main a23e130.
# Idempotent: a tree that exists is left alone. Pushing is disabled in every tree.
set -euo pipefail
cd "$(dirname "$0")"
REPO=${REPO:-https://github.com/valkey-io/valkey-go}
MAIN=${MAIN:-215a50d95dbce6bba2c034fdb6590d9786d8ae60}
PR_HEAD=${PR_HEAD:-5be70a2a6bb127e8a91db9de047c25a87d75094a} # the final PR's head
GIT_ID=(-c user.name=testbed -c user.email=testbed@localhost)
mkdir -p src
tree() { # tree NAME PR_COMMIT|- [PATCH...]; with "-", main alone
  local t=$1 ref=$2 patch
  [[ -d src/$t/.git ]] && { echo "src/$t exists, kept"; return; }
  git clone -q "$REPO" "src/$t"
  git -C "src/$t" remote set-url --push origin no-push
  git -C "src/$t" fetch -q origin "$MAIN"
  git -C "src/$t" checkout -q --detach "$MAIN"
  if [[ $ref != - ]]; then
    git -C "src/$t" fetch -q origin "$ref"
    git "${GIT_ID[@]}" -C "src/$t" merge -q --no-edit "$ref"
  fi
  for patch in "${@:3}"; do
    git -C "src/$t" apply "$PWD/patches/$patch" && git "${GIT_ID[@]}" -C "src/$t" commit -q -am "testbed: $patch"
  done
  echo "src/$t: $(git -C "src/$t" log --oneline -1)"
}
tree m2 -
tree m2big - emulate-1000-nodes-main.patch
tree r7 "$PR_HEAD" redirect-back-r7.patch
tree r7big "$PR_HEAD" redirect-back-r7.patch emulate-1000-nodes-main.patch
