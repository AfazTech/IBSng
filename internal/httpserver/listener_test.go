package httpserver

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestConnectionLimitSaturationRecoveryAndClose(t *testing.T) {
	raw, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	listener := limitConnections(raw, 1)
	t.Cleanup(func() { _ = listener.Close() })
	dial := func() net.Conn {
		t.Helper()
		conn, err := net.DialTimeout("tcp", listener.Addr().String(), 2*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		return conn
	}
	dial()
	first, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = first.Close() })
	secondClient := dial()
	second := acceptAsync(listener)
	select {
	case got := <-second:
		if got.conn != nil {
			_ = got.conn.Close()
		}
		t.Fatalf("saturated listener returned early: %v", got.err)
	case <-time.After(25 * time.Millisecond):
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	got := waitForAccept(t, second)
	if got.err != nil {
		t.Fatal(got.err)
	}
	t.Cleanup(func() { _ = got.conn.Close() })
	// An extra close of the first connection cannot release the second slot.
	_ = first.Close()
	if len(listener.slots) != 1 {
		t.Fatal("released another connection's slot")
	}
	listener.connState(got.conn, http.StateActive)
	third := acceptAsync(listener)
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	if got := waitForAccept(t, third); got.conn != nil || !errors.Is(got.err, net.ErrClosed) {
		t.Fatalf("saturated accept failed to unblock after close: %+v", got)
	}
	// A connection already delivered to HTTP remains usable for graceful drain.
	deadline := time.Now().Add(2 * time.Second)
	_ = secondClient.SetWriteDeadline(deadline)
	_ = got.conn.SetReadDeadline(deadline)
	if _, err := secondClient.Write([]byte("x")); err != nil {
		t.Fatal(err)
	}
	var data [1]byte
	if _, err := io.ReadFull(got.conn, data[:]); err != nil || data[0] != 'x' {
		t.Fatalf("connection interrupted by listener close: data %q, err %v", data, err)
	}
}

func TestServeDrainsWithClientStalledBeforeHeaders(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	result := make(chan error, 1)
	go func() {
		log := slog.New(slog.NewJSONHandler(io.Discard, nil))
		result <- Serve(ctx, listener, log, log)
	}()
	stalled, err := net.DialTimeout("tcp", listener.Addr().String(), 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = stalled.Close() })
	client := &http.Client{Timeout: 2 * time.Second}
	t.Cleanup(client.CloseIdleConnections)
	response, err := client.Get("http://" + listener.Addr().String() + "/health/live")
	if err != nil {
		t.Fatal(err)
	}
	_, readErr := io.Copy(io.Discard, response.Body)
	closeErr := response.Body.Close()
	if readErr != nil || closeErr != nil || response.StatusCode != http.StatusOK {
		t.Fatalf("normal request failed: status %d, read %v, close %v", response.StatusCode, readErr, closeErr)
	}
	cancel()
	select {
	case err := <-result:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("client awaiting headers delayed shutdown")
	}
	_ = stalled.SetReadDeadline(time.Now().Add(2 * time.Second))
	var data [1]byte
	if _, err := stalled.Read(data[:]); !errors.Is(err, io.EOF) {
		t.Fatalf("stalled socket should be closed: %v", err)
	}
}

func TestConnectionLimitClosesSocketAcceptedDuringListenerClose(t *testing.T) {
	client, server := net.Pipe()
	t.Cleanup(func() { _ = client.Close(); _ = server.Close() })
	raw := &acceptAfterClose{conn: server, entered: make(chan struct{}), closed: make(chan struct{})}
	listener := limitConnections(raw, 1)
	t.Cleanup(func() { _ = listener.Close() })
	result := acceptAsync(listener)
	select {
	case <-raw.entered:
	case <-time.After(2 * time.Second):
		t.Fatal("underlying accept did not start")
	}
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	if got := waitForAccept(t, result); got.conn != nil || !errors.Is(got.err, net.ErrClosed) {
		t.Fatalf("socket accepted during close escaped: %+v", got)
	}
	_ = client.SetReadDeadline(time.Now().Add(2 * time.Second))
	var data [1]byte
	if _, err := client.Read(data[:]); !errors.Is(err, io.EOF) || len(listener.slots) != 0 {
		t.Fatalf("closing listener leaked accepted socket or slot: %v, %d active", err, len(listener.slots))
	}
}

func TestConnectionLimitReleasesSlotOnAcceptError(t *testing.T) {
	raw, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	listener := limitConnections(raw, 1)
	t.Cleanup(func() { _ = listener.Close() })
	if err := raw.Close(); err != nil {
		t.Fatal(err)
	}
	if conn, err := listener.Accept(); conn != nil || !errors.Is(err, net.ErrClosed) || len(listener.slots) != 0 {
		t.Fatalf("failed accept retained its slot: %v, %d active", err, len(listener.slots))
	}
}

type acceptResult struct {
	conn net.Conn
	err  error
}

func acceptAsync(listener net.Listener) <-chan acceptResult {
	result := make(chan acceptResult, 1)
	go func() {
		conn, err := listener.Accept()
		result <- acceptResult{conn, err}
	}()
	return result
}

func waitForAccept(t *testing.T, result <-chan acceptResult) acceptResult {
	t.Helper()
	select {
	case got := <-result:
		return got
	case <-time.After(2 * time.Second):
		t.Fatal("accept did not return")
		return acceptResult{}
	}
}

// Models an underlying accept that obtains a socket before shutdown but does
// not deliver it to the wrapper until the underlying listener has been closed.
type acceptAfterClose struct {
	conn    net.Conn
	entered chan struct{}
	closed  chan struct{}
}

func (l *acceptAfterClose) Accept() (net.Conn, error) {
	close(l.entered)
	<-l.closed
	return l.conn, nil
}

func (l *acceptAfterClose) Close() error {
	close(l.closed)
	return nil
}

func (l *acceptAfterClose) Addr() net.Addr { return l.conn.LocalAddr() }
