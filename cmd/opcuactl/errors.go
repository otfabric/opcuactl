// SPDX-License-Identifier: MIT

package opcuactl

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"syscall"

	uaerrors "github.com/otfabric/go-opcua/errors"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/opcuactl/internal/conn"
)

// Process exit codes: the organisation table (docs/exitcodes.md).
const (
	exitOK           = 0
	exitFindings     = 1 // the command completed and the result reports a problem
	exitUsage        = 2
	exitInvalidInput = 3
	exitTransport    = 4
	exitTimeout      = 5
	exitProtocol     = 6
	exitPartial      = 7
	exitUnsupported  = 8
	exitPermission   = 9
	exitSafety       = 13  // a change of a server nobody confirmed
	exitInterrupted  = 130 // 128 + SIGINT, as a shell reports it
)

// exitError wraps an error with a specific exit code.
type exitError struct {
	code int
	err  error
}

func (e *exitError) Error() string { return e.err.Error() }
func (e *exitError) Unwrap() error { return e.err }

// ExitCode returns the exit code for the error. An error without a code is
// a rejected command line or flag value: exitUsage.
func ExitCode(err error) int {
	if err == nil {
		return exitOK
	}
	var ee *exitError
	if errors.As(err, &ee) {
		return ee.code
	}
	return refine(exitUsage, err)
}

// exitCode gives err the code a command chose, or the more specific one that
// refine finds in err.
func exitCode(code int, err error) error {
	if err == nil {
		return nil
	}
	return &exitError{code: refine(code, err), err: err}
}

func exitCodef(code int, format string, args ...interface{}) error {
	return exitCode(code, fmt.Errorf(format, args...))
}

// refine returns the exit code of what err says happened, code when it says
// nothing more specific. A partial result and findings stay as they are.
func refine(code int, err error) int {
	if code == exitPartial || code == exitFindings {
		return code
	}
	var (
		pe *fs.PathError
		fe *conn.FileError
	)
	switch {
	case errors.Is(err, context.Canceled):
		return exitInterrupted
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, ua.StatusBadTimeout):
		return exitTimeout
	case errors.Is(err, ua.StatusBadServiceUnsupported):
		return exitUnsupported
	case errors.Is(err, ua.StatusBadUserAccessDenied), errors.Is(err, fs.ErrPermission):
		return exitPermission
	case code == exitUsage && errors.As(err, &pe), errors.As(err, &fe):
		return exitInvalidInput
	case code == exitProtocol && connectionLost(err):
		return exitTransport
	}
	return code
}

// connectionLost reports whether a service failed because the connection
// went away, which says nothing about what the server would have answered.
func connectionLost(err error) bool {
	// A failed read or write of a socket, whatever the platform calls it:
	// Windows has its own codes (WSAECONNABORTED), which are not the ones of
	// package syscall.
	var op *net.OpError
	if errors.As(err, &op) {
		return true
	}
	for _, target := range []error{
		io.EOF,
		net.ErrClosed,
		syscall.ECONNRESET,
		syscall.EPIPE,
		uaerrors.ErrSecureChannelClosed,
		uaerrors.ErrNotConnected,
		ua.StatusBadConnectionClosed,
		ua.StatusBadSecureChannelClosed,
		ua.StatusBadServerNotConnected,
	} {
		if errors.Is(err, target) {
			return true
		}
	}
	return false
}
