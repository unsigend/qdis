// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

// Package cmds implements the commands.
package cmds

import (
	"errors"
	"strconv"
	"strings"

	"github.com/unsigend/qdis/internal/resp"
	"github.com/unsigend/qdis/internal/store"
)

// setCmd runs the SET command.
func (c *Command) setCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) != 2 {
		return c.badArgErr(w, "set")
	}
	st.Set(c.Args[0], c.Args[1])
	return w.WriteString("OK")
}

// getCmd runs the GET command.
func (c *Command) getCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) != 1 {
		return c.badArgErr(w, "get")
	}
	v, err := st.Get(c.Args[0])
	if err != nil {
		return w.WriteBulk(nil)
	}
	return w.WriteBulk([]byte(v))
}

// incrCmd runs the INCR command.
func (c *Command) incrCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) != 1 {
		return c.badArgErr(w, "incr")
	}
	n, err := st.Incr(c.Args[0], 1)
	if err != nil {
		if errors.Is(err, store.ErrNotInt) {
			return w.WriteError("ERR value is not an integer or out of range")
		}
		if errors.Is(err, store.ErrOverflow) {
			return w.WriteError("ERR increment or decrement would overflow")
		}
		return err
	}
	return w.WriteInt(n)
}

// incrbyCmd runs the INCRBY command.
func (c *Command) incrbyCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) != 2 {
		return c.badArgErr(w, "incrby")
	}

	// check if the value is a valid integer
	// +8, 08, -08, 008, etc. are invalid
	if strings.HasPrefix(c.Args[1], "+") ||
		(len(c.Args[1]) > 1 && c.Args[1][0] == '0') ||
		(len(c.Args[1]) > 1 && c.Args[1][0] == '-' && c.Args[1][1] == '0') {
		return w.WriteError("ERR value is not an integer or out of range")
	}

	delta, err := strconv.ParseInt(c.Args[1], 10, 64)
	if err != nil {
		return w.WriteError("ERR value is not an integer or out of range")
	}
	n, err := st.Incr(c.Args[0], delta)
	if err != nil {
		if errors.Is(err, store.ErrNotInt) {
			return w.WriteError("ERR value is not an integer or out of range")
		}
		if errors.Is(err, store.ErrOverflow) {
			return w.WriteError("ERR increment or decrement would overflow")
		}
		return err
	}
	return w.WriteInt(n)
}

// appendCmd runs the APPEND command.
func (c *Command) appendCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) != 2 {
		return c.badArgErr(w, "append")
	}
	n, err := st.Append(c.Args[0], c.Args[1])
	if err != nil {
		return err
	}
	return w.WriteInt(int64(n))
}

// msetCmd runs the MSET command.
func (c *Command) msetCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) == 0 || len(c.Args)%2 != 0 {
		return c.badArgErr(w, "mset")
	}

	keys := make([]string, 0, len(c.Args)/2)
	values := make([]string, 0, len(c.Args)/2)

	for i := 0; i < len(c.Args); i += 2 {
		keys = append(keys, c.Args[i])
		values = append(values, c.Args[i+1])
	}

	// must succeed
	err := st.SetMany(keys, values)
	if err != nil {
		return err
	}

	return w.WriteString("OK")
}

// mgetCmd runs the MGET command.
func (c *Command) mgetCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) == 0 {
		return c.badArgErr(w, "mget")
	}
	values, exists := st.GetMany(c.Args...)

	err := w.WriteArray(len(values))
	if err != nil {
		return err
	}

	for i, value := range values {
		if exists[i] {
			err = w.WriteBulk([]byte(value))
			if err != nil {
				return err
			}
		} else {
			err = w.WriteBulk(nil)
			if err != nil {
				return err
			}
		}
	}
	return nil
}
