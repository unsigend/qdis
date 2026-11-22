// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

// Package cmds implements the commands.
package cmds

import (
	"errors"
	"fmt"
	"strings"

	"github.com/unsigend/qdis/internal/resp"
	"github.com/unsigend/qdis/internal/store"
)

// ErrInvalidCommand is returned when a command is invalid.
var ErrInvalidCommand = errors.New("invalid command")

// ErrInvalidValue is returned when a value is invalid.
var ErrInvalidValue = errors.New("invalid value")

// ErrQuit is returned when the QUIT command is received.
var ErrQuit = errors.New("quit")

// Command is a command.
type Command struct {
	Name string
	Args []string
}

// NewCommand creates a new command.
func NewCommand(name string, args ...string) *Command {
	return &Command{
		Name: name,
		Args: args,
	}
}

// NewCommandRaw creates a new command from a raw command.
// Assume the first element is the command name, and the rest are the arguments.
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

// cmdtable is a table of commands.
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
}

// RunCommand runs a command.
func (c *Command) RunCommand(w *resp.Writer, store *store.Store) error {
	cmd, ok := cmdtable[strings.ToUpper(c.Name)]
	if !ok {
		return ErrInvalidCommand
	}
	return cmd(c, w, store)
}

// badArgErr writes an error message for wrong number of arguments.
func badArgErr(w *resp.Writer, cmd string) error {
	return w.WriteError(fmt.Sprintf("ERR wrong number of arguments for '%s' command", cmd))
}

// wrongTypeErr writes an error message for wrong type.
func wrongTypeErr(w *resp.Writer) error {
	return w.WriteError("WRONGTYPE Operation against a key holding the wrong kind of value")
}

// badIntErr writes an error message for wrong integer.
func badIntErr(w *resp.Writer) error {
	return w.WriteError("ERR value is not an integer or out of range")
}

// checkInt checks if a value is a valid integer.
// Returns: true if the value is a valid integer, false otherwise.
func checkInt(value string) bool {
	// check if the value is a valid integer
	// +8, 08, -08, 008, etc. are invalid
	if strings.HasPrefix(value, "+") ||
		(len(value) > 1 && value[0] == '0') ||
		(len(value) > 1 && value[0] == '-' && value[1] == '0') {
		return false
	}
	return true
}
