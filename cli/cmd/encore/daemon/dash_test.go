package daemon

import (
	"errors"
	"testing"
	"time"

	"encr.dev/cli/daemon/engine/trace2/sqlite"
	"encr.dev/cli/daemon/run"
)

// A dashboard that cannot listen must not end the daemon, and with it every
// command the daemon is serving.
func TestServeDashKeepsDaemonWhenPortIsTaken(t *testing.T) {
	ln := &retryingTCPListener{
		component:     "dashboard",
		doneListening: make(chan struct{}),
		listenErr:     errors.New("bind: address already in use"),
		cancel:        func() {},
	}
	ln.ctx = t.Context()
	close(ln.doneListening)

	exit := make(chan error, 1)
	d := &Daemon{Dash: ln, RunMgr: &run.Manager{}, Trace: sqlite.New(nil), exit: exit}
	done := make(chan struct{})
	go func() {
		defer close(done)
		d.serveDash()
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("serveDash did not return")
	}
	select {
	case err := <-exit:
		t.Fatalf("daemon told to exit: %v", err)
	default:
	}
}
