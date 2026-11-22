// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

// Package hash implements a hash table.
package hash

import "errors"

// Hash is a hash table structure.
type Hash struct {
	table map[string]string
}

// ErrUnbalancedKV is returned when the number of keys and values is not equal.
var ErrUnbalancedKV = errors.New("unbalanced key-value pairs")

// New creates a new hash table.
func New() *Hash {
	return &Hash{
		table: make(map[string]string),
	}
}

// Set sets a key-value pair in the hash table.
func (h *Hash) Set(key, value string) {
	h.table[key] = value
}

// SetMany sets multiple key-value pairs in the hash table.
// Return: the number of key-value pairs added.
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

// Get gets a value from the hash table.
func (h *Hash) Get(key string) (string, bool) {
	value, ok := h.table[key]
	return value, ok
}

// Delete deletes a key-value pair from the hash table.
func (h *Hash) Delete(key string) {
	delete(h.table, key)
}

// Keys returns all keys in the hash table.
func (h *Hash) Keys() []string {
	keys := make([]string, 0, len(h.table))
	for key := range h.table {
		keys = append(keys, key)
	}
	return keys
}

// Values returns all values in the hash table.
func (h *Hash) Values() []string {
	values := make([]string, 0, len(h.table))
	for _, value := range h.table {
		values = append(values, value)
	}
	return values
}

// Items returns all key-value pairs in the hash table.
func (h *Hash) Items() []string {
	items := make([]string, 0, len(h.table)*2)
	for k, v := range h.table {
		items = append(items, k, v)
	}
	return items
}

// Size returns the number of key-value pairs in the hash table.
func (h *Hash) Size() int {
	return len(h.table)
}

// Clear clears the hash table.
func (h *Hash) Clear() {
	h.table = make(map[string]string)
}
