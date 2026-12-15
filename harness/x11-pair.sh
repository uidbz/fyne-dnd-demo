#!/bin/bash
H=${H:-/tmp/fyne-dnd-harness}
# x11-pair.sh BIN ARGS_A -- ARGS_B : two probes in Xephyr, A at x=0, B at x=640
cd "$H"
for f in A.pid B.pid; do [ -f $f ] && kill $(cat $f) 2>/dev/null; done; sleep 0.3
BIN=$1; shift
A=(); while [ "$1" != "--" ] && [ -n "$1" ]; do A+=("$1"); shift; done; shift
DISPLAY=:5 $BIN -title A -x 0 "${A[@]}" > A.log 2>&1 & echo $! > A.pid
DISPLAY=:5 $BIN -title B -x 640 "$@" > B.log 2>&1 & echo $! > B.pid
sleep 2.5
