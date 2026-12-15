#!/bin/bash
H=${H:-/tmp/fyne-dnd-harness}
# wl-interop.sh: Fyne <-> Firefox and Fyne -> foot on Wayland. Only stops processes it started.
cd "$H"
layout() { swaymsg -t get_tree | python3 -c "
import json,sys
def walk(n):
    if n.get('pid'): print(n.get('app_id') or n.get('name'), n['rect']['x'])
    for c in n.get('nodes',[])+n.get('floating_nodes',[]): walk(c)
walk(json.load(sys.stdin))"; }
./fresh.sh; . ./env
rm -f ffprof/lock ffprof/.parentlock
./probe/probe-wl -title B -role both -text "fyne text" > B.log 2>&1 & echo $! > B.pid
sleep 2
MOZ_ENABLE_WAYLAND=1 firefox --no-remote --profile $H/ffprof file://$H/page.html > ff.log 2>&1 & echo $! > ff.pid
sleep 12
layout
# B is on the left (source top, target bottom), Firefox right (source top, drop zone bottom)
printf "abs 960 250\nsleep 300\ndown\nsleep 200\nglide 960 250 920 250 10 40\nsleep 300\nglide 920 250 320 540 40 40\nglide 320 540 300 550 10 40\nsleep 400\nup\nsleep 1000\n" > vptr.fifo
sleep 6
echo "Firefox -> Fyne: $(grep -E 'DROPPED' B.log | sed 's/^ *[0-9]*ms //')"
./drag.sh 320 180 960 600; sleep 1.5
echo "Fyne -> Firefox: $(swaymsg -t get_tree | grep -o '"name": "dropped[^"]*"')  $(grep -E 'SOURCE FINISHED' B.log | sed 's/^ *[0-9]*ms //')"
grep -h -E "not a valid|Fyne error" B.log | head -3
kill $(cat ff.pid) $(cat B.pid) 2>/dev/null
