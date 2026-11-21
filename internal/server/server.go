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

// job is one command for the executor.
type job struct {
	cmd   *cmds.Command
	reply chan error
	w     *resp.Writer
}

// Server is the qdis server.
type Server struct {
	addr   string
	store  *store.Store
	jobs   chan job        // many serve goroutines send, one run goroutine receives
	ctx    context.Context // context for the server
	cancel context.CancelFunc
}

// NewServer creates a new server.
func NewServer(addr string, store *store.Store) *Server {
	ctx, cancel := context.WithCancel(context.Background())
	return &Server{
		addr:   addr,
		store:  store,
		jobs:   make(chan job, maxJobs),
		ctx:    ctx,
		cancel: cancel,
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

		job := job{cmd: cmd, reply: make(chan error, 1), w: w}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case jobs <- job:
		}

		select {
		case reply := <-job.reply:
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
func run(jobs chan job, store *store.Store) {
	for job := range jobs {
		if err := job.cmd.RunCommand(job.w, store); err != nil {
			job.reply <- err
			continue
		}
		job.reply <- nil
	}
}

// ListenAndServe listens on the TCP network address s.addr
// and serves requests to the server.
func (s *Server) ListenAndServe() error {
	listener, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}

	defer func() {
		if err := listener.Close(); err != nil {
			log.Printf("failed to close listener: %v", err)
		}
	}()

	// One executor per server.
	go run(s.jobs, s.store)

	// Accept connections loop, one goroutine per-connection.
	for {
		conn, err := listener.Accept()
		if err != nil {
			return err
		}
		go func() {
			if err := serve(s.ctx, conn, s.jobs); err != nil {
				log.Printf("failed to serve connection: %v", err)
			}
		}()

	}
}
