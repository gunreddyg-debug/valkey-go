#!/usr/bin/env bash
# Makes the valkey-go trees behind results/runs-final, under src/: the final PR (after the fourth review: the refresh
# timing and the singleflight changes removed, redirects followed as on main, ShardsRefreshInterval caps the delay of
# a lazy refresh), merged into main 37d4210 as GitHub tests a pull request, and that main. Needs git and network access.
#
#   src/m3      upstream main 37d4210
#   src/m3big   the same with the size of the cluster fixed at 1000 (patches/emulate-1000-nodes-main.patch), so that
#               the delay of a lazy refresh is up to 30s on the 6-node test cluster
#   src/r8      the final PR merged into main 37d4210
#   src/r8big   the same with patches/emulate-1000-nodes-main.patch
#
# Idempotent: a tree that exists is left alone. Pushing is disabled in every tree.
set -euo pipefail
cd "$(dirname "$0")"
REPO=${REPO:-https://github.com/valkey-io/valkey-go}
MAIN=${MAIN:-37d4210032247ff0a204c6377a6347002df4cfa4}
PR_HEAD=${PR_HEAD:-5be70a2a6bb127e8a91db9de047c25a87d75094a} # the PR's head after the fourth review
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
tree m3 -
tree m3big - emulate-1000-nodes-main.patch
tree r8 "$PR_HEAD"
tree r8big "$PR_HEAD" emulate-1000-nodes-main.patch
