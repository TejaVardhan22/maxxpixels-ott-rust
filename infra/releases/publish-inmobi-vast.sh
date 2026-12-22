#!/usr/bin/env bash
# Publish only the isolated and tested VAST release. Run in the owner's local Terminal.
set -euo pipefail
cd "$(git -C "$(dirname "$0")" rev-parse --show-toplevel)"
branch=codex/deploy-prep
base=56b80c836cf73daf8b8d22c5ca225af658515b73
patch=infra/releases/inmobi-vast-production.patch
if [[ "$(git branch --show-current)" != "$branch" || "$(git rev-parse HEAD)" != "$base" ]]; then
  echo "STOP: branch or commit changed; review/rebase the release patch before publishing." >&2
  exit 1
fi
if ! git diff --cached --quiet; then
  echo "STOP: other changes are staged. Preserve/review them before publishing." >&2
  exit 1
fi
remote="$(git ls-remote --exit-code --heads origin "refs/heads/$branch" | awk 'NR==1 {print $1}')"
if [[ "$remote" != "$base" ]]; then
  echo "STOP: remote branch changed; review/rebase the release patch first." >&2
  exit 1
fi
git apply --cached --check "$patch"
git apply --cached "$patch"
git diff --cached --check
git diff --cached --stat
git commit -m "Enable AVOD VAST waterfall and InMobi playback attribution"
git push origin "HEAD:refs/heads/$branch"
echo "Published release $(git rev-parse HEAD)"
echo "On the VPS: cd /opt/maxxpixels-ott-rust && GIT_BRANCH=codex/deploy-prep ./deploy.sh api web admin"
