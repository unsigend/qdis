// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

package hash

import (
	"errors"
	"testing"
)

func TestSetGetDelete(t *testing.T) {
	h := New()
	if _, ok := h.Get("f"); ok {
		t.Fatalf("Get missing = ok")
	}
	h.Set("f", "v")
	got, ok := h.Get("f")
	if !ok || got != "v" {
		t.Fatalf("Get = %q, %v; want v, true", got, ok)
	}
	h.Set("f", "")
	got, ok = h.Get("f")
	if !ok || got != "" {
		t.Fatalf("Get empty = %q, %v; want \"\", true", got, ok)
	}
	h.Delete("f")
	if _, ok := h.Get("f"); ok {
		t.Fatalf("Get after Delete = ok")
	}
	if h.Size() != 0 {
		t.Fatalf("Size = %d, want 0", h.Size())
	}
}

func TestSetMany(t *testing.T) {
	tests := []struct {
		name      string
		keys      []string
		values    []string
		wantAdded int
		wantErr   error
		wantSize  int
		wantGet   map[string]string
	}{
		{
			name:      "add two",
			keys:      []string{"f1", "f2"},
			values:    []string{"v1", "v2"},
			wantAdded: 2,
			wantSize:  2,
			wantGet:   map[string]string{"f1": "v1", "f2": "v2"},
		},
		{
			name:      "update existing",
			keys:      []string{"f1"},
			values:    []string{"v1"},
			wantAdded: 0,
			wantSize:  1,
			wantGet:   map[string]string{"f1": "v1"},
		},
		{
			name:      "duplicate field in one call",
			keys:      []string{"f", "f"},
			values:    []string{"a", "b"},
			wantAdded: 1,
			wantSize:  1,
			wantGet:   map[string]string{"f": "b"},
		},
		{
			name:    "unbalanced",
			keys:    []string{"f1", "f2"},
			values:  []string{"v1"},
			wantErr: ErrUnbalancedKV,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := New()
			if tt.name == "update existing" {
				h.Set("f1", "old")
			}
			added, err := h.SetMany(tt.keys, tt.values)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if added != tt.wantAdded {
				t.Fatalf("added = %d, want %d", added, tt.wantAdded)
			}
			if h.Size() != tt.wantSize {
				t.Fatalf("Size = %d, want %d", h.Size(), tt.wantSize)
			}
			for k, want := range tt.wantGet {
				got, ok := h.Get(k)
				if !ok || got != want {
					t.Fatalf("Get(%q) = %q, %v; want %q, true", k, got, ok, want)
				}
			}
		})
	}
}

func TestClear(t *testing.T) {
	h := New()
	h.Set("a", "1")
	h.Set("b", "2")
	h.Clear()
	if h.Size() != 0 {
		t.Fatalf("Size after Clear = %d, want 0", h.Size())
	}
	if _, ok := h.Get("a"); ok {
		t.Fatalf("Get after Clear = ok")
	}
}
