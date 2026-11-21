// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

// Package cmds implements the commands.
package cmds

import (
	"github.com/unsigend/qdis/internal/resp"
	"github.com/unsigend/qdis/internal/store"
)

// pingCmd runs the PING command.
func (c *Command) pingCmd(w *resp.Writer, _ *store.Store) error {
	if len(c.Args) == 0 {
		return w.WriteString("PONG")
	}
	if len(c.Args) > 1 {
		return c.badArgErr(w, "ping")
	}
	return w.WriteBulk([]byte(c.Args[0]))
}

// echoCmd runs the ECHO command.
func (c *Command) echoCmd(w *resp.Writer, _ *store.Store) error {
	if len(c.Args) != 1 {
		return c.badArgErr(w, "echo")
	}
	return w.WriteBulk([]byte(c.Args[0]))
}

// quitCmd runs the QUIT command.
func (c *Command) quitCmd(w *resp.Writer, _ *store.Store) error {
	if err := w.WriteString("OK"); err != nil {
		return err
	}
	return ErrQuit
}
