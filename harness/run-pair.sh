#!/bin/bash
H=${H:-/tmp/fyne-dnd-harness}
# run-pair.sh BIN ARGS_A -- ARGS_B : start two probes, A left, B right
. $H/env
for f in $H/A.pid $H/B.pid; do [ -f $f ] && kill $(cat $f) 2>/dev/null; done
sleep 0.5
BIN=$1; shift
A=(); while [ "$1" != "--" ] && [ -n "$1" ]; do A+=("$1"); shift; done; shift
WAYLAND_DEBUG=${DEBUG_A:-0} $BIN -title A "${A[@]}" > $H/A.log 2>&1 &
echo $! > $H/A.pid
sleep 1.5
WAYLAND_DEBUG=${DEBUG_B:-0} $BIN -title B "$@" > $H/B.log 2>&1 &
echo $! > $H/B.pid
sleep 2
