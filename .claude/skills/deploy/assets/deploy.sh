#!/usr/bin/env bash
# Deploy familista to one environment through sumi-panel's git-first flow.
# Usage: deploy.sh <preprod|prod> [sha7]   (sha7 defaults to familista HEAD)
set -euo pipefail

ENV="${1:?usage: deploy.sh <preprod|prod> [sha7]}"
[[ "$ENV" == preprod || "$ENV" == prod ]] || { echo "env must be preprod or prod" >&2; exit 2; }
FAMILISTA="$(cd "$(dirname "$0")/../../../.." && pwd)"
SHA="${2:-$(git -C "$FAMILISTA" rev-parse --short=7 HEAD)}"
TAG="sha-$SHA"
SP="${SUMI_PANEL:-$HOME/Proyectos/sumi-panel}"
PORT=$([[ "$ENV" == prod ]] && echo 18100 || echo 18200)
BRANCH="chore/familista-$ENV-$TAG"
WT="$(mktemp -d)/sumi-panel"

step() { printf '\n== %s\n' "$*"; }

step "1/6 image $TAG on GHCR"
for _ in $(seq 1 60); do
  gh api /users/alvaroofernaandez/packages/container/familista/versions \
    --jq '.[].metadata.container.tags[]' | rg -qx "$TAG" && break
  sleep 10
done
gh api /users/alvaroofernaandez/packages/container/familista/versions \
  --jq '.[].metadata.container.tags[]' | rg -qx "$TAG" || { echo "image $TAG not published" >&2; exit 1; }

step "2/6 tag in sumi-panel (own worktree, never the shared checkout)"
git -C "$SP" fetch -q origin main
git -C "$SP" worktree add -q -B "$BRANCH" "$WT" origin/main
trap 'git -C "$SP" worktree remove --force "$WT" >/dev/null 2>&1; git -C "$SP" branch -D "$BRANCH" >/dev/null 2>&1 || true' EXIT
cd "$WT"
Y=projects/familista/project.yml
# tag = first "    tag:" line inside the "  <env>:" block of envs
current=$(awk -v e="  $ENV:" '$0==e{f=1;next} f&&/^    tag:/{print $2;exit}' "$Y")
if [[ "$current" == "$TAG" ]]; then
  echo "git already on $TAG, skipping PR"
else
  awk -v e="  $ENV:" -v t="$TAG" '$0==e{f=1} f&&/^    tag:/{$0="    tag: " t;f=0} {print}' "$Y" > "$Y.new" && mv "$Y.new" "$Y"
  git diff --stat
  git commit -qam "chore(projects): familista $ENV on $TAG"
  git push -q -u origin "$BRANCH"
  gh pr create --fill --base main >/dev/null

  step "3/6 PR checks and squash merge"
  sleep 15 # checks are not registered the instant the PR opens
  # sumi-panel has no CI today: watch checks only when the PR has some
  if [[ -n "$(gh pr view "$BRANCH" --json statusCheckRollup --jq '.statusCheckRollup[]')" ]]; then
    gh pr checks "$BRANCH" --watch --fail-fast
  fi
  # no --delete-branch: gh would try to check out main, which the shared checkout holds
  gh pr merge "$BRANCH" --squash
  git push -q origin --delete "$BRANCH"
  git fetch -q origin main && git checkout -q --detach origin/main
fi

step "4/6 ansible check"
cd ansible
ansible-playbook projects.yml -e "projects_only=familista:$ENV" --check --diff

step "5/6 ansible apply"
ansible-playbook projects.yml -e "projects_only=familista:$ENV"

step "6/6 health on the VPS loopback"
# ad-hoc Ansible reuses ansible.cfg's user, key and become (plain ssh has no key)
ansible vps -b -m shell -a "printf 'health '; curl -s -w ' %{http_code}\n' http://127.0.0.1:$PORT/health; jq -c '.envs.$ENV | {tag,deployed_at,last_action}' /var/lib/projects/familista.json"
