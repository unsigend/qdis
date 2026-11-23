// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

package resp

import (
	"bufio"
	"io"
	"strconv"
)

// Reader decodes RESP values from an underlying buffered reader.
type Reader struct {
	r *bufio.Reader
}

// NewReader returns a Reader that reads from r.
func NewReader(r io.Reader) *Reader {
	return &Reader{
		r: bufio.NewReader(r),
	}
}

// readSegment reads one CRLF-terminated line without the trailing CRLF.
func (r *Reader) readSegment() ([]byte, error) {
	line, err := r.r.ReadSlice('\n')

	if err != nil {
		return nil, err
	}

	if len(line) < 2 || line[len(line)-2] != '\r' {
		return nil, ErrBadFmt
	}

	return append([]byte(nil), line[:len(line)-2]...), nil
}

// readHeader reads an array header and returns the element count.
func (r *Reader) readHeader() (int, error) {
	seg, err := r.readSegment()
	if err != nil {
		return 0, err
	}

	if len(seg) < 1 {
		return 0, ErrBadFmt
	}

	if seg[0] != arrayPrefix {
		return 0, ErrInvalidValue
	}

	length, err := strconv.Atoi(string(seg[1:]))
	if err != nil {
		return 0, err
	}

	if length < 1 { // commands require at least one element
		return 0, ErrInvalidValue
	}

	return length, nil
}

// ReadBulk reads a RESP bulk string. A null bulk returns nil, nil.
func (r *Reader) ReadBulk() ([]byte, error) {
	seg, err := r.readSegment()
	if err != nil {
		return nil, err
	}

	if len(seg) < 1 {
		return nil, ErrBadFmt
	}

	if seg[0] != bulkStringPrefix {
		return nil, ErrInvalidValue
	}

	length, err := strconv.Atoi(string(seg[1:]))
	if err != nil {
		return nil, err
	}

	if length == -1 { // nil bulk string
		return nil, nil
	}
	if length < 0 {
		return nil, ErrInvalidValue
	}

	if length > maxBulk {
		return nil, ErrTooLargeBulk
	}

	buf := make([]byte, length)
	if _, err := io.ReadFull(r.r, buf); err != nil {
		return nil, err
	}

	crlf := make([]byte, 2)
	if _, err := io.ReadFull(r.r, crlf); err != nil {
		return nil, err
	}
	if crlf[0] != '\r' || crlf[1] != '\n' {
		return nil, ErrBadFmt
	}

	return buf, nil
}

// ReadCmd reads one RESP array of bulk strings as a command.
func (r *Reader) ReadCmd() ([][]byte, error) {
	var cmd [][]byte

	length, err := r.readHeader()
	if err != nil {
		return nil, err
	}

	for range length {
		bulk, err := r.ReadBulk()
		if err != nil {
			return nil, err
		}
		cmd = append(cmd, bulk)
	}

	return cmd, nil
}

// ReadString reads a RESP simple string.
func (r *Reader) ReadString() (string, error) {
	seg, err := r.readSegment()
	if err != nil {
		return "", err
	}

	if len(seg) < 1 {
		return "", ErrBadFmt
	}

	if seg[0] != simpleStringPrefix {
		return "", ErrInvalidValue
	}

	return string(seg[1:]), nil
}

// ReadError reads a RESP error message string (without writing a Go error for the payload).
func (r *Reader) ReadError() (string, error) {
	seg, err := r.readSegment()
	if err != nil {
		return "", err
	}

	if len(seg) < 1 {
		return "", ErrBadFmt
	}

	if seg[0] != errorPrefix {
		return "", ErrInvalidValue
	}

	return string(seg[1:]), nil
}

// ReadInt reads a RESP integer.
func (r *Reader) ReadInt() (int64, error) {
	seg, err := r.readSegment()
	if err != nil {
		return 0, err
	}

	if len(seg) < 1 {
		return 0, ErrBadFmt
	}

	if seg[0] != integerPrefix {
		return 0, ErrInvalidValue
	}

	return strconv.ParseInt(string(seg[1:]), 10, 64)
}
