// vptr: drive a wlroots virtual pointer from stdin commands.
//   abs X Y      move to output coordinates (1280x720 extent)
//   down / up    press / release the left button
//   rdown / rup  right button
//   sleep MS
//   glide X1 Y1 X2 Y2 STEPS MS   move in steps with MS between
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include <unistd.h>
#include <wayland-client.h>
#include "vp.h"

static struct zwlr_virtual_pointer_manager_v1 *mgr;
static struct wl_seat *seat;

static void global(void *d, struct wl_registry *r, uint32_t name, const char *iface, uint32_t v) {
	if (strcmp(iface, zwlr_virtual_pointer_manager_v1_interface.name) == 0)
		mgr = wl_registry_bind(r, name, &zwlr_virtual_pointer_manager_v1_interface, 1);
	else if (strcmp(iface, wl_seat_interface.name) == 0 && !seat)
		seat = wl_registry_bind(r, name, &wl_seat_interface, 1);
}
static void global_remove(void *d, struct wl_registry *r, uint32_t name) {}
static const struct wl_registry_listener reg = {global, global_remove};

static uint32_t now(void) {
	struct timespec ts; clock_gettime(CLOCK_MONOTONIC, &ts);
	return ts.tv_sec * 1000 + ts.tv_nsec / 1000000;
}

int main(void) {
	struct wl_display *dpy = wl_display_connect(NULL);
	if (!dpy) { fprintf(stderr, "no display\n"); return 1; }
	struct wl_registry *r = wl_display_get_registry(dpy);
	wl_registry_add_listener(r, &reg, NULL);
	wl_display_roundtrip(dpy);
	if (!mgr) { fprintf(stderr, "no virtual pointer manager\n"); return 1; }
	struct zwlr_virtual_pointer_v1 *p = zwlr_virtual_pointer_manager_v1_create_virtual_pointer(mgr, seat);
	wl_display_roundtrip(dpy);
	printf("ready\n"); fflush(stdout);

	char line[256];
	while (fgets(line, sizeof line, stdin)) {
		int x, y, x2, y2, steps, ms;
		if (sscanf(line, "abs %d %d", &x, &y) == 2) {
			zwlr_virtual_pointer_v1_motion_absolute(p, now(), x, y, 1280, 720);
			zwlr_virtual_pointer_v1_frame(p);
		} else if (sscanf(line, "glide %d %d %d %d %d %d", &x, &y, &x2, &y2, &steps, &ms) == 6) {
			for (int i = 1; i <= steps; i++) {
				zwlr_virtual_pointer_v1_motion_absolute(p, now(), x + (x2 - x) * i / steps, y + (y2 - y) * i / steps, 1280, 720);
				zwlr_virtual_pointer_v1_frame(p);
				wl_display_flush(dpy);
				usleep(ms * 1000);
			}
		} else if (strncmp(line, "down", 4) == 0 || strncmp(line, "up", 2) == 0) {
			zwlr_virtual_pointer_v1_button(p, now(), 0x110, line[0] == 'd');
			zwlr_virtual_pointer_v1_frame(p);
		} else if (strncmp(line, "rdown", 5) == 0 || strncmp(line, "rup", 3) == 0) {
			zwlr_virtual_pointer_v1_button(p, now(), 0x111, line[1] == 'd');
			zwlr_virtual_pointer_v1_frame(p);
		} else if (sscanf(line, "sleep %d", &ms) == 1) {
			wl_display_flush(dpy);
			usleep(ms * 1000);
		}
		wl_display_roundtrip(dpy);
		printf("ok %s", line); fflush(stdout);
	}
	return 0;
}
