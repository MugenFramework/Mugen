package cmd

import "os"

// clientQtEnvironment avoids the qt.qpa.plugin wayland warning when the desktop
// exports QT_QPA_PLATFORM=wayland but qtwayland is not installed.
// Set MUGEN_QT_USE_WAYLAND=1 to keep the session default.
func clientQtEnvironment(env []string) []string {
	if os.Getenv("MUGEN_QT_USE_WAYLAND") != "" {
		return env
	}
	out := make([]string, 0, len(env)+1)
	for _, e := range env {
		if len(e) > 18 && e[:18] == "QT_QPA_PLATFORM=" {
			continue
		}
		out = append(out, e)
	}
	out = append(out, "QT_QPA_PLATFORM=xcb")
	return out
}