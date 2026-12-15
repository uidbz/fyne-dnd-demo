#!/bin/bash
# setup.sh: build the harness into $H (default /tmp/fyne-dnd-harness).
# Needs: sway, wayland-scanner, gcc and the libwayland, libX11 development files;
# Xephyr for the X11 scenarios, firefox and foot for the interoperability checks.
set -e
H=${H:-/tmp/fyne-dnd-harness}
SRC=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$H"

# the virtual pointer client
wayland-scanner client-header "$SRC/vptr/wlr-virtual-pointer-unstable-v1.xml" "$H/vp.h"
wayland-scanner private-code "$SRC/vptr/wlr-virtual-pointer-unstable-v1.xml" "$H/vp.c"
gcc -O1 -I"$H" -o "$H/vptr" "$SRC/vptr/vptr.c" "$H/vp.c" $(pkg-config --cflags --libs wayland-client)

# the probe application, for Wayland and X11
(cd "$SRC/.." && go build -tags wayland -o "$H/probe-wl" ./harness/probe && go build -tags x11 -o "$H/probe-x11" ./harness/probe)

# scripts, configuration and test data
cp "$SRC"/*.sh "$SRC/sway.conf" "$SRC/page.html" "$H/"
echo "hello file" > "$H/dragged.txt"
mkdir -p "$H/ffprof"
cat > "$H/ffprof/user.js" <<'PREFS'
user_pref("browser.shell.checkDefaultBrowser", false);
user_pref("browser.startup.homepage_override.mstone", "ignore");
user_pref("datareporting.policy.dataSubmissionEnabled", false);
user_pref("toolkit.telemetry.reportingpolicy.firstRun", false);
user_pref("browser.aboutwelcome.enabled", false);
user_pref("browser.dom.window.dump.enabled", true);
PREFS
echo "Harness ready in $H"
