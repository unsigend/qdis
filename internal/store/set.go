// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

package store

import "github.com/unsigend/qdis/internal/set"

// SetAdd adds members to the set at key. Missing keys are created.
// It returns how many members were newly added, or ErrWrongType.
func (s *Store) SetAdd(key string, members ...string) (int, error) {
	item, found := s.getItem(key)
	if !found {
		item = &Item{
			val:      set.NewSet(),
			expireAt: 0,
		}
		s.db[key] = item
	}
	set, ok := item.val.(*set.Set)
	if !ok {
		return 0, ErrWrongType
	}
	return set.AddMany(members...), nil
}

// SetRemove removes members from the set at key and returns how many existed.
// It returns ErrKeyNotFound or ErrWrongType. An empty set key is deleted.
func (s *Store) SetRemove(key string, members ...string) (int, error) {
	set, err := getItemAs[*set.Set](s, key)
	if err != nil {
		return 0, err
	}
	n := set.RemoveMany(members...)
	if set.IsEmpty() {
		delete(s.db, key)
	}
	return n, nil
}

// SetContains returns true if the set contains the member.
// It returns ErrKeyNotFound or ErrWrongType.
func (s *Store) SetContains(key string, member string) (bool, error) {
	set, err := getItemAs[*set.Set](s, key)
	if err != nil {
		return false, err
	}
	return set.Contains(member), nil
}

// SetSize returns the number of members in the set at key.
// It returns 0 or ErrKeyNotFound or ErrWrongType.
func (s *Store) SetSize(key string) (int, error) {
	set, err := getItemAs[*set.Set](s, key)
	if err != nil {
		return 0, err
	}
	return set.Size(), nil
}

// SetMembers returns all members of the set at key.
// It returns empty slice or ErrKeyNotFound or ErrWrongType.
func (s *Store) SetMembers(key string) ([]string, error) {
	set, err := getItemAs[*set.Set](s, key)
	if err != nil {
		return nil, err
	}
	return set.Members(), nil
}
