// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

package deque

import (
	"errors"
	"strconv"
	"testing"
)

func elements(d *Deque) []string {
	out := make([]string, d.Size())
	for i := 0; i < d.Size(); i++ {
		v, err := d.Index(i)
		if err != nil {
			panic(err)
		}
		out[i] = v
	}
	return out
}

func TestPushPopOrder(t *testing.T) {
	tests := []struct {
		name string
		run  func(*Deque)
		want []string
	}{
		{
			name: "push back then pop front",
			run: func(d *Deque) {
				d.PushBack("a")
				d.PushBack("b")
				d.PushBack("c")
			},
			want: []string{"a", "b", "c"},
		},
		{
			name: "push front then pop back",
			run: func(d *Deque) {
				d.PushFront("a")
				d.PushFront("b")
				d.PushFront("c")
			},
			want: []string{"c", "b", "a"},
		},
		{
			name: "mixed ends",
			run: func(d *Deque) {
				d.PushBack("b")
				d.PushFront("a")
				d.PushBack("c")
			},
			want: []string{"a", "b", "c"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := New()
			tt.run(d)
			got := elements(d)
			if len(got) != len(tt.want) {
				t.Fatalf("len = %d, want %d (%v)", len(got), len(tt.want), got)
			}
			for i := range tt.want {
				if got[i] != tt.want[i] {
					t.Fatalf("elements = %v, want %v", got, tt.want)
				}
			}
			for i := 0; i < len(tt.want); i++ {
				v, err := d.PopFront()
				if err != nil {
					t.Fatalf("PopFront: %v", err)
				}
				if v != tt.want[i] {
					t.Fatalf("PopFront = %q, want %q", v, tt.want[i])
				}
			}
			if !d.IsEmpty() {
				t.Fatalf("IsEmpty = false after drain")
			}
		})
	}
}

func TestEmptyOps(t *testing.T) {
	d := New()
	tests := []struct {
		name    string
		run     func(*Deque) (string, error)
		wantErr error
	}{
		{name: "PopFront", run: (*Deque).PopFront, wantErr: ErrEmpty},
		{name: "PopBack", run: (*Deque).PopBack, wantErr: ErrEmpty},
		{name: "Front", run: (*Deque).Front, wantErr: ErrEmpty},
		{name: "Back", run: (*Deque).Back, wantErr: ErrEmpty},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.run(d)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestIndex(t *testing.T) {
	d := New()
	d.PushBack("a")
	d.PushBack("b")
	d.PushBack("c")

	tests := []struct {
		name    string
		index   int
		want    string
		wantErr error
	}{
		{name: "first", index: 0, want: "a"},
		{name: "middle", index: 1, want: "b"},
		{name: "last", index: 2, want: "c"},
		{name: "negative", index: -1, wantErr: ErrIndexOutOfRange},
		{name: "too large", index: 3, wantErr: ErrIndexOutOfRange},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := d.Index(tt.index)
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

func TestGrowPreservesOrder(t *testing.T) {
	d := New()
	n := defaultCapacity + 5
	for i := 0; i < n; i++ {
		d.PushBack(strconv.Itoa(i))
	}
	if d.Size() != n {
		t.Fatalf("Size = %d, want %d", d.Size(), n)
	}
	if len(d.buf) < n {
		t.Fatalf("cap = %d, want >= %d", len(d.buf), n)
	}
	for i := 0; i < n; i++ {
		got, err := d.Index(i)
		if err != nil {
			t.Fatalf("Index(%d): %v", i, err)
		}
		want := strconv.Itoa(i)
		if got != want {
			t.Fatalf("Index(%d) = %q, want %q", i, got, want)
		}
	}
}

func TestWrapAround(t *testing.T) {
	d := New()
	// Shift head toward the end, then wrap with more pushes.
	for i := 0; i < defaultCapacity-2; i++ {
		d.PushBack("x")
	}
	for i := 0; i < defaultCapacity-2; i++ {
		if _, err := d.PopFront(); err != nil {
			t.Fatalf("PopFront: %v", err)
		}
	}
	d.PushBack("a")
	d.PushBack("b")
	d.PushFront("z")
	got := elements(d)
	want := []string{"z", "a", "b"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
	back, err := d.Back()
	if err != nil || back != "b" {
		t.Fatalf("Back = %q, %v; want b", back, err)
	}
	front, err := d.Front()
	if err != nil || front != "z" {
		t.Fatalf("Front = %q, %v; want z", front, err)
	}
}

func TestGrowWhileWrapped(t *testing.T) {
	d := New()
	for i := 0; i < defaultCapacity; i++ {
		d.PushBack(strconv.Itoa(i))
	}
	for i := 0; i < defaultCapacity/2; i++ {
		if _, err := d.PopFront(); err != nil {
			t.Fatalf("PopFront: %v", err)
		}
	}
	for i := 0; i < defaultCapacity/2+1; i++ {
		d.PushBack("w" + strconv.Itoa(i))
	}
	// length == defaultCapacity+1 triggers grow while still logically after wrap.
	if d.Size() != defaultCapacity+1 {
		t.Fatalf("Size = %d, want %d", d.Size(), defaultCapacity+1)
	}
	for i := 0; i < defaultCapacity/2; i++ {
		got, err := d.Index(i)
		if err != nil {
			t.Fatalf("Index(%d): %v", i, err)
		}
		want := strconv.Itoa(defaultCapacity/2 + i)
		if got != want {
			t.Fatalf("Index(%d) = %q, want %q", i, got, want)
		}
	}
	for i := 0; i < defaultCapacity/2+1; i++ {
		idx := defaultCapacity/2 + i
		got, err := d.Index(idx)
		if err != nil {
			t.Fatalf("Index(%d): %v", idx, err)
		}
		want := "w" + strconv.Itoa(i)
		if got != want {
			t.Fatalf("Index(%d) = %q, want %q", idx, got, want)
		}
	}
}

func TestPopBackFront(t *testing.T) {
	d := New()
	d.PushBack("a")
	d.PushBack("b")
	d.PushBack("c")

	v, err := d.PopBack()
	if err != nil || v != "c" {
		t.Fatalf("PopBack = %q, %v; want c", v, err)
	}
	v, err = d.PopFront()
	if err != nil || v != "a" {
		t.Fatalf("PopFront = %q, %v; want a", v, err)
	}
	if d.Size() != 1 {
		t.Fatalf("Size = %d, want 1", d.Size())
	}
	v, err = d.PopBack()
	if err != nil || v != "b" {
		t.Fatalf("PopBack = %q, %v; want b", v, err)
	}
}

func TestClear(t *testing.T) {
	d := New()
	for i := 0; i < defaultCapacity+3; i++ {
		d.PushBack(strconv.Itoa(i))
	}
	d.Clear()
	if !d.IsEmpty() || d.Size() != 0 {
		t.Fatalf("after Clear: empty=%v size=%d", d.IsEmpty(), d.Size())
	}
	if _, err := d.PopFront(); !errors.Is(err, ErrEmpty) {
		t.Fatalf("PopFront after Clear err = %v, want ErrEmpty", err)
	}
	d.PushBack("x")
	got, err := d.Front()
	if err != nil || got != "x" {
		t.Fatalf("Front after Clear+Push = %q, %v", got, err)
	}
}
