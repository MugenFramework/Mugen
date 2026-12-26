#!/bin/bash
set -euo pipefail

# Publish the v0.2.0 GitHub release from develop.
# Does not touch main.

TAG="My-Dress-Up-Darling-v0.2.0"
TITLE="My Dress-Up Darling - v0.2.0"
TARGET="main"
ZIP="Mugen-v0.2.0.zip"
NOTES_FILE="$(dirname "$0")/release-notes/v0.2.0-github.md"

git checkout "$TARGET"
git -c credential.helper='!gh auth git-credential' pull https://github.com/MugenFramework/Mugen.git "$TARGET"

git archive --format=zip --prefix=Mugen/ -o "/tmp/${ZIP}" HEAD

if [[ ! -f "$NOTES_FILE" ]]; then
    echo "[!] missing release notes: $NOTES_FILE" >&2
    exit 1
fi

gh release create "$TAG" \
    --repo MugenFramework/Mugen \
    --target "$TARGET" \
    --title "$TITLE" \
    --notes-file "$NOTES_FILE" \
    "/tmp/${ZIP}"

echo
echo "[+] release: https://github.com/MugenFramework/Mugen/releases/tag/${TAG}"
