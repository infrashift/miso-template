#!/usr/bin/env bash
# Give the CI workflow read access to the private OpenMiso repository.
# The script makes a new SSH key. The public key becomes a read-only deploy key
# of OpenMiso. The private key becomes a secret of this repository, for Actions
# and for Dependabot. Run the script again to replace the key.
# Usage: scripts/setup-ci-access.sh
# It needs gh with administrator access to the two repositories.
# SPDX-License-Identifier: MPL-2.0
set -euo pipefail

source_repo="${OPENMISO_REPO:-infrashift/openmiso}"
target_repo="${TARGET_REPO:-infrashift/miso-template}"
name=OPENMISO_DEPLOY_KEY
title="CI of $target_repo (read-only)"

for cmd in gh git ssh ssh-keygen; do
  command -v "$cmd" >/dev/null || { echo "FAIL  $cmd is missing" >&2; exit 2; }
done
for repo in "$source_repo" "$target_repo"; do
  if [[ "$(gh api "repos/$repo" --jq .permissions.admin)" != true ]]; then
    echo "FAIL  gh has no administrator access to $repo" >&2
    exit 1
  fi
done

umask 077
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

old_ids="$(gh repo deploy-key list -R "$source_repo" --json id,title \
  --jq ".[] | select(.title == \"$title\") | .id")"

# gh adds a read-only key, because the option --allow-write is absent.
ssh-keygen -q -t ed25519 -N "" -C "$title" -f "$work/key"
gh repo deploy-key add "$work/key.pub" -R "$source_repo" --title "$title"

# Make sure that the key can read the repository before the secret changes.
export GIT_SSH_COMMAND="ssh -i $work/key -o IdentitiesOnly=yes -o IdentityAgent=none -o BatchMode=yes -o StrictHostKeyChecking=accept-new -o UserKnownHostsFile=$work/known_hosts"
git ls-remote "git@github.com:$source_repo.git" HEAD >/dev/null
echo "PASS  the key can read $source_repo"

gh secret set "$name" -R "$target_repo" --app actions < "$work/key"
gh secret set "$name" -R "$target_repo" --app dependabot < "$work/key"

for id in $old_ids; do
  gh repo deploy-key delete "$id" -R "$source_repo"
done
echo "PASS  $target_repo has the secret $name for Actions and Dependabot"
