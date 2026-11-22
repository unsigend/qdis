// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

// Package cmds implements the commands.
package cmds

import (
	"errors"
	"strconv"

	"github.com/unsigend/qdis/internal/deque"
	"github.com/unsigend/qdis/internal/resp"
	"github.com/unsigend/qdis/internal/store"
)

// lpushCmd runs the LPUSH command.
func (c *Command) lpushCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) < 2 {
		return badArgErr(w, "lpush")
	}
	n, err := st.ListPush(c.Args[0], store.OrderLeft, c.Args[1:]...)
	if err != nil {
		if errors.Is(err, store.ErrWrongType) {
			return wrongTypeErr(w)
		}
		return err
	}
	return w.WriteInt(int64(n))
}

// rpushCmd runs the RPUSH command.
func (c *Command) rpushCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) < 2 {
		return badArgErr(w, "rpush")
	}
	n, err := st.ListPush(c.Args[0], store.OrderRight, c.Args[1:]...)
	if err != nil {
		if errors.Is(err, store.ErrWrongType) {
			return wrongTypeErr(w)
		}
		return err
	}
	return w.WriteInt(int64(n))
}

// lpopCmd runs the LPOP command.
func (c *Command) lpopCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) != 1 {
		return badArgErr(w, "lpop")
	}

	value, err := st.ListPop(c.Args[0], store.OrderLeft)
	if err != nil {
		if errors.Is(err, store.ErrKeyNotFound) {
			return w.WriteBulk(nil)
		}
		if errors.Is(err, store.ErrWrongType) {
			return wrongTypeErr(w)
		}
		if errors.Is(err, deque.ErrEmpty) {
			return w.WriteBulk(nil)
		}
		return err
	}
	return w.WriteBulk([]byte(value))
}

// rpopCmd runs the RPOP command.
func (c *Command) rpopCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) != 1 {
		return badArgErr(w, "rpop")
	}

	value, err := st.ListPop(c.Args[0], store.OrderRight)
	if err != nil {
		if errors.Is(err, store.ErrKeyNotFound) {
			return w.WriteBulk(nil)
		}
		if errors.Is(err, store.ErrWrongType) {
			return wrongTypeErr(w)
		}
		if errors.Is(err, deque.ErrEmpty) {
			return w.WriteBulk(nil)
		}
		return err
	}
	return w.WriteBulk([]byte(value))
}

// llenCmd runs the LLEN command.
func (c *Command) llenCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) != 1 {
		return badArgErr(w, "llen")
	}
	n, err := st.ListLen(c.Args[0])
	if err != nil {
		if errors.Is(err, store.ErrKeyNotFound) {
			return w.WriteInt(0)
		}
		if errors.Is(err, store.ErrWrongType) {
			return wrongTypeErr(w)
		}
		return err
	}
	return w.WriteInt(int64(n))
}

// lrangeCmd runs the LRANGE command.
func (c *Command) lrangeCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) != 3 {
		return badArgErr(w, "lrange")
	}
	if !checkInt(c.Args[1]) || !checkInt(c.Args[2]) {
		return badIntErr(w)
	}
	start, err := strconv.Atoi(c.Args[1])
	if err != nil {
		return badIntErr(w)
	}
	stop, err := strconv.Atoi(c.Args[2])
	if err != nil {
		return badIntErr(w)
	}
	values, err := st.ListRange(c.Args[0], start, stop)
	if err != nil {
		if errors.Is(err, store.ErrKeyNotFound) {
			return w.WriteArray(0)
		}
		if errors.Is(err, store.ErrWrongType) {
			return wrongTypeErr(w)
		}
		return err
	}

	err = w.WriteArray(len(values))
	if err != nil {
		return err
	}
	for _, value := range values {
		err = w.WriteBulk([]byte(value))
		if err != nil {
			return err
		}
	}
	return nil
}
