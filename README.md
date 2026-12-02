# Go Blob

[![Go Reference](https://pkg.go.dev/badge/github.com/mokiat/gblob.svg)](https://pkg.go.dev/github.com/mokiat/gblob)
[![Build Status](https://github.com/mokiat/gblob/actions/workflows/go.yml/badge.svg)](https://github.com/mokiat/gblob/actions/workflows/go.yml)
[![Go Version](https://img.shields.io/github/go-mod/go-version/mokiat/gblob)](go.mod)
[![License](https://img.shields.io/github/license/mokiat/gblob)](LICENSE)

A Go package for writing and reading primitive types to and from byte sequences, plus a packed binary encoder for whole data structures.

| API | Use it for |
| --- | --- |
| [Block](#block-api) | Reading and writing values at specific offsets inside a `[]byte` |
| [TypedWriter / TypedReader](#typedwriter--typedreader-api) | Streaming primitive values to an `io.Writer` or from an `io.Reader` |
| [PackedEncoder / PackedDecoder](#packedencoder--packeddecoder-api) | Serializing structs, arrays, slices, maps and strings |

Every API comes in a **Little Endian** and a **Big Endian** variant.


## Installation

```sh
go get github.com/mokiat/gblob
```


## User's Guide

For the complete documentation, check the [Go Reference](https://pkg.go.dev/github.com/mokiat/gblob).


### Block API

The **Block** API places values of concrete primitive types at specific offsets inside a byte slice. It is up to the caller to ensure that the slice is large enough.

```go
offset := 4
block := make(gblob.LittleEndianBlock, 32)
block.SetFloat32(offset, 3.5)
fmt.Println(block.Float32(offset)) // 3.5
```

This API is similar to Go's `binary.ByteOrder`, but it is slightly more compact, has helpers for more primitive types (including signed integers and floats) and takes an offset into the byte slice for better readability.

Implementations: `LittleEndianBlock` and `BigEndianBlock`.


### TypedWriter / TypedReader API

The **TypedWriter** API writes concrete primitive types to an `io.Writer`. No padding or alignment is added to the output.

```go
var buffer bytes.Buffer
writer := gblob.NewLittleEndianWriter(&buffer)
if err := writer.WriteUint64(0x13743521FA954321); err != nil {
	return err
}
```

The **TypedReader** API reads concrete primitive types from an `io.Reader`. It can also skip bytes, using `Seek` when the reader supports it.

```go
buffer := bytes.NewBuffer([]byte{
	0x13, 0x14, 0x15, 0x16, 0x17, 0x18, 0x19, 0x20,
})
reader := gblob.NewLittleEndianReader(buffer)
value, err := reader.ReadUint64()
```

Constructors: `NewLittleEndianWriter` / `NewBigEndianWriter` and `NewLittleEndianReader` / `NewBigEndianReader`.

> [!TIP]
> Both types reuse an internal 8-byte buffer, so reading and writing values does not allocate memory.


### PackedEncoder / PackedDecoder API

The **PackedEncoder** API marshals a data structure to a binary sequence, field by field and without any padding.

```go
type Point struct {
	X float32
	Y float32
}

var buffer bytes.Buffer
encoder := gblob.NewLittleEndianPackedEncoder(&buffer)
if err := encoder.Encode(Point{X: 3.14, Y: 2.71}); err != nil {
	return err
}
```

The **PackedDecoder** API unmarshals a data structure from a binary sequence that was produced by a `PackedEncoder`. The target must be a non-nil pointer.

```go
var point Point
decoder := gblob.NewLittleEndianPackedDecoder(&buffer)
if err := decoder.Decode(&point); err != nil {
	return err
}
```

Constructors: `NewLittleEndianPackedEncoder` / `NewBigEndianPackedEncoder` and `NewLittleEndianPackedDecoder` / `NewBigEndianPackedDecoder`.

This is similar to Go's `binary.Write` and `binary.Read`, except that it also supports slices, maps and strings.

#### Supported types

| Type | Encoding |
| --- | --- |
| `bool` | 1 byte |
| `int8` … `int64`, `uint8` … `uint64` | 1, 2, 4 or 8 bytes |
| `float32`, `float64` | 4 or 8 bytes (IEEE 754) |
| `string`, slices, maps | `uint64` length, followed by the items |
| arrays, structs | the items or fields, one after another |
| pointers | the value being pointed to |

Platform-dependent types (`int`, `uint`, `uintptr`), complex numbers, interfaces, channels and functions are not supported.

#### Custom encoding

A type can provide its own encoding by implementing `PackedEncodable` and `PackedDecodable`. Implement `EncodePacked` with a **value** receiver and `DecodePacked` with a **pointer** receiver, so that the methods are used wherever the type appears: as the top-level value, as a struct field, or inside a slice, array or map.

```go
type Color struct {
	R, G, B uint8
}

func (c Color) EncodePacked(writer gblob.TypedWriter) error {
	return writer.WriteBytes([]byte{c.R, c.G, c.B})
}

func (c *Color) DecodePacked(reader gblob.TypedReader) error {
	var data [3]byte
	if err := reader.ReadBytes(data[:]); err != nil {
		return err
	}
	c.R, c.G, c.B = data[0], data[1], data[2]
	return nil
}
```


## Performance

The benchmarks compare this library against Go's `binary` and `gob` packages, since those are the closest in terms of features.

| Comparison | Time | Memory | Allocations |
| --- | ---: | ---: | ---: |
| [`Block`](#block-api-1) vs `binary.ByteOrder` | +6% | same | same |
| [`TypedWriter`](#typedwriter) vs `binary.Write` | **−85%** | **−100%** | **−100%** |
| [`TypedReader`](#typedreader) vs `binary.Read` | **−77%** | **−100%** | **−100%** |
| [`PackedEncoder`](#packedencoder) vs `gob.Encoder` | **−24%** | **−92%** | **−86%** |
| [`PackedDecoder`](#packeddecoder) vs `gob.Decoder` | **−53%** | **−81%** | **−98%** |

Values are medians of 10 runs, summarized with [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat). The `±` figures are 95% confidence intervals. Results were measured with Go 1.27 on the following hardware:

```
goos: linux
goarch: amd64
cpu: AMD Ryzen 7 3700X 8-Core Processor
```

The benchmarks are in [`bench_test.go`](bench_test.go). To run them yourself:

```sh
go test -benchmem -run='^$' -bench '^Benchmark' -count 10 . | tee bench.txt
benchstat bench.txt
```

Adjust the `^Benchmark` regex to focus on specific benchmarks, and add `-cpuprofile bench.pprof` if profiling is desired.

> [!NOTE]
> Take these results with a grain of salt and do your own measurements for your particular use case.


### Block API

Each operation writes and then reads back 1024 `uint32` values.

| Approach | Time / op | Memory / op | Allocations / op |
| --- | ---: | ---: | ---: |
| `Block` | 3.19 µs ± 2% | 0 B | 0 |
| `binary.ByteOrder` | 2.99 µs ± 2% | 0 B | 0 |

Both APIs perform about the same, so the choice comes down to ease of use and personal preference.


### TypedWriter

Each operation writes 1024 `uint32` values to a `bytes.Buffer`.

| Approach | Time / op | Memory / op | Allocations / op |
| --- | ---: | ---: | ---: |
| `TypedWriter` | **7.20 µs** ± 3% | **0 B** | **0** |
| `binary.Write` | 46.60 µs ± 3% | 4.0 KiB | 1,024 |

`TypedWriter` is about **6.5× faster** and does not allocate memory per write.


### TypedReader

Each operation reads 1024 `uint32` values from a `bytes.Reader`.

| Approach | Time / op | Memory / op | Allocations / op |
| --- | ---: | ---: | ---: |
| `TypedReader` | **11.07 µs** ± 3% | **0 B** | **0** |
| `binary.Read` | 47.74 µs ± 8% | 4.0 KiB | 1,024 |

`TypedReader` is about **4.3× faster** and does not allocate memory per read.


### PackedEncoder

Each operation encodes 1024 structs, each containing primitives, a `[32]byte` array, a nested struct and a `[]uint64` slice of 256 items. Since `binary.Write` lacks support for slices, `gob.Encoder` is the closer comparison.

| Approach | Time / op | Memory / op | Allocations / op |
| --- | ---: | ---: | ---: |
| `PackedEncoder` | **7.71 ms** ± 4% | **177 KiB** | **3,072** |
| `gob.Encoder` | 10.09 ms ± 1% | 2.20 MiB | 22,528 |

`PackedEncoder` is about **24% faster** and allocates **92% less** memory.

> [!WARNING]
> The benchmark creates a new encoder for each `Encode` call (i.e. `gob.NewEncoder(out).Encode(&target)`), which is arguably the more common scenario (saving an asset, writing a response). When a single `gob.Encoder` is reused to encode many items to a stream, it is significantly faster than `PackedEncoder`, likely due to its type caching.


### PackedDecoder

Each operation decodes the 1024 structs produced by the encoder benchmark.

| Approach | Time / op | Memory / op | Allocations / op |
| --- | ---: | ---: | ---: |
| `PackedDecoder` | **18.69 ms** ± 6% | **2.16 MiB** | **5,120** |
| `gob.Decoder` | 39.37 ms ± 2% | 11.07 MiB | 206,848 |

`PackedDecoder` is about **2.1× faster** and allocates **81% less** memory.

> [!WARNING]
> The benchmark creates a new decoder for each `Decode` call (i.e. `gob.NewDecoder(in).Decode(&target)`), which is arguably the more common scenario (loading an asset, reading a request). When a single `gob.Decoder` is reused to read many items from a stream, it is significantly faster than `PackedDecoder`, likely due to its type caching.
