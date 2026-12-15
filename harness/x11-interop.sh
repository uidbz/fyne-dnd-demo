#!/bin/bash
H=${H:-/tmp/fyne-dnd-harness}
# x11-interop.sh: Fyne <-> Firefox (X11) inside Xephyr. Only stops processes it started.
cd "$H"
./x11-env.sh
rm -f ffprof/lock ffprof/.parentlock
DISPLAY=:5 MOZ_ENABLE_WAYLAND=0 firefox --no-remote --profile $H/ffprof --width 640 --height 720 file://$H/page.html > ff.log 2>&1 & echo $! > ff.pid
sleep 14
DISPLAY=:5 ./probe/probe-x11 -title B -x 640 -role both -text "fyne text" > B.log 2>&1 & echo $! > B.pid
sleep 3
# Firefox source (top of page) -> Fyne target (bottom half of B)
printf "abs 300 300\nsleep 300\ndown\nsleep 200\nglide 300 300 340 300 10 40\nsleep 300\nglide 340 300 940 550 40 40\nglide 940 550 960 560 10 40\nsleep 400\nup\nsleep 1500\n" > vptr.fifo
sleep 7
echo "Firefox -> Fyne: $(grep -E 'DROPPED|WINDOW' B.log | sed 's/^ *[0-9]*ms //')"
# Fyne source (top half of B) -> Firefox drop zone (bottom of page)
./drag.sh 940 150 300 600; sleep 2
echo "Fyne -> Firefox: $(grep -E 'SOURCE FINISHED' B.log | sed 's/^ *[0-9]*ms //')"
grep -h -iE "X Error|panic|SIGSEGV" B.log | head -3
