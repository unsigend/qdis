// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

package store

import (
	"math"
	"strconv"
	"strings"
	"time"
)

// Set stores value at key as a string, with no expiry.
func (s *Store) Set(key, value string) {
	s.db[key] = &Item{
		val:      value,
		expireAt: 0,
	}
}

// SetWithExpire stores value at key as a string that expires after ms milliseconds.
func (s *Store) SetWithExpire(key string, value string, ms int64) {
	s.db[key] = &Item{
		val:      value,
		expireAt: s.now().Add(time.Duration(ms) * time.Millisecond).UnixMilli(),
	}
}

// SetMany stores each key/value pair as a string. It returns ErrUnbalancedKV
// if len(keys) != len(values).
func (s *Store) SetMany(keys []string, values []string) error {
	if len(keys) != len(values) {
		return ErrUnbalancedKV
	}
	for i := range keys {
		s.db[keys[i]] = &Item{
			val:      values[i],
			expireAt: 0,
		}
	}
	return nil
}

// Get returns the string value at key.
// It returns ErrKeyNotFound or ErrWrongType.
func (s *Store) Get(key string) (string, error) {
	item, ok := s.getItem(key)
	if !ok {
		return "", ErrKeyNotFound
	}
	val, ok := item.val.(string)
	if !ok {
		return "", ErrWrongType
	}
	return val, nil
}

// GetMany returns string values for keys. Missing or wrong-type keys yield
// an empty string and false in the parallel exists slice.
func (s *Store) GetMany(keys ...string) ([]string, []bool) {
	values := make([]string, 0, len(keys))
	exists := make([]bool, 0, len(keys))

	for _, key := range keys {
		item, ok := s.getItem(key)
		if !ok {
			values = append(values, "")
			exists = append(exists, false)
			continue
		}
		val, ok := item.val.(string)
		if !ok {
			values = append(values, "")
			exists = append(exists, false)
			continue
		}
		values = append(values, val)
		exists = append(exists, true)
	}
	return values, exists
}

// Incr adds delta to the integer string at key, creating "0" if missing.
// It returns ErrWrongType, ErrNotInt, or ErrOverflow.
func (s *Store) Incr(key string, delta int64) (int64, error) {
	item, found := s.getItem(key)
	if !found {
		item = &Item{
			val:      "0",
			expireAt: 0,
		}
	}

	val, ok := item.val.(string)
	if !ok {
		return 0, ErrWrongType
	}

	if strings.HasPrefix(val, "+") ||
		(len(val) > 1 && val[0] == '0') ||
		(len(val) > 1 && val[0] == '-' && val[1] == '0') {
		return 0, ErrNotInt
	}

	n, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return 0, ErrNotInt
	}

	if delta > 0 && n > math.MaxInt64-delta {
		return 0, ErrOverflow
	}
	if delta < 0 && n < math.MinInt64-delta {
		return 0, ErrOverflow
	}

	n += delta
	item.val = strconv.FormatInt(n, 10)
	if !found {
		s.db[key] = item
	}
	return n, nil
}

// Append appends value to the string at key, creating an empty string if missing.
// It returns the new length, or ErrWrongType.
func (s *Store) Append(key, value string) (int, error) {
	item, found := s.getItem(key)
	if !found {
		s.db[key] = &Item{
			val:      "",
			expireAt: 0,
		}
		item = s.db[key]
	}
	val, ok := item.val.(string)
	if !ok {
		return 0, ErrWrongType
	}

	item.val = val + value
	return len(val) + len(value), nil
}
