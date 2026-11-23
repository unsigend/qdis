// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

// Package store implements the in-memory keyspace for the qdis server.
package store

import (
	"errors"
	"time"
)

// ErrKeyNotFound is returned when a key does not exist.
var ErrKeyNotFound = errors.New("key not found")

// ErrInvalidPattern is returned when a KEYS pattern is invalid.
var ErrInvalidPattern = errors.New("invalid pattern")

// ErrNotInt is returned when a string value is not a valid integer.
var ErrNotInt = errors.New("not an integer")

// ErrOverflow is returned when an integer operation would overflow.
var ErrOverflow = errors.New("integer overflow")

// ErrUnbalancedKV is returned when keys and values have unequal length.
var ErrUnbalancedKV = errors.New("unbalanced key-value pairs")

// ErrWrongType is returned when a key holds a value of the wrong type.
var ErrWrongType = errors.New("value is of wrong type")

// ErrInvalidOrder is returned when a list end is neither left nor right.
var ErrInvalidOrder = errors.New("invalid order")

const expireCycleCount = 20 // keys sampled per active-expire cycle

// Item is a stored value with an optional absolute expiry in milliseconds.
type Item struct {
	val      any // interface{}
	expireAt int64
}

// Store is an in-memory key-value store with lazy and active expiry.
type Store struct {
	db  map[string]*Item
	now func() time.Time // testing injection only
}

// NewStore returns an empty Store.
func NewStore() *Store {
	return &Store{
		db: make(map[string]*Item),
		now: func() time.Time {
			return time.Now()
		},
	}
}

// getItem returns the item for key, deleting it if it has expired.
func (s *Store) getItem(key string) (*Item, bool) {
	item, ok := s.db[key]
	if !ok {
		return nil, false
	}
	if item.expireAt != 0 && item.expireAt <= s.now().UnixMilli() {
		delete(s.db, key)
		return nil, false
	}
	return item, true
}

// getItemAs returns the value at key asserted as T (after lazy expiry).
// It returns ErrKeyNotFound or ErrWrongType.
func getItemAs[T any](s *Store, key string) (T, error) {
	var zero T
	item, found := s.getItem(key)
	if !found {
		return zero, ErrKeyNotFound
	}
	val, ok := item.val.(T)
	if !ok {
		return zero, ErrWrongType
	}
	return val, nil
}
