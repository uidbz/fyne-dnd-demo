#!/bin/bash
H=${H:-/tmp/fyne-dnd-harness}
# x11-env.sh: fresh sway + Xephyr :5 (inside sway's Xwayland) + virtual pointer
cd "$H"
[ -f xephyr.pid ] && kill $(cat xephyr.pid) 2>/dev/null
./fresh.sh > /dev/null; . ./env
DISPLAY=:1 Xephyr :5 -screen 1280x720 -ac -br -noreset > xephyr.log 2>&1 & echo $! > xephyr.pid
sleep 2.5
