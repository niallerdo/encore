package cmdutil

import (
	"io"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"encr.dev/proto/encore/daemon"
)

// endedStream is a command stream that ends with err before any message.
type endedStream struct{ err error }

func (s endedStream) Recv() (*daemon.CommandMessage, error) { return nil, s.err }

type exitStream struct{ code int32 }

func (s exitStream) Recv() (*daemon.CommandMessage, error) {
	return &daemon.CommandMessage{Msg: &daemon.CommandMessage_Exit{Exit: &daemon.CommandExit{Code: s.code}}}, nil
}

func TestStreamEndingWithoutExitCode(t *testing.T) {
	// What a client reads when the daemon process exits mid-command.
	daemonGone := status.Error(codes.Unavailable, "error reading from server: EOF")
	tests := []struct {
		name           string
		err            error
		output, result int
	}{
		{"daemon exited", daemonGone, 1, 1},
		{"closed by the daemon", io.EOF, 0, 1},
		{"canceled", status.Error(codes.Canceled, "context canceled"), 0, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StreamCommandOutput(endedStream{tt.err}, nil); got != tt.output {
				t.Errorf("StreamCommandOutput = %d, want %d", got, tt.output)
			}
			if got := StreamCommandResult(endedStream{tt.err}, nil); got != tt.result {
				t.Errorf("StreamCommandResult = %d, want %d", got, tt.result)
			}
		})
	}
	for _, code := range []int32{0, 2} {
		if got := StreamCommandResult(exitStream{code}, nil); got != int(code) {
			t.Errorf("StreamCommandResult with exit %d = %d", code, got)
		}
	}
}
