<p align="center">
  <img src="assets/logo.png" alt="qdis logo" width="420"/>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/license-GPLv3-blue" alt="GPLv3" />
  <img src="https://img.shields.io/badge/version-0.1.0-orange" alt="0.1.0" />
  <img src="https://img.shields.io/badge/language-Go-00ADD8" alt="Go" />
  <img src="https://img.shields.io/badge/protocol-RESP2-red" alt="RESP2" />
  <img src="https://img.shields.io/badge/redis-compatible-success" alt="Redis compatible" />
</p>

# qdis

qdis is an efficient in-memory cache written in Go. It speaks the Redis protocol (RESP2) and is intended for use with `redis-cli` and `redis-benchmark`.

It implements a Redis-compatible command subset for strings, lists, hashes, and sets, with key expiry, on a single logical database.

| Property | Value |
| :--- | :--- |
| Language | Go |
| Protocol | RESP2 |
| Default listen | `127.0.0.1:6379` |
| License | [GPLv3](LICENSE) |
| Output | `build/qdis` |

## Table of Contents

1. [Features](#features)
2. [Quick Start](#quick-start)
3. [Architecture](#architecture)
4. [Build](#build)
5. [Commands](#commands)
   * [Connection](#connection)
   * [Generic](#generic)
   * [String](#string)
   * [List](#list)
   * [Hash](#hash)
   * [Set](#set)
6. [Limits](#limits)
7. [Contribution and Copyright](#contribution-and-copyright)

## Features

- **Redis wire protocol** — RESP2, so stock `redis-cli` and `redis-benchmark` work without a custom client
- **In-memory keyspace** — strings, lists, hashes, and sets, with Redis-style `WRONGTYPE` errors
- **TTL** — `EXPIRE` / `PEXPIRE`, `TTL` / `PTTL`, `PERSIST`; lazy expiry on access plus an active expire cycle
- **Pipelining** — each connection parses and enqueues commands independently
- **Single executor** — one goroutine mutates the store, matching Redis’s single-threaded command model
- **Stdlib only** in the server core — no third-party runtime dependencies

## Quick Start

Requires Go and GNU Make. Redis tools (`redis-cli`) are optional but recommended for talking to the server.

```bash
make build
./build/qdis
```

In another terminal:

```bash
redis-cli PING
redis-cli SET foo bar
redis-cli GET foo
```

Listen on another address:

```bash
./build/qdis -addr 0.0.0.0:6379
```

## Architecture

qdis is a TCP server with **many I/O goroutines and one command executor**.

| Piece | Role |
| :--- | :--- |
| Accept loop | Listens on `-addr` (default `127.0.0.1:6379`) |
| Connection goroutine | Reads RESP2, builds a command, enqueues a job, waits for the reply, flushes |
| Executor | Single consumer; runs commands against the in-memory store |
| Expire ticker | About every 200 ms, samples keys and drops expired ones |

Producers never touch the store. A reply on the job channel is the happens-before edge that publishes the write back to the waiting connection. There is one logical database; `SELECT` is not implemented.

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

## Limits

qdis is a Redis-compatible subset, not a drop-in Redis replacement.

- **RESP2 only** — no RESP3 / `HELLO`
- **One database** — no `SELECT`
- **Command surface** — only the forms listed above (`SET key value`, not `SET` options such as `NX` / `XX` / `EX`)
- **No persistence** — process restart drops the keyspace
- **No replication, pub/sub, transactions, or sorted sets** yet

Unknown commands return `ERR unknown command '<name>'`.

## Contribution and Copyright

Contributions are welcome. Please keep changes focused, match existing command semantics, and run `make test` (and `make race` when touching concurrency) before submitting.

Copyright (C) 2026–2027 Yixiang Qiu. qdis is released under the GNU GPL v3. See [LICENSE](LICENSE).
