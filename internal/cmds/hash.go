// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

package cmds

import (
	"errors"

	"github.com/unsigend/qdis/internal/resp"
	"github.com/unsigend/qdis/internal/store"
)

// hsetCmd runs the HSET command.
func (c *Command) hsetCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) < 3 {
		return badArgErr(w, "hset")
	}
	if len(c.Args[1:])%2 != 0 {
		return badArgErr(w, "hset")
	}
	key := c.Args[0]
	pairs := c.Args[1:]
	added, err := st.HashSet(key, pairs...)
	if err != nil {
		if errors.Is(err, store.ErrWrongType) {
			return wrongTypeErr(w)
		}
		return err
	}
	return w.WriteInt(int64(added))
}

// hgetCmd runs the HGET command.
func (c *Command) hgetCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) != 2 {
		return badArgErr(w, "hget")
	}
	key := c.Args[0]
	field := c.Args[1]
	value, err := st.HashGet(key, field)
	if err != nil {
		if errors.Is(err, store.ErrKeyNotFound) {
			return w.WriteBulk(nil)
		}
		if errors.Is(err, store.ErrWrongType) {
			return wrongTypeErr(w)
		}
		return err
	}
	return w.WriteBulk([]byte(value))
}

// hdelCmd runs the HDEL command.
func (c *Command) hdelCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) < 2 {
		return badArgErr(w, "hdel")
	}
	n, err := st.HashDelete(c.Args[0], c.Args[1:]...)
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

// hlenCmd runs the HLEN command.
func (c *Command) hlenCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) != 1 {
		return badArgErr(w, "hlen")
	}
	n, err := st.HashLen(c.Args[0])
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

// hgetallCmd runs the HGETALL command.
func (c *Command) hgetallCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) != 1 {
		return badArgErr(w, "hgetall")
	}
	items, err := st.HashGetAll(c.Args[0])
	if err != nil {
		if errors.Is(err, store.ErrKeyNotFound) {
			return w.WriteArray(0)
		}
		if errors.Is(err, store.ErrWrongType) {
			return wrongTypeErr(w)
		}
		return err
	}
	if err := w.WriteArray(len(items)); err != nil {
		return err
	}
	for _, item := range items {
		if err := w.WriteBulk([]byte(item)); err != nil {
			return err
		}
	}
	return nil
}
