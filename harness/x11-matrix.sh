#!/bin/bash
H=${H:-/tmp/fyne-dnd-harness}
# x11-matrix.sh: X11 scenarios inside Xephyr
BIN=$H/probe-x11
cd "$H"
./x11-env.sh
run() {
	name=$1; shift
	./x11-pair.sh $BIN "$@"; ./drag.sh 300 350 940 350; sleep 1.5
	echo "=== $name: $(grep -h -E 'SOURCE FINISHED|TARGET-B DROPPED|WINDOW ONDROPPED' A.log B.log | sed 's/^ *[0-9]*ms //' | tr '\n' ' ')"
	grep -h -iE "X Error|BadWindow|BadAtom|panic|SIGSEGV" A.log B.log | head -3
}
run "text copy" -role source -actions 3 -- -role target
run "move" -role source -actions 2 -- -role target
run "file" -role source -file $H/dragged.txt -- -role target -accept text/uri-list
run "file to SetOnDropped" -role source -file $H/dragged.txt -- -role target -accept text/x-nothing
run "rejected" -role source -- -role target -accept text/x-nothing
run "with preview" -role source -preview -- -role target
# one process, two windows is not possible with the probe; one window, source above target
for f in A.pid B.pid; do [ -f $f ] && kill $(cat $f) 2>/dev/null; done
DISPLAY=:5 $BIN -title S -x 0 -role both -actions 3 > S.log 2>&1 & echo $! > S.pid; sleep 2.5
./drag.sh 300 150 300 500; ./drag.sh 300 500 300 150; ./drag.sh 300 150 300 500
echo "=== own window x2 (+1 from target): $(grep -E 'SOURCE (MOUSEDOWN|FINISHED)|DROPPED' S.log | sed 's/.*SOURCE //;s/.*TARGET-S //' | cut -c1-40 | tr '\n' ' ')"
kill $(cat S.pid) 2>/dev/null
