// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

// Package server implements the qdis server.
package server

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"sync"
	"time"

	"github.com/unsigend/qdis/internal/cmds"
	"github.com/unsigend/qdis/internal/resp"
	"github.com/unsigend/qdis/internal/store"
)

// maxJobs is the maximum number of jobs that can be queued.
const maxJobs = 64

// Concurrency follows a multiple-producer, single-consumer pattern.
// ListenAndServe accepts connections and starts one serve goroutine per
// connection. Each serve goroutine is a producer: it parses RESP, sends a
// job on Server.jobs, waits on that job's reply channel, then flushes.
// Producers never touch Store.
//
// A single run goroutine is the consumer. It ranges Server.jobs, executes
// each command, and sends the result on job.reply. The send on reply is the
// happens-before that publishes the write to the waiting producer.

const (
	jobCmd = iota
	jobExpire
)

// job is one command for the executor.
type job struct {
	cmd   *cmds.Command
	reply chan error
	w     *resp.Writer
	kind  int
}

// Server is the qdis server.
type Server struct {
	addr     string
	store    *store.Store
	jobs     chan job        // many serve goroutines send, one run goroutine receives
	ctx      context.Context // context for the server
	cancel   context.CancelFunc
	listener net.Listener
	mu       sync.Mutex // protects listener
}

// NewServer creates a new server.
func NewServer(addr string, store *store.Store) *Server {
	ctx, cancel := context.WithCancel(context.Background())
	return &Server{
		addr:     addr,
		store:    store,
		jobs:     make(chan job, maxJobs),
		ctx:      ctx,
		cancel:   cancel,
		listener: nil,
		mu:       sync.Mutex{},
	}
}

// serve serves a single connection.
// It only reads and parses the command, the executor will run the command.
// Enqueues commands into the job queue and wait for the reply in the job's reply channel.
func serve(ctx context.Context, conn net.Conn, jobs chan job) error {
	defer func() {
		if err := conn.Close(); err != nil {
			log.Printf("failed to close connection: %v", err)
		}
	}()

	r := resp.NewReader(conn)
	w := resp.NewWriter(conn)

	for {
		rawcmd, err := r.ReadCmd()
		if err != nil {
			return err
		}

		cmd, err := cmds.NewCommandRaw(rawcmd)
		if err != nil {
			return err
		}

		j := job{cmd: cmd, reply: make(chan error, 1), w: w, kind: jobCmd}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case jobs <- j:
		}

		select {
		case reply := <-j.reply:
			if reply != nil {
				if errors.Is(reply, cmds.ErrInvalidCommand) {
					errstr := fmt.Sprintf("ERR unknown command '%s'", cmd.Name)
					if werr := w.WriteError(errstr); werr != nil {
						return werr
					}
				} else if errors.Is(reply, cmds.ErrQuit) {
					if ferr := w.Flush(); ferr != nil {
						return ferr
					}
					return nil
				} else {
					return reply
				}
			}
			if err := w.Flush(); err != nil {
				return err
			}
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// run runs the commands in the job queue.
func run(ctx context.Context, jobs chan job, store *store.Store) {
	for {
		select {
		case <-ctx.Done():
			return
		case j := <-jobs:
			switch j.kind {
			case jobCmd: // run the command
				if err := j.cmd.RunCommand(j.w, store); err != nil {
					j.reply <- err
					continue
				}
				j.reply <- nil
			case jobExpire: // do the expire cycle
				store.ExpireCycle()
			}
		}
	}
}

// expire runs the expire cycle every 200 microseconds.
func expire(ctx context.Context, jobs chan job) {
	ticker := time.NewTicker(time.Millisecond * 200)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			select {
			case <-ctx.Done():
				return
			case jobs <- job{kind: jobExpire}:
			}
		}
	}
}

// ListenAndServe listens on the TCP network address s.addr
// and serves requests to the server.
func (s *Server) ListenAndServe() error {
	listener, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}

	s.mu.Lock()
	s.listener = listener
	s.mu.Unlock()

	// One executor per server.
	go run(s.ctx, s.jobs, s.store)

	// One expire goroutine.
	go expire(s.ctx, s.jobs)

	// Accept connections loop, one goroutine per-connection.
	for {
		conn, err := listener.Accept()
		if err != nil {
			if s.ctx.Err() != nil {
				return nil
			}
			return err
		}
		go func() {
			if err := serve(s.ctx, conn, s.jobs); err != nil {
				log.Printf("failed to serve connection: %v", err)
			}
		}()

	}
}

// Close closes the server.
func (s *Server) Close() error {
	s.cancel()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.listener != nil {
		if err := s.listener.Close(); err != nil {
			return err
		}
		s.listener = nil
	}
	return nil
}
