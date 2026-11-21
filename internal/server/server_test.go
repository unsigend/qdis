// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

package server

import (
	"context"
	"io"
	"net"
	"runtime"
	"testing"
	"time"

	"github.com/unsigend/qdis/internal/store"
)

func TestServePipeline(t *testing.T) {
	c1, c2 := net.Pipe()
	jobs := make(chan job, maxJobs)
	st := store.NewStore()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(func() {
		cancel()
		if err := c1.Close(); err != nil {
			t.Errorf("close c1: %v", err)
		}
		if err := c2.Close(); err != nil {
			t.Errorf("close c2: %v", err)
		}
	})
	go run(ctx, jobs, st)
	if err := c1.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := c2.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}

	go func() {
		if err := serve(context.Background(), c2, jobs); err != nil {
			return
		}
	}()

	want := "+PONG\r\n$1\r\nx\r\n"
	gotc := make(chan []byte, 1)
	errc := make(chan error, 1)
	go func() {
		buf := make([]byte, len(want))
		_, err := io.ReadFull(c1, buf)
		if err != nil {
			errc <- err
			return
		}
		gotc <- buf
	}()

	in := "*1\r\n$4\r\nPING\r\n*2\r\n$4\r\nECHO\r\n$1\r\nx\r\n"
	if _, err := c1.Write([]byte(in)); err != nil {
		t.Fatal(err)
	}

	select {
	case err := <-errc:
		t.Fatalf("read: %v", err)
	case got := <-gotc:
		if string(got) != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timeout")
	}
}

func waitAddr(t *testing.T, s *Server) string {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		s.mu.Lock()
		ln := s.listener
		s.mu.Unlock()
		if ln != nil {
			return ln.Addr().String()
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("listener not ready")
	return ""
}

func TestListenAndServeClose(t *testing.T) {
	runtime.GC()
	before := runtime.NumGoroutine()

	s := NewServer("127.0.0.1:0", store.NewStore())
	serveErr := make(chan error, 1)
	go func() {
		serveErr <- s.ListenAndServe()
	}()

	addr := waitAddr(t, s)
	c, err := net.DialTimeout("tcp", addr, time.Second)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	if err := c.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Write([]byte("*1\r\n$4\r\nPING\r\n")); err != nil {
		t.Fatalf("write PING: %v", err)
	}
	got := make([]byte, 7)
	if _, err := io.ReadFull(c, got); err != nil {
		t.Fatalf("read PONG: %v", err)
	}
	if string(got) != "+PONG\r\n" {
		t.Fatalf("got %q, want +PONG", got)
	}
	if err := c.Close(); err != nil {
		t.Fatalf("close client: %v", err)
	}

	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	select {
	case err := <-serveErr:
		if err != nil {
			t.Fatalf("ListenAndServe: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("ListenAndServe did not return")
	}

	c2, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
	if err == nil {
		_ = c2.Close()
		t.Fatal("port still accepting")
	}

	const slack = 8
	deadline := time.Now().Add(2 * time.Second)
	for {
		runtime.GC()
		n := runtime.NumGoroutine()
		if n <= before+slack {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("goroutine leak: before=%d after=%d slack=%d", before, n, slack)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
