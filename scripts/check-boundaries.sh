#!/usr/bin/env bash
# Enforce architecture boundaries. Rules: docs/BOUNDARIES.md. Exit 1 on any violation.
set -euo pipefail
cd "$(dirname "$0")/.."

fail=0
violation() { echo "BOUNDARY VIOLATION: $*" >&2; fail=1; }

# --- Go: internal package import rules -------------------------------------------------
# allowed internal imports per package (space separated, short names under internal/)
declare -A allowed=(
  [api]="speech chat lesson topic reading score store config logging"
  [speech]=""
  [chat]=""
  [lesson]=""
  [topic]=""
  [reading]=""
  [score]=""
  [store]=""
  [config]=""
  [logging]=""
)
mod=$(cd backend && go list -m)
while read -r pkg imports; do
  name=${pkg#"$mod/internal/"}
  [[ $name == "$pkg" ]] && continue          # not under internal/ (cmd/server may import anything)
  if [[ -z ${allowed[$name]+x} ]]; then
    violation "backend/internal/$name has no rule in scripts/check-boundaries.sh + docs/BOUNDARIES.md"
    continue
  fi
  for imp in $imports; do
    [[ $imp == "$mod"/* ]] || continue
    dep=${imp#"$mod/internal/"}
    [[ " ${allowed[$name]} " == *" $dep "* ]] || violation "internal/$name imports internal/$dep"
  done
done < <(cd backend && go list -f '{{.ImportPath}} {{join .Imports " "}}' ./...)

# only internal/store may talk SQL
if sql=$(grep -rlE '"(database/sql|modernc\.org/sqlite)"' backend --include='*.go' | grep -v '^backend/internal/store/'); then
  violation "only backend/internal/store may import database/sql or modernc.org/sqlite:"$'\n'"$sql"
fi

# --- Frontend: only talks to same-origin /api ------------------------------------------
if hits=$(grep -rnE 'localhost|127\.0\.0\.1|:8001|:8080' frontend/src 2>/dev/null); then
  violation "frontend/src must call relative /api/* only:"$'\n'"$hits"
fi

# --- Python: speech = stdlib + Kokoro/whisper stack + own modules only ---------------
python3 - <<'PY' || fail=1
import ast, pathlib, sys
rules = {"speech": {"kokoro", "soundfile", "misaki", "numpy", "torch", "faster_whisper", "av"}}
bad = 0
for d, extra in rules.items():
  allowed = set(sys.stdlib_module_names) | extra | {p.stem for p in pathlib.Path(d).glob("*.py")}
  for f in pathlib.Path(d).glob("*.py"):  # top level only: skips .venv
    for node in ast.walk(ast.parse(f.read_text())):
        names = [a.name for a in node.names] if isinstance(node, ast.Import) else \
                [node.module] if isinstance(node, ast.ImportFrom) and node.module else []
        for n in names:
            if n.split(".")[0] not in allowed:
                print(f"BOUNDARY VIOLATION: {f} imports '{n}' (not in {d} allowlist)", file=sys.stderr)
                bad = 1
sys.exit(bad)
PY

# --- resources/: data only --------------------------------------------------------------
if code=$(find resources -type f \( -name '*.go' -o -name '*.py' -o -name '*.ts' -o -name '*.tsx' -o -name '*.js' -o -name '*.sh' \) | grep .); then
  violation "resources/ must hold data only:"$'\n'"$code"
fi

[[ $fail == 0 ]] && echo "boundaries ok"
exit $fail
