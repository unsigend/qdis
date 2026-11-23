// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

package set

import (
	"testing"
)

func TestAddManyRemoveMany(t *testing.T) {
	s := NewSet()
	if got := s.AddMany("a", "b", "a"); got != 2 {
		t.Fatalf("AddMany = %d, want 2", got)
	}
	if s.Size() != 2 {
		t.Fatalf("Size = %d, want 2", s.Size())
	}
	if !s.Contains("a") || !s.Contains("b") || s.Contains("z") {
		t.Fatalf("Contains mismatch: a=%v b=%v z=%v", s.Contains("a"), s.Contains("b"), s.Contains("z"))
	}
	if got := s.RemoveMany("a", "z", "a"); got != 1 {
		t.Fatalf("RemoveMany = %d, want 1", got)
	}
	if s.Size() != 1 || !s.Contains("b") {
		t.Fatalf("after RemoveMany: size=%d contains b=%v", s.Size(), s.Contains("b"))
	}
	members := s.Members()
	if len(members) != 1 || members[0] != "b" {
		t.Fatalf("Members = %v, want [b]", members)
	}
	s.Clear()
	if !s.IsEmpty() {
		t.Fatalf("IsEmpty = false after Clear")
	}
}
