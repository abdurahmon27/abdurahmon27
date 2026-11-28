#!/bin/sh
# Redraws the profile card and force-pushes it to the `card` branch of
# abdurahmon27/abdurahmon27. The branch holds one commit with one file, so
# main's history stays clean however often this runs.
#
# Lives in /home/deploy/profile-card next to:
#   card         the binary (go build in card/)
#   token        a GitHub token, read-only use: GraphQL stats
#   deploy_key   SSH key with write access to the profile repo only
set -eu
cd "$(dirname "$0")"

export GITHUB_TOKEN="$(cat token)"
export GIT_SSH_COMMAND="ssh -i $PWD/deploy_key -o IdentitiesOnly=yes -o StrictHostKeyChecking=accept-new"

rm -rf out && mkdir out
./card -variant spec -out out/card   # light by day, dark by night in Tashkent

cd out
git init -q -b card
git add card.svg
git -c user.name="profile-card" -c user.email="profile-card@users.noreply.github.com" \
  commit -q -m "card: $(TZ=Asia/Tashkent date '+%Y-%m-%d %H:%M') Tashkent"
git push -q -f git@github.com:abdurahmon27/abdurahmon27.git card
