#!/bin/bash
H=${H:-/tmp/fyne-dnd-harness}
# fresh.sh: restart sway and the virtual pointer for a clean test
bash $H/start-sway.sh > /dev/null || exit 1
bash $H/start-vptr.sh
