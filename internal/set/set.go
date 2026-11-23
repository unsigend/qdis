// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

// Package set implements a set of strings.
package set

// Set is a set of strings.
type Set struct {
	members map[string]struct{}
}

// NewSet returns a new set.
func NewSet() *Set {
	return &Set{
		members: make(map[string]struct{}),
	}
}

// Add adds a member to the set.
func (s *Set) Add(member string) {
	s.members[member] = struct{}{}
}

// AddMany adds multiple members to the set. Returns the number of members that were added.
func (s *Set) AddMany(members ...string) int {
	added := 0
	for _, member := range members {
		if _, ok := s.members[member]; !ok {
			added++
			s.members[member] = struct{}{}
		}
	}
	return added
}

// Remove removes a member from the set.
func (s *Set) Remove(member string) {
	delete(s.members, member)
}

// RemoveMany removes multiple members from the set.
// It returns the number of members that were removed.
func (s *Set) RemoveMany(members ...string) int {
	removed := 0
	for _, member := range members {
		if _, ok := s.members[member]; ok {
			removed++
			delete(s.members, member)
		}
	}
	return removed
}

// Contains returns true if the set contains the member.
func (s *Set) Contains(member string) bool {
	_, ok := s.members[member]
	return ok
}

// Size returns the number of members in the set.
func (s *Set) Size() int {
	return len(s.members)
}

// Members returns all members of the set.
func (s *Set) Members() []string {
	members := make([]string, 0, len(s.members))
	for member := range s.members {
		members = append(members, member)
	}
	return members
}

// Clear removes all members from the set.
func (s *Set) Clear() {
	s.members = make(map[string]struct{})
}

// IsEmpty returns true if the set is empty.
func (s *Set) IsEmpty() bool {
	return len(s.members) == 0
}
