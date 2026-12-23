#!/usr/bin/env bash
# One model run `claude -p` with tightly limited tools, from the repo root directory: write, correct, link or
# illustrate a story (GESCHICHTEN-PROMPT.md). Mode dontAsk:
# What is not in the tool list, for example Write on another file, the run rejects, even if the
# own settings would otherwise allow more.
# Log to <logfolder>/<name>.json (answer, session_id, cost) and <name>.err. With
# --resume <name> the run continues the session of that run (correction).
#
#   lauf.sh <name> <logfolder> [--resume <name>] <task> <tool>...
#
# Model: LAUF_MODELL (default opus).
set -euo pipefail

name=$1 log=$2
shift 2
resume=()
if [ "${1:-}" = --resume ]; then
	sid=$(grep -o '"session_id":"[^"]*"' "$log/$2.json" | head -1 | cut -d'"' -f4)
	[ -n "$sid" ] || { echo "ERROR: no session_id in $log/$2.json" >&2; exit 1; }
	resume=(--resume "$sid")
	shift 2
fi
auftrag=$1
shift

cd "$(dirname "$0")/.."
start=$(date +%s)
if ! claude -p "$auftrag" ${resume[@]+"${resume[@]}"} --model "${LAUF_MODELL:-opus}" --permission-mode dontAsk \
	--output-format json --allowedTools "$@" > "$log/$name.json" 2> "$log/$name.err" \
	|| grep -q '"is_error":true' "$log/$name.json"; then
	echo "ERROR: run $name aborted, see $log/$name.json and $log/$name.err" >&2
	exit 1
fi
kosten=$(grep -o '"total_cost_usd":[0-9.]*' "$log/$name.json" | head -1 | cut -d: -f2)
echo "  $name: $(( ($(date +%s) - start + 59) / 60 )) min, ${kosten:-?} USD"
