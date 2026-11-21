// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

// Package cmds implements the commands.
package cmds

import (
	"math"
	"strconv"

	"github.com/unsigend/qdis/internal/resp"
	"github.com/unsigend/qdis/internal/store"
)

// delCmd runs the DEL command.
func (c *Command) delCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) < 1 {
		return badArgErr(w, "del")
	}
	n := st.DeleteMany(c.Args...)
	return w.WriteInt(int64(n))
}

// existsCmd runs the EXISTS command.
func (c *Command) existsCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) < 1 {
		return badArgErr(w, "exists")
	}
	n := st.Exists(c.Args...)
	return w.WriteInt(int64(n))
}

// typeCmd runs the TYPE command.
func (c *Command) typeCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) != 1 {
		return badArgErr(w, "type")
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
		return badArgErr(w, "dbsize")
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
		return badArgErr(w, "keys")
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

// expireCmd runs the EXPIRE command.
func (c *Command) expireCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) != 2 {
		return badArgErr(w, "expire")
	}

	if !checkInt(c.Args[1]) {
		return w.WriteError("ERR value is not an integer or out of range")
	}

	key := c.Args[0]
	seconds, err := strconv.ParseInt(c.Args[1], 10, 64)
	if err != nil {
		return w.WriteError("ERR value is not an integer or out of range")
	}

	if seconds > math.MaxInt64/1000 {
		return w.WriteError("ERR value is not an integer or out of range")
	}

	return w.WriteInt(int64(st.SetExpire(key, seconds*1000)))
}

// pexpireCmd runs the PEXPIRE command.
func (c *Command) pexpireCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) != 2 {
		return badArgErr(w, "pexpire")
	}

	if !checkInt(c.Args[1]) {
		return w.WriteError("ERR value is not an integer or out of range")
	}
	key := c.Args[0]
	ms, err := strconv.ParseInt(c.Args[1], 10, 64)
	if err != nil {
		return w.WriteError("ERR value is not an integer or out of range")
	}

	return w.WriteInt(int64(st.SetExpire(key, ms)))
}

// ttlCmd runs the TTL command.
func (c *Command) ttlCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) != 1 {
		return badArgErr(w, "ttl")
	}
	ms := st.GetExpire(c.Args[0])
	if ms < 0 {
		return w.WriteInt(ms)
	}
	return w.WriteInt(ms / 1000)
}

// pttlCmd runs the PTTL command.
func (c *Command) pttlCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) != 1 {
		return badArgErr(w, "pttl")
	}
	return w.WriteInt(st.GetExpire(c.Args[0]))
}

// persistCmd runs the PERSIST command.
func (c *Command) persistCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) != 1 {
		return badArgErr(w, "persist")
	}
	return w.WriteInt(int64(st.ClearExpire(c.Args[0])))
}
