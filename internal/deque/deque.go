// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

// Package deque implements a ring-buffer double-ended queue of strings.
package deque

import "errors"

const (
	defaultCapacity = 16
	growthFactor    = 2
)

// ErrEmpty is returned when popping or peeking an empty deque.
var ErrEmpty = errors.New("deque is empty")

// ErrIndexOutOfRange is returned when Index is called with an invalid index.
var ErrIndexOutOfRange = errors.New("index out of range")

// Deque is a double-ended queue backed by a ring buffer.
type Deque struct {
	buf    []string
	head   int
	length int
	tail   int
}

// New returns an empty Deque.
func New() *Deque {
	return &Deque{
		buf:    make([]string, defaultCapacity),
		head:   0,
		length: 0,
		tail:   0,
	}
}

// grow doubles capacity and lays elements out contiguously from index 0.
func (d *Deque) grow() {
	newBuf := make([]string, d.length*growthFactor)
	n := len(d.buf)
	if d.head+d.length <= n {
		copy(newBuf, d.buf[d.head:d.head+d.length])
	} else {
		first := n - d.head
		copy(newBuf, d.buf[d.head:])
		copy(newBuf[first:], d.buf[:d.length-first])
	}
	d.buf = newBuf
	d.head = 0
	d.tail = d.length
}

// PushBack appends val at the back.
func (d *Deque) PushBack(val string) {
	if d.length == len(d.buf) {
		d.grow()
	}
	d.buf[d.tail] = val
	d.tail = (d.tail + 1) % len(d.buf)
	d.length++
}

// PushFront inserts val at the front.
func (d *Deque) PushFront(val string) {
	if d.length == len(d.buf) {
		d.grow()
	}
	d.head = (d.head - 1 + len(d.buf)) % len(d.buf)
	d.buf[d.head] = val
	d.length++
}

// PopBack removes and returns the back element.
// It returns ErrEmpty if the deque is empty.
func (d *Deque) PopBack() (string, error) {
	if d.length == 0 {
		return "", ErrEmpty
	}
	d.tail = (d.tail - 1 + len(d.buf)) % len(d.buf)
	val := d.buf[d.tail]
	d.buf[d.tail] = ""
	d.length--
	return val, nil
}

// PopFront removes and returns the front element.
// It returns ErrEmpty if the deque is empty.
func (d *Deque) PopFront() (string, error) {
	if d.length == 0 {
		return "", ErrEmpty
	}
	val := d.buf[d.head]
	d.buf[d.head] = ""
	d.head = (d.head + 1) % len(d.buf)
	d.length--
	return val, nil
}

// Size returns the number of elements.
func (d *Deque) Size() int {
	return d.length
}

// IsEmpty reports whether the deque has no elements.
func (d *Deque) IsEmpty() bool {
	return d.length == 0
}

// Front returns the front element without removing it.
// It returns ErrEmpty if the deque is empty.
func (d *Deque) Front() (string, error) {
	if d.length == 0 {
		return "", ErrEmpty
	}
	return d.buf[d.head], nil
}

// Back returns the back element without removing it.
// It returns ErrEmpty if the deque is empty.
func (d *Deque) Back() (string, error) {
	if d.length == 0 {
		return "", ErrEmpty
	}
	return d.buf[(d.tail-1+len(d.buf))%len(d.buf)], nil
}

// Clear removes all elements and resets capacity to the default.
func (d *Deque) Clear() {
	d.head = 0
	d.tail = 0
	d.length = 0
	d.buf = make([]string, defaultCapacity)
}

// Index returns the element at logical index (0 is front).
// It returns ErrIndexOutOfRange if index is out of bounds.
func (d *Deque) Index(index int) (string, error) {
	if index < 0 || index >= d.length {
		return "", ErrIndexOutOfRange
	}
	return d.buf[(d.head+index)%len(d.buf)], nil
}
