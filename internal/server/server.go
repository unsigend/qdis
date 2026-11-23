// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

// Package server implements the TCP accept loop and single-threaded command executor.
//
// Concurrency is multiple-producer, single-consumer: each connection goroutine
// parses RESP and enqueues jobs; one run goroutine executes against Store.
// Producers never touch Store. Sending on job.reply is the happens-before edge
// that publishes the write to the waiting producer.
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

const maxJobs = 64

const (
	jobCmd = iota
	jobExpire
)

// job is one unit of work for the executor.
type job struct {
	cmd   *cmds.Command
	reply chan error
	w     *resp.Writer
	kind  int
}

// Server is a Redis-protocol TCP server backed by a Store.
type Server struct {
	addr     string
	store    *store.Store
	jobs     chan job // many serve goroutines send; one run goroutine receives
	ctx      context.Context
	cancel   context.CancelFunc
	listener net.Listener
	mu       sync.Mutex // protects listener
}

// NewServer returns a Server that will listen on addr.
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

// serve handles one client connection: parse, enqueue, wait for reply, flush.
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

// run is the single consumer that executes jobs against store.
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

// expire enqueues an expire-cycle job about every 200ms.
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

// ListenAndServe listens on s.addr and serves connections until Close or error.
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

// Close cancels the server context and closes the listener.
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
