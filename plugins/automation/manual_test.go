//go:build mygo_automation_manual && !mygo_noinspector

package automation

import (
	"errors"
	"net"
	"os"
	"os/exec"
	"testing"

	"github.com/egoist/mygo/internal/surface"
)

const manualTestChild = "MYGO_AUTOMATION_MANUAL_TEST_CHILD"

func TestManualSkipsAutomaticListener(t *testing.T) {
	if !runManualChild(t, "tcp:127.0.0.1:0") {
		return
	}
	if surface.Automate != nil {
		t.Fatal("MYGO_AUTOMATION installed the automation hook before explicit Listen")
	}
}

func TestManualListenStartsExplicitListener(t *testing.T) {
	if !runManualChild(t, "tcp:127.0.0.1:65536") {
		return
	}
	if err := Listen("tcp:127.0.0.1:0"); err != nil {
		t.Fatal(err)
	}
	if surface.Automate == nil {
		t.Fatal("Listen did not install the automation hook")
	}
}

func TestManualListenReturnsBindError(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	err = Listen("tcp:" + l.Addr().String())
	var op *net.OpError
	if !errors.As(err, &op) || op.Op != "listen" {
		t.Fatalf("Listen error = %v, want original listen error", err)
	}
	if surface.Automate != nil {
		t.Fatal("failed Listen installed the automation hook")
	}
}

func TestManualListenRejectsEmptyEndpoint(t *testing.T) {
	if err := Listen(""); err == nil {
		t.Fatal("Listen accepted an empty endpoint")
	}
	if surface.Automate != nil {
		t.Fatal("failed Listen installed the automation hook")
	}
}

// runManualChild returns true inside a fresh test process whose environment
// was set before package initialization. Port zero avoids filesystem writes.
func runManualChild(t *testing.T, endpoint string) bool {
	t.Helper()
	if os.Getenv(manualTestChild) == t.Name() {
		return true
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^"+t.Name()+"$")
	cmd.Env = append(os.Environ(), manualTestChild+"="+t.Name(), "MYGO_AUTOMATION="+endpoint)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("child test: %v\n%s", err, out)
	}
	return false
}
