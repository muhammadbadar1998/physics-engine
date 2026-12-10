//go:build linux

package main

import "os"

func init() {
	// Ebitengine's Linux backend creates an X11 window (via XWayland on Wayland
	// desktops) and passes the X11 Display* to Mesa's eglGetDisplay. If
	// EGL_PLATFORM is "wayland" (or unset while WAYLAND_DISPLAY is set), Mesa
	// treats the X11 pointer as a wl_display* and segfaults in eglInitialize.
	if os.Getenv("DISPLAY") == "" {
		return
	}
	p := os.Getenv("EGL_PLATFORM")
	if p == "wayland" || (p == "" && os.Getenv("WAYLAND_DISPLAY") != "") {
		_ = os.Setenv("EGL_PLATFORM", "x11")
	}
}
