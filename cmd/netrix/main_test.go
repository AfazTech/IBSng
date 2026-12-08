package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCLI(t *testing.T) {
	for _, tc := range []struct {
		args []string
		code int
		text string
	}{
		{nil, 0, "Usage:"},
		{[]string{"help"}, 0, "Usage:"},
		{[]string{"help", "extra"}, 2, "unexpected arguments"},
		{[]string{"serve", "--help"}, 0, "Usage of serve"},
		{[]string{"serve", "--unknown"}, 2, "flag provided but not defined"},
		{[]string{"version"}, 0, "Netrix development"},
		{[]string{"version", "extra"}, 2, "unexpected arguments"},
		{[]string{"serve", "--listen", "0.0.0.0:8080"}, 2, "loopback"},
		{[]string{"serve", "extra"}, 2, "unexpected arguments"},
		{[]string{"unknown"}, 2, "Usage:"},
	} {
		var out, errOut bytes.Buffer
		if got := run(context.Background(), tc.args, &out, &errOut); got != tc.code {
			t.Errorf("%v: exit %d, want %d", tc.args, got, tc.code)
		}
		if !strings.Contains(out.String()+errOut.String(), tc.text) {
			t.Errorf("%v: missing %q", tc.args, tc.text)
		}
	}
}

func TestConfiguredServe(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	// Choose an available loopback address, then release it for the CLI.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := ln.Addr().String()
	_ = ln.Close()
	logDir := filepath.Join(dir, "logs")
	payload, err := json.Marshal(map[string]any{
		"version": 1,
		"listen":  "127.0.0.1:0",
		"logging": map[string]any{"directory": logDir},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, payload, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var out, errOut bytes.Buffer
	done := make(chan int, 1)
	go func() { done <- run(ctx, []string{"serve", "--config", path, "--listen", address}, &out, &errOut) }()
	client := &http.Client{Timeout: 200 * time.Millisecond}
	deadline := time.Now().Add(3 * time.Second)
	for {
		resp, err := client.Get("http://" + address + "/health/live?token=secret-canary")
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode != 200 {
				t.Fatalf("status %d", resp.StatusCode)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("configured listener did not start")
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	select {
	case code := <-done:
		if code != 0 {
			t.Fatalf("exit %d: %s", code, errOut.String())
		}
	case <-time.After(7 * time.Second):
		t.Fatal("server did not stop")
	}
	for name, want := range map[string]string{"app.log": "http.stopped", "api-access.log": "http.request"} {
		data, err := os.ReadFile(filepath.Join(logDir, name))
		if err != nil || !bytes.Contains(data, []byte(want)) || bytes.Contains(data, []byte("secret-canary")) {
			t.Fatalf("%s: expected safe log event, err %v", name, err)
		}
	}
}

func TestServeErrors(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	var out, errOut bytes.Buffer
	if code := run(context.Background(), []string{"serve", "--config", path}, &out, &errOut); code != 2 {
		t.Fatalf("missing config exit %d", code)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	if code := run(context.Background(), []string{"serve", "--listen", ln.Addr().String()}, &out, &errOut); code != 1 {
		t.Fatalf("occupied port exit %d", code)
	}
	// A regular file cannot act as the log directory.
	if err := os.WriteFile(path, []byte(fmt.Sprintf("{\"logging\":{\"directory\":%q}}", path)), 0600); err != nil {
		t.Fatal(err)
	}
	if code := run(context.Background(), []string{"serve", "--config", path}, &out, &errOut); code != 1 {
		t.Fatalf("invalid log directory exit %d", code)
	}
}
