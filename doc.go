// Package gblob (Go Blob) provides utilities for writing and reading binary
// primitives.
//
// While Go does have the [encoding/binary] and [encoding/gob] packages, they
// have certain limitations that this package attempts to overcome at the cost
// of other limitations.
//
// The package provides three independent APIs:
//
//   - [Block] places values at specific offsets inside a byte slice.
//     See [LittleEndianBlock] and [BigEndianBlock].
//   - [TypedWriter] and [TypedReader] write and read values sequentially
//     to an [io.Writer] and from an [io.Reader], without allocating memory.
//   - [PackedEncoder] and [PackedDecoder] marshal and unmarshal whole data
//     structures, including structs, slices, maps and strings.
//
// Every API is available in a Little Endian and a Big Endian variant.
package gblob
