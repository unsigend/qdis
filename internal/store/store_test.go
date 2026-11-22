// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

package store

import (
	"errors"
	"strconv"
	"testing"
	"time"
)

func TestStoreGetSetDelete(t *testing.T) {
	tests := []struct {
		name    string
		run     func(*Store) (string, error)
		want    string
		wantErr error
	}{
		{
			name: "missing",
			run: func(s *Store) (string, error) {
				return s.Get("k")
			},
			wantErr: ErrKeyNotFound,
		},
		{
			name: "set then get",
			run: func(s *Store) (string, error) {
				s.Set("k", "v")
				return s.Get("k")
			},
			want: "v",
		},
		{
			name: "overwrite",
			run: func(s *Store) (string, error) {
				s.Set("k", "a")
				s.Set("k", "b")
				return s.Get("k")
			},
			want: "b",
		},
		{
			name: "delete missing then get",
			run: func(s *Store) (string, error) {
				s.Delete("k")
				return s.Get("k")
			},
			wantErr: ErrKeyNotFound,
		},
		{
			name: "delete existing",
			run: func(s *Store) (string, error) {
				s.Set("k", "v")
				s.Delete("k")
				return s.Get("k")
			},
			wantErr: ErrKeyNotFound,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.run(NewStore())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStoreExpireGet(t *testing.T) {
	tests := []struct {
		name      string
		expireAt  func() int64
		want      string
		wantErr   error
		wantAlive bool
	}{
		{
			name:     "expire in the past",
			expireAt: func() int64 { return time.Now().UnixMilli() - 1 },
			wantErr:  ErrKeyNotFound,
		},
		{
			name:      "expire in the future",
			expireAt:  func() int64 { return time.Now().UnixMilli() + 60_000 },
			want:      "v",
			wantAlive: true,
		},
		{
			name:      "no expire",
			expireAt:  func() int64 { return 0 },
			want:      "v",
			wantAlive: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewStore()
			s.Set("k", "v")
			s.db["k"].expireAt = tt.expireAt()
			got, err := s.Get("k")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Get err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if s.Exists("k") != 0 {
					t.Fatalf("Exists after expire = %d, want 0", s.Exists("k"))
				}
				return
			}
			if got != tt.want {
				t.Fatalf("Get = %q, want %q", got, tt.want)
			}
			if tt.wantAlive && s.Exists("k") != 1 {
				t.Fatalf("Exists = %d, want 1", s.Exists("k"))
			}
		})
	}
}

func TestExpireCycle(t *testing.T) {
	frozen := time.UnixMilli(1_000_000)
	s := NewStore()
	s.now = func() time.Time { return frozen }
	const n = 40
	for i := 0; i < n; i++ {
		k := strconv.Itoa(i)
		s.Set(k, "v")
		s.db[k].expireAt = frozen.UnixMilli() - 1
	}
	deleted := s.ExpireCycle()
	if deleted != expireCycleCount {
		t.Fatalf("deleted = %d, want %d", deleted, expireCycleCount)
	}
	if len(s.db) != n-expireCycleCount {
		t.Fatalf("len(db) = %d, want %d", len(s.db), n-expireCycleCount)
	}
}

func TestTypeAndWrongType(t *testing.T) {
	const (
		typeNone   = "none"
		typeString = "string"
	)
	s := NewStore()
	if got := s.Type("k"); got != typeNone {
		t.Fatalf("missing Type = %q, want %s", got, typeNone)
	}
	s.Set("k", "v")
	if got := s.Type("k"); got != typeString {
		t.Fatalf("string Type = %q, want %s", got, typeString)
	}
	if _, err := s.ListPush("k", OrderLeft, "x"); !errors.Is(err, ErrWrongType) {
		t.Fatalf("ListPush after SET err = %v, want ErrWrongType", err)
	}
	if got := s.Type("k"); got != typeString {
		t.Fatalf("Type after failed ListPush = %q, want %s", got, typeString)
	}
	s.db["k"].val = 1
	if _, err := s.Get("k"); !errors.Is(err, ErrWrongType) {
		t.Fatalf("Get err = %v, want ErrWrongType", err)
	}
	if _, err := s.Incr("k", 1); !errors.Is(err, ErrWrongType) {
		t.Fatalf("Incr err = %v, want ErrWrongType", err)
	}
	if _, err := s.Append("k", "x"); !errors.Is(err, ErrWrongType) {
		t.Fatalf("Append err = %v, want ErrWrongType", err)
	}
}
