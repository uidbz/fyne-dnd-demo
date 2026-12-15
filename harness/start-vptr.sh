#!/bin/bash
H=${H:-/tmp/fyne-dnd-harness}
# start-vptr.sh: keep one virtual pointer alive. Commands are written to $H/vptr.fifo,
# which is opened read-write so the pointer never sees the end of its input.
. $H/env
[ -f $H/vptr.pid ] && kill $(cat $H/vptr.pid) 2>/dev/null
rm -f $H/vptr.fifo; mkfifo $H/vptr.fifo
$H/vptr <> $H/vptr.fifo > $H/vptr.log 2>&1 &
echo $! > $H/vptr.pid
sleep 0.5
