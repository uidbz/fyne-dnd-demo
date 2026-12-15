#!/bin/bash
H=${H:-/tmp/fyne-dnd-harness}
# drag.sh X1 Y1 X2 Y2 : press at X1,Y1, glide to X2,Y2, release
mx=$(( ($1+$3)/2 )); my=$(( ($2+$4)/2 ))
printf "abs $1 $2\nsleep 200\ndown\nsleep 100\nglide $1 $2 $mx $my 10 30\nglide $mx $my $3 $4 15 30\nsleep 300\nup\nsleep 800\n" > $H/vptr.fifo
sleep 3
