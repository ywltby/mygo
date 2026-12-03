//go:build !mygo_noinspector && !mygo_automation_manual

package automation

import (
	"fmt"
	"os"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/surface"
)

// init listens on the socket MYGO_AUTOMATION names, if any, before any
// window opens, so that the content of every window of native UI comes to
// the plugin as it attaches.
func init() {
	if runtime.GOOS == "android" {
		// Android's host sets the environment after this package's init, as
		// the library has to load to run anything: the variable shows by the
		// time the app is ready, before any window opens.
		a := newApp()
		surface.Automate = a.attached
		mygo.App.WhenReady(func() {
			close(a.ready)
			if path := os.Getenv("MYGO_AUTOMATION"); path != "" {
				a.listen(path)
			}
		})
		return
	}
	path := os.Getenv("MYGO_AUTOMATION")
	if path == "" {
		return
	}
	a := newApp()
	if !a.listen(path) {
		return
	}
	surface.Automate = a.attached
	mygo.App.WhenReady(func() { close(a.ready) })
}

// listen serves requests on the socket at path, and reports whether it can.
func (a *app) listen(path string) bool {
	if err := a.startListening(path); err != nil {
		fmt.Fprintln(os.Stderr, "mygo: automation:", err)
		return false
	}
	return true
}
