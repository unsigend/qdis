// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

package cmds

import (
	"errors"

	"github.com/unsigend/qdis/internal/resp"
	"github.com/unsigend/qdis/internal/store"
)

// saddCmd runs the SADD command.
func (c *Command) saddCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) < 2 {
		return badArgErr(w, "sadd")
	}
	n, err := st.SetAdd(c.Args[0], c.Args[1:]...)
	if err != nil {
		if errors.Is(err, store.ErrWrongType) {
			return wrongTypeErr(w)
		}
		return err
	}
	return w.WriteInt(int64(n))
}

// sremCmd runs the SREM command.
func (c *Command) sremCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) < 2 {
		return badArgErr(w, "srem")
	}
	n, err := st.SetRemove(c.Args[0], c.Args[1:]...)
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

// sismemberCmd runs the SISMEMBER command.
func (c *Command) sismemberCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) != 2 {
		return badArgErr(w, "sismember")
	}
	ok, err := st.SetContains(c.Args[0], c.Args[1])
	if err != nil {
		if errors.Is(err, store.ErrKeyNotFound) {
			return w.WriteInt(0)
		}
		if errors.Is(err, store.ErrWrongType) {
			return wrongTypeErr(w)
		}
		return err
	}
	if ok {
		return w.WriteInt(1)
	}
	return w.WriteInt(0)
}

// scardCmd runs the SCARD command.
func (c *Command) scardCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) != 1 {
		return badArgErr(w, "scard")
	}
	n, err := st.SetSize(c.Args[0])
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

// smembersCmd runs the SMEMBERS command.
func (c *Command) smembersCmd(w *resp.Writer, st *store.Store) error {
	if len(c.Args) != 1 {
		return badArgErr(w, "smembers")
	}
	members, err := st.SetMembers(c.Args[0])
	if err != nil {
		if errors.Is(err, store.ErrKeyNotFound) {
			return w.WriteArray(0)
		}
		if errors.Is(err, store.ErrWrongType) {
			return wrongTypeErr(w)
		}
		return err
	}
	if err := w.WriteArray(len(members)); err != nil {
		return err
	}
	for _, member := range members {
		if err := w.WriteBulk([]byte(member)); err != nil {
			return err
		}
	}
	return nil
}
