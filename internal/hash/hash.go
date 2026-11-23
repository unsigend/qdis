// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

// Package hash implements a string-to-string map used as a Redis hash payload.
package hash

import "errors"

// ErrUnbalancedKV is returned when keys and values have unequal length.
var ErrUnbalancedKV = errors.New("unbalanced key-value pairs")

// Hash is a string-to-string map.
type Hash struct {
	table map[string]string
}

// New returns an empty Hash.
func New() *Hash {
	return &Hash{
		table: make(map[string]string),
	}
}

// Set stores value under key.
func (h *Hash) Set(key, value string) {
	h.table[key] = value
}

// SetMany stores each key/value pair and returns how many keys were newly added.
// It returns ErrUnbalancedKV if len(keys) != len(values).
func (h *Hash) SetMany(keys []string, values []string) (int, error) {
	if len(keys) != len(values) {
		return 0, ErrUnbalancedKV
	}
	added := 0
	for i := range keys {
		if _, ok := h.table[keys[i]]; !ok {
			added++
		}
		h.table[keys[i]] = values[i]
	}
	return added, nil
}

// Get returns the value for key and whether it exists.
func (h *Hash) Get(key string) (string, bool) {
	value, ok := h.table[key]
	return value, ok
}

// Delete removes key from the hash.
func (h *Hash) Delete(key string) {
	delete(h.table, key)
}

// Keys returns all keys in undefined order.
func (h *Hash) Keys() []string {
	keys := make([]string, 0, len(h.table))
	for key := range h.table {
		keys = append(keys, key)
	}
	return keys
}

// Values returns all values in undefined order.
func (h *Hash) Values() []string {
	values := make([]string, 0, len(h.table))
	for _, value := range h.table {
		values = append(values, value)
	}
	return values
}

// Items returns a flat field/value slice in undefined order.
func (h *Hash) Items() []string {
	items := make([]string, 0, len(h.table)*2)
	for k, v := range h.table {
		items = append(items, k, v)
	}
	return items
}

// Size returns the number of fields in the hash.
func (h *Hash) Size() int {
	return len(h.table)
}

// Clear removes all fields from the hash.
func (h *Hash) Clear() {
	h.table = make(map[string]string)
}
