//go:build !mygo_noinspector && mygo_automation_manual

package automation

import (
	"errors"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/surface"
)

// Listen starts the automation listener without reading MYGO_AUTOMATION.
// The caller must validate path and call Listen once before running the app
// or creating any windows. This is available only in manual automation builds.
func Listen(path string) error {
	if path == "" {
		return errors.New("mygo: automation: empty endpoint")
	}
	a := newApp()
	if err := a.startListening(path); err != nil {
		return err
	}
	surface.Automate = a.attached
	mygo.App.WhenReady(func() { close(a.ready) })
	return nil
}
