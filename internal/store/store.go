// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

// Package store implements the store for the qdis server.
package store

import (
	"errors"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/unsigend/qdis/internal/deque"
	"github.com/unsigend/qdis/internal/hash"
)

// ErrKeyNotFound is returned when a key is not found.
var ErrKeyNotFound = errors.New("key not found")

// ErrInvalidPattern is returned when a pattern is invalid.
var ErrInvalidPattern = errors.New("invalid pattern")

// ErrNotInt is returned when a value is not an integer.
var ErrNotInt = errors.New("not an integer")

// ErrOverflow is returned when an integer overflows.
var ErrOverflow = errors.New("integer overflow")

// ErrUnbalancedKV is returned when the number of keys and values is not equal.
var ErrUnbalancedKV = errors.New("unbalanced key-value pairs")

// ErrWrongType is returned when the type of a value is not as expected.
var ErrWrongType = errors.New("value is of wrong type")

// ErrInvalidOrder is returned when the order is invalid.
var ErrInvalidOrder = errors.New("invalid order")

const expireCycleCount = 20 // number of keys to check per cycle

// Item is a key-value pair with an expiration time.
type Item struct {
	val      interface{}
	expireAt int64
}

// Store represents the key-value store.
type Store struct {
	db  map[string]*Item
	now func() time.Time // testing injection only
}

// NewStore creates a new store.
func NewStore() *Store {
	return &Store{
		db: make(map[string]*Item),
		now: func() time.Time {
			return time.Now()
		},
	}
}

// getItem gets an item from the store. Deletes the item if it has expired.
// Returns: The item and a boolean indicating if the key exists.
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

// Set sets a value in the store.
func (s *Store) Set(key, value string) {
	s.db[key] = &Item{
		val:      value,
		expireAt: 0,
	}
}

// SetWithExpire sets a value in the store with an expiration time in milliseconds.
func (s *Store) SetWithExpire(key string, value string, ms int64) {
	s.db[key] = &Item{
		val:      value,
		expireAt: s.now().Add(time.Duration(ms) * time.Millisecond).UnixMilli(),
	}
}

// SetMany sets multiple values in the store.
// Returns: An error if the number of keys and values is not equal.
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

// SetExpire sets the expiration time of a key in milliseconds.
// Returns: 1 if the key exists 0 otherwise.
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

// GetExpire returns the time to live of a key in milliseconds.
// Returns: -2 key missing, -1 key exists but no ttl, otherwise the time to live in milliseconds.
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

// ClearExpire clears the expiration time of a key.
// Returns: 1 if the key exists and has an expiration time, 0 otherwise.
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

// ExpireCycle checks for expired keys and deletes them.
// Returns: The number of keys deleted.
func (s *Store) ExpireCycle() int {
	maxcount := min(len(s.db), expireCycleCount)

	n := 0       // checked count
	deleted := 0 // deleted count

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

// Get gets a value from the store.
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

// GetMany gets multiple values from the store.
// Returns: A slice of values and a slice of booleans indicating if the key exists.
func (s *Store) GetMany(keys ...string) ([]string, []bool) {
	values := make([]string, 0, len(keys))
	exists := make([]bool, 0, len(keys))

	for _, key := range keys {
		item, ok := s.getItem(key)
		if !ok {
			values = append(values, "")
			exists = append(exists, false)
		} else {
			val, ok := item.val.(string)
			if !ok {
				values = append(values, "")
				exists = append(exists, false)
				continue
			}
			values = append(values, val)
			exists = append(exists, true)
		}
	}
	return values, exists
}

// Delete deletes a key from the store.
func (s *Store) Delete(key string) {
	delete(s.db, key)
}

// DeleteMany deletes multiple keys from the store.
// It returns the number of keys deleted.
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

// Exists checks if multiple keys exist in the store.
// It returns the number of keys that exist.
func (s *Store) Exists(keys ...string) int {
	n := 0
	for _, key := range keys {
		if _, ok := s.getItem(key); ok {
			n++
		}
	}
	return n
}

// Size returns the number of keys in the store.
func (s *Store) Size() int {
	n := 0
	for key := range s.db {
		if _, ok := s.getItem(key); ok {
			n++
		}
	}
	return n
}

// Drop drops the store.
func (s *Store) Drop() {
	s.db = make(map[string]*Item)
}

// Keys returns all keys that match the pattern.
// Pattern: *, ?, [x]
// Returns: Array of keys that match the pattern.
// Error: ErrInvalidPattern if the pattern is invalid.
func (s *Store) Keys(pattern string) ([]string, error) {
	// normalize the pattern to a regex pattern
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
			// find the closing bracket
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

// Incr increments the value of a key by delta.
// If the key does not exist, it is set to 0.
// Returns: The new value of the key.
// Error: ErrNotInt if the value is not an integer.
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

	// check if the value is a valid integer
	// +8, 08, -08, 008, etc. are invalid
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

// Append appends a value to the end of the value of a key.
// If the key does not exist, it is set to the value.
// Returns: The new length of the value.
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

// Type returns the type of a key.
// Returns: the type of the key or "none" if the key does not exist.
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
	}

	panic("unreachable")
}

// Order is the order of the list.
const (
	OrderLeft = iota
	OrderRight
)

// getList gets the list stored at key.
func (s *Store) getList(key string) (*deque.Deque, error) {
	item, found := s.getItem(key)
	if !found {
		return nil, ErrKeyNotFound
	}
	val, ok := item.val.(*deque.Deque)
	if !ok {
		return nil, ErrWrongType
	}
	return val, nil
}

// ListPush pushes one or more values to the list stored at key.
// Returns: The new length of the list.
func (s *Store) ListPush(key string, order int, values ...string) (int, error) {
	if order != OrderLeft && order != OrderRight {
		return 0, ErrInvalidOrder
	}
	item, found := s.getItem(key)
	if !found {
		item = &Item{
			val:      deque.New(),
			expireAt: 0,
		}
		s.db[key] = item
	}
	val, ok := item.val.(*deque.Deque)
	if !ok {
		return 0, ErrWrongType
	}

	for _, value := range values {
		if order == OrderLeft {
			val.PushFront(value)
		} else {
			val.PushBack(value)
		}
	}
	return val.Size(), nil
}

// ListPop pops a value from the list stored at key.
// Returns: The value popped and an error if the key is not found or the type is not a list.
func (s *Store) ListPop(key string, order int) (string, error) {
	if order != OrderLeft && order != OrderRight {
		return "", ErrInvalidOrder
	}

	val, err := s.getList(key)
	if err != nil {
		return "", err
	}

	var value string

	if order == OrderLeft {
		value, err = val.PopFront()
	} else {
		value, err = val.PopBack()
	}
	if val.IsEmpty() {
		delete(s.db, key)
	}
	return value, err
}

// ListLen returns the length of the list stored at key.
func (s *Store) ListLen(key string) (int, error) {
	list, err := s.getList(key)
	if err != nil {
		return 0, err
	}
	return list.Size(), nil
}

// ListRange returns the elements of the list stored at key.
// 0 is the first element, -1 is the last element.
func (s *Store) ListRange(key string, start, stop int) ([]string, error) {
	list, err := s.getList(key)
	if err != nil {
		return nil, err
	}

	size := list.Size()
	values := make([]string, 0)
	if start < 0 {
		start = size + start
	}
	if stop < 0 {
		stop = size + stop
	}
	if start < 0 {
		start = 0
	}
	if stop < 0 {
		return values, nil
	}
	if start >= size {
		return values, nil
	}
	if stop >= size {
		stop = size - 1
	}
	if start > stop {
		return values, nil
	}

	for i := start; i <= stop; i++ {
		value, err := list.Index(i)
		if err != nil {
			return nil, err
		}
		values = append(values, value)
	}

	return values, nil
}

// getHash gets the hash stored at key.
func (s *Store) getHash(key string) (*hash.Hash, error) {
	item, found := s.getItem(key)
	if !found {
		return nil, ErrKeyNotFound
	}
	val, ok := item.val.(*hash.Hash)
	if !ok {
		return nil, ErrWrongType
	}
	return val, nil
}

// HashSet sets a key-value pair in the hash table.
// Returns: The number of key-value pairs added.
func (s *Store) HashSet(key string, pairs ...string) (int, error) {
	if len(pairs)%2 != 0 {
		return 0, ErrUnbalancedKV
	}

	item, found := s.getItem(key)
	if !found {
		item = &Item{
			val:      hash.New(),
			expireAt: 0,
		}
		s.db[key] = item
	}
	val, ok := item.val.(*hash.Hash)
	if !ok {
		return 0, ErrWrongType
	}
	hash := val

	keys := make([]string, 0, len(pairs)/2)
	values := make([]string, 0, len(pairs)/2)

	for i := 0; i < len(pairs); i += 2 {
		keys = append(keys, pairs[i])
		values = append(values, pairs[i+1])
	}
	added, err := hash.SetMany(keys, values)
	if err != nil {
		return 0, err
	}
	return added, nil
}

// HashGet gets a value from the hash table.
// Returns: The value and an error if the key is not found or the type is not a hash.
func (s *Store) HashGet(key string, field string) (string, error) {
	hash, err := s.getHash(key)
	if err != nil {
		return "", err
	}
	value, ok := hash.Get(field)
	if !ok {
		return "", ErrKeyNotFound
	}
	return value, nil
}

// HashDelete deletes one or more fields from the hash table.
// Returns: The number of fields deleted.
func (s *Store) HashDelete(key string, fields ...string) (int, error) {
	hash, err := s.getHash(key)
	if err != nil {
		if errors.Is(err, ErrKeyNotFound) {
			return 0, nil
		}
		return 0, err
	}

	deleted := 0
	for _, field := range fields {
		if _, ok := hash.Get(field); ok {
			deleted++
			hash.Delete(field)
		}
	}
	if hash.Size() == 0 {
		delete(s.db, key)
	}
	return deleted, nil
}

// HashGetAll gets all key-value pairs from the hash table.
// Returns: A slice of key-value pairs.
func (s *Store) HashGetAll(key string) ([]string, error) {
	hash, err := s.getHash(key)
	if err != nil {
		if errors.Is(err, ErrKeyNotFound) {
			return []string{}, nil
		}
		return nil, err
	}

	return hash.Items(), nil
}

// HashLen returns the number of key-value pairs in the hash table.
// Returns: The number of key-value pairs.
func (s *Store) HashLen(key string) (int, error) {
	hash, err := s.getHash(key)
	if err != nil {
		if errors.Is(err, ErrKeyNotFound) {
			return 0, nil
		}
		return 0, err
	}
	return hash.Size(), nil
}
