// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

package store

import "github.com/unsigend/qdis/internal/deque"

// Order selects which end of a list to operate on.
const (
	OrderLeft = iota
	OrderRight
)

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

// ListPush inserts values at the left (OrderLeft) or right (OrderRight) of the list.
// Missing keys are created. It returns the new length, ErrInvalidOrder, or ErrWrongType.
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

// ListPop removes and returns one element from the given end of the list.
// It returns ErrKeyNotFound, ErrWrongType, ErrInvalidOrder, or deque.ErrEmpty.
// An empty list key is deleted.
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

// ListLen returns the length of the list at key.
// It returns ErrKeyNotFound or ErrWrongType.
func (s *Store) ListLen(key string) (int, error) {
	list, err := s.getList(key)
	if err != nil {
		return 0, err
	}
	return list.Size(), nil
}

// ListRange returns elements from start to stop inclusive (Redis index rules).
// It returns ErrKeyNotFound or ErrWrongType.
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
