# qdis

qdis is an efficient in-memory cache written in Go. It speaks the Redis protocol and is intended for use with `redis-cli` and `redis-benchmark`.

Current version: `v0.1.0`

For copyright information, see the file `LICENSE` in this directory.

## Build

```
make all                 - build the server binary
make build               - build the server binary
make test                - run the test suite
make race                - run tests with the race detector
make fmt                 - format Go sources
make fmtcheck            - fail if sources are unformatted
make vet                 - run go vet
make check               - format, vet, and lint
make ci                  - fmtcheck, vet, lint, and test
make clean               - remove the build directory
make line                - count implementation lines
make version             - print the project version
make help                - show this help message
```

Build output goes to `build/`.

## Commands

Syntax matches Redis. Only listed forms are implemented.

Unless noted, operating on a key that holds the wrong type returns:

`WRONGTYPE Operation against a key holding the wrong kind of value`

| Group | Commands |
| --- | --- |
| [Connection](#connection) | `PING` `ECHO` `QUIT` |
| [Generic](#generic) | `DEL` `EXISTS` `TYPE` `DBSIZE` `FLUSHDB` `KEYS` `EXPIRE` `PEXPIRE` `TTL` `PTTL` `PERSIST` |
| [String](#string) | `SET` `SETEX` `GET` `INCR` `INCRBY` `APPEND` `MSET` `MGET` |
| [List](#list) | `LPUSH` `RPUSH` `LPOP` `RPOP` `LLEN` `LRANGE` |
| [Hash](#hash) | `HSET` `HGET` `HDEL` `HLEN` `HGETALL` |
| [Set](#set) | `SADD` `SREM` `SISMEMBER` `SCARD` `SMEMBERS` |

### Connection

**`PING`** `[message]`  
Return: simple string `PONG`, or bulk string if a message is given.

**`ECHO`** `message`  
Return: bulk string reply of `message`.

**`QUIT`**  
Return: simple string `OK`. The connection is then closed.

### Generic

**`DEL`** `key [key ...]`  
Remove the given keys. Missing keys are ignored.  
Return: integer, number of keys that were removed.

**`EXISTS`** `key [key ...]`  
Count how many of the given keys exist. Repeated names are counted again.  
Return: integer, number of existing keys among the arguments.

**`TYPE`** `key`  
Return the type of the value stored at key.  
Return: simple string `string`, `list`, `hash`, `set`, or `none` if the key does not exist.

**`DBSIZE`**  
Return: integer, number of keys in the current database.

**`FLUSHDB`**  
Remove all keys from the current database.  
Return: simple string `OK`.

**`KEYS`** `pattern`  
List keys matching glob `*`, `?`, `[abc]`. Order is undefined.  
Return: array of bulk strings.

**`EXPIRE`** `key seconds`  
Set a timeout on key. Zero or negative seconds delete the key.  
Return: integer `1` if the timeout was set, `0` if the key does not exist.

**`PEXPIRE`** `key milliseconds`  
Same as `EXPIRE` with a timeout in milliseconds.  
Return: integer `1` if the timeout was set, `0` if the key does not exist.

**`TTL`** `key`  
Remaining time to live in seconds (floored).  
Return: integer; `-2` if the key does not exist, `-1` if it has no timeout, otherwise seconds remaining.

**`PTTL`** `key`  
Remaining time to live in milliseconds.  
Return: integer; `-2` if the key does not exist, `-1` if it has no timeout, otherwise milliseconds remaining.

**`PERSIST`** `key`  
Remove the timeout from key.  
Return: integer `1` if the timeout was removed, `0` if the key does not exist or has no timeout.

### String

**`SET`** `key value`  
Set key to hold the string value. Overwrites any existing value.  
Return: simple string `OK`.

**`SETEX`** `key seconds value`  
Set key to `value` and a timeout in seconds. Zero or negative seconds are an error.  
Return: simple string `OK`.

**`GET`** `key`  
Get the string value of key.  
Return: bulk string, or Nil when key does not exist.

**`INCR`** `key`  
Increment the integer value of key by one. Missing key starts at `0`.  
Return: integer, the new value.

**`INCRBY`** `key increment`  
Increment the integer value of key by `increment`. Missing key starts at `0`.  
Return: integer, the new value.

**`APPEND`** `key value`  
Append `value` to the string at key. Missing key is created.  
Return: integer, the new length of the string.

**`MSET`** `key value [key value ...]`  
Set each key to its value. All pairs are written under one lock.  
Return: simple string `OK`.

**`MGET`** `key [key ...]`  
Get the values of all given keys.  
Return: array of bulk strings; Nil for keys that do not exist.

### List

**`LPUSH`** `key element [element ...]`  
Insert elements at the head of the list. Missing key is created.  
Return: integer, the length of the list after the push.

**`RPUSH`** `key element [element ...]`  
Insert elements at the tail of the list. Missing key is created.  
Return: integer, the length of the list after the push.

**`LPOP`** `key`  
Remove and return the first element.  
Return: bulk string, or Nil if the key does not exist.

**`RPOP`** `key`  
Remove and return the last element.  
Return: bulk string, or Nil if the key does not exist.

**`LLEN`** `key`  
Return: integer, the length of the list, or `0` if the key does not exist.

**`LRANGE`** `key start stop`  
Return the specified range of elements (inclusive). Indexes are 0-based; negatives count from the end (`-1` is the last element). Out-of-range indexes are clamped.  
Return: array of bulk strings; empty array if the key does not exist or the range is empty.

### Hash

**`HSET`** `key field value [field value ...]`  
Set the given hash fields. Missing key is created.  
Return: integer, number of fields that were **added** (not merely updated).

**`HGET`** `key field`  
Get the value of a hash field.  
Return: bulk string, or Nil if the key or field does not exist.

**`HDEL`** `key field [field ...]`  
Remove the given hash fields. Missing fields are ignored.  
Return: integer, number of fields that were removed.

**`HLEN`** `key`  
Return: integer, number of fields in the hash, or `0` if the key does not exist.

**`HGETALL`** `key`  
Return all fields and values of the hash as a flat field/value array. Order is undefined.  
Return: array of bulk strings; empty array if the key does not exist.

### Set

**`SADD`** `key member [member ...]`  
Add members to the set at key. Missing key is created. Members already present are ignored.  
Return: integer, number of members that were **newly added**.

**`SREM`** `key member [member ...]`  
Remove members from the set. Missing key or unknown members are ignored. An empty set key is deleted.  
Return: integer, number of members that were removed.

**`SISMEMBER`** `key member`  
Test set membership.  
Return: integer `1` if member is in the set, `0` if the key does not exist or the member is not present.

**`SCARD`** `key`  
Return: integer, the set cardinality (member count), or `0` if the key does not exist.

**`SMEMBERS`** `key`  
Return all members of the set. Order is undefined.  
Return: array of bulk strings; empty array if the key does not exist.

## Contribution and Copyright

Contributions are welcome. Copyright (C) 2026–2027 Yixiang Qiu. qdis is released under the GNU GPL v3. See `LICENSE`.
