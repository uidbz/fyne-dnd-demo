#!/bin/sh
H=${H:-/tmp/fyne-dnd-harness}
# Start a headless sway; prints WAYLAND_DISPLAY and SWAYSOCK to $H/env
cd "$H"
[ -f $H/sway.pid ] && kill $(cat $H/sway.pid) 2>/dev/null
sleep 0.3
before=$(ls $XDG_RUNTIME_DIR | grep '^wayland-[0-9]*$' | sort)
WLR_BACKENDS=headless WLR_LIBINPUT_NO_DEVICES=1 WLR_RENDERER=${WLR_RENDERER:-pixman} \
  sway --unsupported-gpu -c $H/sway.conf > $H/sway.log 2>&1 &
echo $! > $H/sway.pid
for i in $(seq 1 50); do
  after=$(ls $XDG_RUNTIME_DIR | grep '^wayland-[0-9]*$' | sort)
  new=$(comm -13 <(echo "$before") <(echo "$after") 2>/dev/null | head -1)
  sock=$(ls $XDG_RUNTIME_DIR/sway-ipc.*.$(cat $H/sway.pid).sock 2>/dev/null)
  if [ -n "$new" ] && [ -n "$sock" ]; then
    echo "export WAYLAND_DISPLAY=$new SWAYSOCK=$sock" > $H/env
    cat $H/env; exit 0
  fi
  sleep 0.1
done
echo "sway did not start"; tail -20 $H/sway.log; exit 1
