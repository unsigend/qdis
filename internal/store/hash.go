// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

package store

import "github.com/unsigend/qdis/internal/hash"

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

// HashSet sets field/value pairs on the hash at key. Missing keys are created.
// pairs must be field, value, field, value, …. It returns the number of fields
// added (not updated), ErrUnbalancedKV, or ErrWrongType.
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
	h, ok := item.val.(*hash.Hash)
	if !ok {
		return 0, ErrWrongType
	}

	keys := make([]string, 0, len(pairs)/2)
	values := make([]string, 0, len(pairs)/2)
	for i := 0; i < len(pairs); i += 2 {
		keys = append(keys, pairs[i])
		values = append(values, pairs[i+1])
	}
	added, err := h.SetMany(keys, values)
	if err != nil {
		return 0, err
	}
	return added, nil
}

// HashGet returns the value of field in the hash at key.
// It returns ErrKeyNotFound (missing key or field) or ErrWrongType.
func (s *Store) HashGet(key string, field string) (string, error) {
	h, err := s.getHash(key)
	if err != nil {
		return "", err
	}
	value, ok := h.Get(field)
	if !ok {
		return "", ErrKeyNotFound
	}
	return value, nil
}

// HashDelete removes fields from the hash at key and returns how many existed.
// It returns ErrKeyNotFound or ErrWrongType. An empty hash key is deleted.
func (s *Store) HashDelete(key string, fields ...string) (int, error) {
	h, err := s.getHash(key)
	if err != nil {
		return 0, err
	}

	deleted := 0
	for _, field := range fields {
		if _, ok := h.Get(field); ok {
			deleted++
			h.Delete(field)
		}
	}
	if h.Size() == 0 {
		delete(s.db, key)
	}
	return deleted, nil
}

// HashGetAll returns a flat field/value slice for the hash at key.
// It returns ErrKeyNotFound or ErrWrongType.
func (s *Store) HashGetAll(key string) ([]string, error) {
	h, err := s.getHash(key)
	if err != nil {
		return nil, err
	}
	return h.Items(), nil
}

// HashLen returns the number of fields in the hash at key.
// It returns ErrKeyNotFound or ErrWrongType.
func (s *Store) HashLen(key string) (int, error) {
	h, err := s.getHash(key)
	if err != nil {
		return 0, err
	}
	return h.Size(), nil
}
