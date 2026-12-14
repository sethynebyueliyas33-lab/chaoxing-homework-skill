#!/usr/bin/env bash
# One-command install: skill files -> custom-skills, Python deps, Go relay build.
# Safe to re-run. Nothing here touches any account or credential.
set -euo pipefail

SRC="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DEST="${SKILL_DEST:-$HOME/workspace/custom-skills/chaoxing-homework}"

echo "==> install skill to $DEST"
mkdir -p "$DEST"
if [ "$SRC" != "$DEST" ]; then
  cp -r "$SRC"/README.md "$SRC"/RECORDS.md "$SRC"/SKILL.md "$SRC"/skill.yaml \
        "$SRC"/Makefile "$SRC"/requirements.txt "$SRC"/install.sh "$DEST"/
  mkdir -p "$DEST/scripts"
  cp -r "$SRC"/scripts/. "$DEST/scripts/"
  rm -rf "$DEST/scripts/__pycache__" "$DEST/scripts/relay-go/relay"
fi

echo "==> python deps (only needed for the browser line)"
if python3 -c 'import playwright' 2>/dev/null; then
  echo "    playwright already importable"
else
  python3 -m pip install --user -r "$DEST/requirements.txt" 2>/dev/null || \
  { python3 -m venv "$DEST/.venv" && "$DEST/.venv/bin/pip" install -q -r "$DEST/requirements.txt" && \
    echo "    installed into $DEST/.venv (use .venv/bin/python for browser scripts)"; } || \
    echo "    pip install failed; install manually: python3 -m pip install --user playwright"
fi

echo "==> build Go relay (optional; Python relay.py is the fallback)"
if command -v go >/dev/null 2>&1; then
  (cd "$DEST/scripts/relay-go" && go build -o relay .)
  echo "    built $DEST/scripts/relay-go/relay"
else
  echo "    go not found, skipping; scripts/relay.py works without it"
fi

echo "==> verify (read-only, no account touched)"
python3 -m py_compile "$DEST"/scripts/*.py && echo "    python scripts compile OK"
echo "done. Next: export your own cookies file, then run the read-only check:"
echo "  python3 $DEST/scripts/chaoxing.py check --cookies <your cookies.json>"
