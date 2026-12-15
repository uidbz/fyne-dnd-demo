#!/bin/bash
H=${H:-/tmp/fyne-dnd-harness}
# wl-matrix.sh BIN : Wayland drag and drop regression scenarios
BIN=${1:-$H/probe-wl}
cd "$H"
run() {
	name=$1; shift
	./fresh.sh; ./run-pair.sh $BIN "$@"; ./drag.sh 320 360 960 360; sleep 1.5
	echo "=== $name: $(grep -h -E 'SOURCE FINISHED|TARGET-B DROPPED|WINDOW ONDROPPED' A.log B.log | sed 's/^ *[0-9]*ms //' | tr '\n' ' ')"
	grep -h -E "not a valid|error|Fyne error" A.log B.log | grep -v libEGL | head -3
}
run "text copy" -role source -actions 3 -- -role target
run "move" -role source -actions 2 -- -role target
run "file" -role source -file $H/dragged.txt -- -role target -accept text/uri-list
run "file to SetOnDropped" -role source -file $H/dragged.txt -- -role target -accept text/x-nothing
run "rejected" -role source -- -role target -accept text/x-nothing
run "with preview" -role source -preview -- -role target
# own window, several drags in a row
./fresh.sh; . ./env; $BIN -title S -role both -actions 3 > S.log 2>&1 & echo $! > S.pid; sleep 3
./drag.sh 640 180 640 540; ./drag.sh 640 540 640 180; ./drag.sh 640 180 640 540; ./drag.sh 640 180 640 540
echo "=== own window x3 (+1 from target): $(grep -E 'SOURCE (MOUSEDOWN|FINISHED)' S.log | sed 's/.*SOURCE //' | tr '\n' ' ')"
grep -E "not a valid|error" S.log | grep -v libEGL | head -3
kill $(cat S.pid) 2>/dev/null
