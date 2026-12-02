package gblob

import (
	"fmt"
	"io"
	"reflect"
	"unsafe"
)

// PackedEncodable is an interface that can be implemented by types that want to
// provide a custom packed encoding.
//
// EncodePacked should be implemented with a value receiver, so that it is
// called regardless of whether a value or a pointer is being encoded.
// Types that implement it would normally also implement [PackedDecodable].
type PackedEncodable interface {

	// EncodePacked encodes the receiver into the specified writer.
	EncodePacked(writer TypedWriter) error
}

// NewLittleEndianPackedEncoder creates a new [PackedEncoder] that is
// configured to write its output in Little Endian order.
func NewLittleEndianPackedEncoder(out io.Writer) *PackedEncoder {
	return &PackedEncoder{
		out: NewLittleEndianWriter(out),
	}
}

// NewBigEndianPackedEncoder creates a new [PackedEncoder] that is configured
// to write its output in Big Endian order.
func NewBigEndianPackedEncoder(out io.Writer) *PackedEncoder {
	return &PackedEncoder{
		out: NewBigEndianWriter(out),
	}
}

// PackedEncoder encodes Go values in binary form by going through each field
// in sequence and serializing it without any padding.
//
// Booleans, sized integers (e.g. int32 or uint64), floats, strings, arrays,
// slices, maps, structs and pointers to these are supported. Strings, slices
// and maps are prefixed with their length as a uint64. Other types, such as
// int, uint, complex numbers and interfaces, result in an error.
//
// Types can provide a custom encoding by implementing [PackedEncodable].
//
// The output can be decoded with a [PackedDecoder] of the same byte order.
type PackedEncoder struct {
	out TypedWriter
}

// Encode encodes the specified source value into the underlying [io.Writer].
func (e *PackedEncoder) Encode(source any) error {
	return e.encodeValue(reflect.ValueOf(source))
}

func (e *PackedEncoder) encodeValue(value reflect.Value) error {
	if encodable, ok := reflect.TypeAssert[PackedEncodable](value); ok {
		return encodable.EncodePacked(e.out)
	}
	switch kind := value.Kind(); kind {
	case reflect.Pointer:
		return e.encodeValue(value.Elem())
	case reflect.Bool:
		if value.Bool() {
			return e.out.WriteUint8(uint8(0x01))
		} else {
			return e.out.WriteUint8(uint8(0x00))
		}
	case reflect.Uint8:
		return e.out.WriteUint8(uint8(value.Uint()))
	case reflect.Int8:
		return e.out.WriteInt8(int8(value.Int()))
	case reflect.Uint16:
		return e.out.WriteUint16(uint16(value.Uint()))
	case reflect.Int16:
		return e.out.WriteInt16(int16(value.Int()))
	case reflect.Uint32:
		return e.out.WriteUint32(uint32(value.Uint()))
	case reflect.Int32:
		return e.out.WriteInt32(int32(value.Int()))
	case reflect.Uint64:
		return e.out.WriteUint64(uint64(value.Uint()))
	case reflect.Int64:
		return e.out.WriteInt64(int64(value.Int()))
	case reflect.Float32:
		return e.out.WriteFloat32(float32(value.Float()))
	case reflect.Float64:
		return e.out.WriteFloat64(float64(value.Float()))
	case reflect.Array:
		count := value.Len()
		for i := range count {
			if err := e.encodeValue(value.Index(i)); err != nil {
				return err
			}
		}
		return nil
	case reflect.Slice:
		count := value.Len()
		if err := e.out.WriteUint64(uint64(count)); err != nil {
			return err
		}
		if value.Type().Elem().Kind() == reflect.Uint8 { // fast track
			return e.out.WriteBytes(value.Bytes())
		} else {
			for i := range count {
				if err := e.encodeValue(value.Index(i)); err != nil {
					return err
				}
			}
		}
		return nil
	case reflect.Map:
		count := value.Len()
		if err := e.out.WriteUint64(uint64(count)); err != nil {
			return err
		}
		entries := value.MapRange()
		for entries.Next() {
			entryKey := entries.Key()
			if err := e.encodeValue(entryKey); err != nil {
				return err
			}
			entryValue := entries.Value()
			if err := e.encodeValue(entryValue); err != nil {
				return err
			}
		}
		return nil
	case reflect.String:
		str := value.String()
		if err := e.out.WriteUint64(uint64(len(str))); err != nil {
			return err
		}
		data := unsafe.Slice(unsafe.StringData(str), len(str))
		if err := e.out.WriteBytes(data); err != nil {
			return err
		}
		return nil
	case reflect.Struct:
		fieldCount := value.NumField()
		for i := range fieldCount {
			field := value.Field(i)
			if err := e.encodeValue(field); err != nil {
				return err
			}
		}
		return nil
	default:
		return fmt.Errorf("unsupported type: %v", kind)
	}
}
