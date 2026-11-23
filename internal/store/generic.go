// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

package store

import (
	"regexp"
	"strings"
	"time"

	"github.com/unsigend/qdis/internal/deque"
	"github.com/unsigend/qdis/internal/hash"
	"github.com/unsigend/qdis/internal/set"
)

// Type returns the Redis type name of key, or "none" if it does not exist.
func (s *Store) Type(key string) string {
	item, found := s.getItem(key)
	if !found {
		return "none"
	}
	switch item.val.(type) {
	case string:
		return "string"
	case *deque.Deque:
		return "list"
	case *hash.Hash:
		return "hash"
	case *set.Set:
		return "set"
	}
	panic("unreachable")
}

// Delete removes key from the store.
func (s *Store) Delete(key string) {
	delete(s.db, key)
}

// DeleteMany removes the given keys and returns how many existed.
func (s *Store) DeleteMany(keys ...string) int {
	n := 0
	for _, key := range keys {
		if _, ok := s.getItem(key); ok {
			delete(s.db, key)
			n++
		}
	}
	return n
}

// Exists returns how many of the given keys currently exist.
func (s *Store) Exists(keys ...string) int {
	n := 0
	for _, key := range keys {
		if _, ok := s.getItem(key); ok {
			n++
		}
	}
	return n
}

// Size returns the number of non-expired keys in the store.
func (s *Store) Size() int {
	n := 0
	for key := range s.db {
		if _, ok := s.getItem(key); ok {
			n++
		}
	}
	return n
}

// Drop removes all keys from the store.
func (s *Store) Drop() {
	s.db = make(map[string]*Item)
}

// Keys returns keys matching pattern (*, ?, [abc]). It returns ErrInvalidPattern
// if the pattern is invalid.
func (s *Store) Keys(pattern string) ([]string, error) {
	var out strings.Builder
	out.WriteString("^")
	i := 0
	for i < len(pattern) {
		switch pattern[i] {
		case '*':
			out.WriteString(".*")
		case '?':
			out.WriteString(".")
		case '[':
			end := strings.IndexByte(pattern[i:], ']')
			if end == -1 {
				return nil, ErrInvalidPattern
			}
			out.WriteString("[")
			out.WriteString(pattern[i+1 : i+end])
			out.WriteString("]")
			i += end
		default:
			out.WriteString(regexp.QuoteMeta(pattern[i : i+1]))
		}
		i++
	}
	out.WriteString("$")

	re, err := regexp.Compile(out.String())
	if err != nil {
		return nil, ErrInvalidPattern
	}

	keys := make([]string, 0, len(s.db))
	for key := range s.db {
		if _, ok := s.getItem(key); ok && re.MatchString(key) {
			keys = append(keys, key)
		}
	}
	return keys, nil
}

// SetExpire sets key's TTL to ms milliseconds. A non-positive ms deletes the key.
// It returns 1 if the key existed, otherwise 0.
func (s *Store) SetExpire(key string, ms int64) int {
	item, ok := s.getItem(key)
	if !ok {
		return 0
	}
	if ms <= 0 {
		delete(s.db, key)
		return 1
	}
	item.expireAt = s.now().Add(time.Duration(ms) * time.Millisecond).UnixMilli()
	return 1
}

// GetExpire returns remaining TTL in milliseconds: -2 if missing, -1 if no TTL.
func (s *Store) GetExpire(key string) int64 {
	now := s.now().UnixMilli()
	item, ok := s.db[key]
	if !ok {
		return -2
	}
	if item.expireAt != 0 && item.expireAt-now <= 0 {
		delete(s.db, key)
		return -2
	}
	if item.expireAt == 0 {
		return -1
	}
	return item.expireAt - now
}

// ClearExpire removes the TTL from key. It returns 1 if a TTL was cleared, otherwise 0.
func (s *Store) ClearExpire(key string) int {
	item, ok := s.getItem(key)
	if !ok {
		return 0
	}
	if item.expireAt == 0 {
		return 0
	}
	item.expireAt = 0
	return 1
}

// ExpireCycle samples up to expireCycleCount keys and deletes those that have expired.
// It returns the number of keys deleted.
func (s *Store) ExpireCycle() int {
	maxcount := min(len(s.db), expireCycleCount)

	n := 0
	deleted := 0

	for key := range s.db {
		if n >= maxcount {
			break
		}
		item, ok := s.db[key]
		if ok && item.expireAt != 0 && item.expireAt <= s.now().UnixMilli() {
			delete(s.db, key)
			deleted++
		}
		n++
	}
	return deleted
}
