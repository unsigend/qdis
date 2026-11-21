// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

// Package cmds implements the commands.
package cmds

import (
	"github.com/unsigend/qdis/internal/resp"
	"github.com/unsigend/qdis/internal/store"
)

// delCmd runs the DEL command.
func (c *Command) delCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) < 1 {
		return c.badArgErr(w, "del")
	}
	n := st.DeleteMany(c.Args...)
	return w.WriteInt(int64(n))
}

// existsCmd runs the EXISTS command.
func (c *Command) existsCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) < 1 {
		return c.badArgErr(w, "exists")
	}
	n := st.Exists(c.Args...)
	return w.WriteInt(int64(n))
}

// typeCmd runs the TYPE command.
func (c *Command) typeCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) != 1 {
		return c.badArgErr(w, "type")
	}
	_, err := st.Get(c.Args[0])
	if err != nil {
		return w.WriteString("none")
	}
	return w.WriteString("string")
}

// dbsizeCmd runs the DBSIZE command.
func (c *Command) dbsizeCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) != 0 {
		return c.badArgErr(w, "dbsize")
	}
	return w.WriteInt(int64(st.Size()))
}

// flushdbCmd runs the FLUSHDB command.
func (c *Command) flushdbCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) != 0 {
		return w.WriteError("ERR syntax error")
	}
	st.Drop()
	return w.WriteString("OK")
}

// keysCmd runs the KEYS command.
func (c *Command) keysCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) != 1 {
		return c.badArgErr(w, "keys")
	}
	pattern := c.Args[0]
	keys, err := st.Keys(pattern)
	if err != nil {
		return w.WriteError("ERR invalid pattern")
	}
	err = w.WriteArray(len(keys))
	if err != nil {
		return err
	}
	for _, key := range keys {
		err = w.WriteBulk([]byte(key))
		if err != nil {
			return err
		}
	}
	return nil
}
