// qdis - An efficient in-memory cache in Go
// Copyright (C) 2026 - 2027 Yixiang Qiu. All rights reserved.
// Use of this source code is governed by GPL-3. See LICENSE.

// Package resp implements Redis Serialization Protocol (RESP) encoding and decoding.
// See https://redis.io/docs/latest/develop/reference/protocol-spec/
package resp

import "errors"

const (
	simpleStringPrefix byte = '+'
	errorPrefix        byte = '-'
	integerPrefix      byte = ':'
	bulkStringPrefix   byte = '$'
	arrayPrefix        byte = '*'
)

const terminator = "\r\n"

// ErrInvalidValue is returned when a RESP value is not valid for the operation.
var ErrInvalidValue = errors.New("invalid value")

// ErrBadFmt is returned when input does not follow RESP framing.
var ErrBadFmt = errors.New("bad format")

// ErrTooLargeBulk is returned when a bulk string exceeds the allowed size.
var ErrTooLargeBulk = errors.New("bulk size too large")

const maxBulk = 512 * 1024 * 1024 // 512MiB
