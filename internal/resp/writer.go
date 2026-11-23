// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

package resp

import (
	"bufio"
	"io"
	"strconv"
	"strings"
)

// Writer encodes RESP values to an underlying buffered writer.
type Writer struct {
	w   *bufio.Writer
	buf []byte
}

// NewWriter returns a Writer that writes to w.
func NewWriter(w io.Writer) *Writer {
	return &Writer{
		w:   bufio.NewWriter(w),
		buf: make([]byte, 64),
	}
}

// Flush writes any buffered data to the underlying io.Writer.
func (w *Writer) Flush() error {
	return w.w.Flush()
}

// WriteString writes a RESP simple string. It returns ErrInvalidValue if s
// contains CR or LF.
func (w *Writer) WriteString(s string) error {
	if strings.Contains(s, "\r") || strings.Contains(s, "\n") {
		return ErrInvalidValue
	}

	_, err := w.w.WriteString(string(simpleStringPrefix) + s + terminator)
	return err
}

// WriteError writes a RESP error. It returns ErrInvalidValue if s contains CR or LF.
func (w *Writer) WriteError(s string) error {
	if strings.Contains(s, "\r") || strings.Contains(s, "\n") {
		return ErrInvalidValue
	}

	_, err := w.w.WriteString(string(errorPrefix) + s + terminator)
	return err
}

// WriteInt writes a RESP integer.
func (w *Writer) WriteInt(i int64) error {
	str := strconv.FormatInt(i, 10)
	_, err := w.w.WriteString(string(integerPrefix) + str + terminator)
	return err
}

// WriteBulk writes a RESP bulk string. A nil slice writes a null bulk.
func (w *Writer) WriteBulk(s []byte) error {
	if s == nil {
		_, err := w.w.WriteString(string(bulkStringPrefix) + "-1" + terminator)
		return err
	}

	l := strconv.Itoa(len(s))
	_, err := w.w.WriteString(string(bulkStringPrefix) + l + terminator + string(s) + terminator)
	return err
}

// WriteArray writes a RESP array header for length elements.
// Pass -1 to write a null array. It returns ErrInvalidValue if length < -1.
func (w *Writer) WriteArray(length int) error {
	if length == -1 {
		_, err := w.w.WriteString(string(arrayPrefix) + "-1" + terminator)
		return err
	}
	if length < -1 {
		return ErrInvalidValue
	}

	l := strconv.Itoa(length)
	_, err := w.w.WriteString(string(arrayPrefix) + l + terminator)
	return err
}
