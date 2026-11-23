// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

// Package cmds implements Redis command handlers over store and RESP.
package cmds

import (
	"errors"
	"fmt"
	"strings"

	"github.com/unsigend/qdis/internal/resp"
	"github.com/unsigend/qdis/internal/store"
)

// ErrInvalidCommand is returned when the command name is unknown.
var ErrInvalidCommand = errors.New("invalid command")

// ErrInvalidValue is returned when raw command bytes are empty or malformed.
var ErrInvalidValue = errors.New("invalid value")

// ErrQuit is returned when QUIT has been handled and the connection should close.
var ErrQuit = errors.New("quit")

// Command is a parsed Redis command name and arguments.
type Command struct {
	Name string
	Args []string
}

// NewCommand returns a Command with the given name and args.
func NewCommand(name string, args ...string) *Command {
	return &Command{
		Name: name,
		Args: args,
	}
}

// NewCommandRaw builds a Command from a RESP array of bulk strings.
// raw[0] is the command name; the rest are arguments.
func NewCommandRaw(raw [][]byte) (*Command, error) {
	if len(raw) == 0 {
		return nil, ErrInvalidValue
	}
	var cmd Command
	cmd.Name = string(raw[0])
	cmd.Args = make([]string, len(raw)-1)
	for i := 1; i < len(raw); i++ {
		cmd.Args[i-1] = string(raw[i])
	}
	return &cmd, nil
}

// cmdtable maps uppercase command names to handlers.
var cmdtable = map[string]func(*Command, *resp.Writer, *store.Store) error{
	// connection commands
	"PING": (*Command).pingCmd,
	"ECHO": (*Command).echoCmd,
	"QUIT": (*Command).quitCmd,

	// generic commands
	"DEL":     (*Command).delCmd,
	"EXISTS":  (*Command).existsCmd,
	"TYPE":    (*Command).typeCmd,
	"DBSIZE":  (*Command).dbsizeCmd,
	"FLUSHDB": (*Command).flushdbCmd,
	"KEYS":    (*Command).keysCmd,
	"EXPIRE":  (*Command).expireCmd,
	"PEXPIRE": (*Command).pexpireCmd,
	"TTL":     (*Command).ttlCmd,
	"PTTL":    (*Command).pttlCmd,
	"PERSIST": (*Command).persistCmd,

	// string commands
	"SET":    (*Command).setCmd,
	"SETEX":  (*Command).setexCmd,
	"GET":    (*Command).getCmd,
	"INCR":   (*Command).incrCmd,
	"INCRBY": (*Command).incrbyCmd,
	"APPEND": (*Command).appendCmd,
	"MSET":   (*Command).msetCmd,
	"MGET":   (*Command).mgetCmd,

	// list commands
	"LPUSH":  (*Command).lpushCmd,
	"RPUSH":  (*Command).rpushCmd,
	"LPOP":   (*Command).lpopCmd,
	"RPOP":   (*Command).rpopCmd,
	"LLEN":   (*Command).llenCmd,
	"LRANGE": (*Command).lrangeCmd,

	// hash commands
	"HSET":    (*Command).hsetCmd,
	"HGET":    (*Command).hgetCmd,
	"HDEL":    (*Command).hdelCmd,
	"HLEN":    (*Command).hlenCmd,
	"HGETALL": (*Command).hgetallCmd,

	// set commands
	"SADD":      (*Command).saddCmd,
	"SREM":      (*Command).sremCmd,
	"SISMEMBER": (*Command).sismemberCmd,
	"SCARD":     (*Command).scardCmd,
	"SMEMBERS":  (*Command).smembersCmd,
}

// RunCommand dispatches c to the matching handler.
// It returns ErrInvalidCommand if the name is unknown.
func (c *Command) RunCommand(w *resp.Writer, store *store.Store) error {
	cmd, ok := cmdtable[strings.ToUpper(c.Name)]
	if !ok {
		return ErrInvalidCommand
	}
	return cmd(c, w, store)
}

// badArgErr writes a wrong-arity RESP error for cmd.
func badArgErr(w *resp.Writer, cmd string) error {
	return w.WriteError(fmt.Sprintf("ERR wrong number of arguments for '%s' command", cmd))
}

// wrongTypeErr writes the standard Redis WRONGTYPE RESP error.
func wrongTypeErr(w *resp.Writer) error {
	return w.WriteError("WRONGTYPE Operation against a key holding the wrong kind of value")
}

// badIntErr writes the standard Redis integer parse RESP error.
func badIntErr(w *resp.Writer) error {
	return w.WriteError("ERR value is not an integer or out of range")
}

// checkInt reports whether value is an acceptable Redis integer token
// (rejects leading +, leading zeros, and similar forms).
func checkInt(value string) bool {
	if strings.HasPrefix(value, "+") ||
		(len(value) > 1 && value[0] == '0') ||
		(len(value) > 1 && value[0] == '-' && value[1] == '0') {
		return false
	}
	return true
}
