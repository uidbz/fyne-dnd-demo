#!/bin/bash
# stop.sh: stop every process the harness started (from its pid files only).
H=${H:-/tmp/fyne-dnd-harness}
for f in "$H"/*.pid; do
	[ -f "$f" ] && kill "$(cat "$f")" 2>/dev/null
	rm -f "$f"
done
