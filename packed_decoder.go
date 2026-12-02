package gblob

import (
	"fmt"
	"io"
	"reflect"
	"unsafe"
)

var (
	decodableType = reflect.TypeFor[PackedDecodable]()
)

// PackedDecodable is an interface that can be implemented by types that want to
// provide a custom packed decoding.
//
// DecodePacked should be implemented with a pointer receiver, so that it can
// modify the value being decoded. The matching [PackedEncodable]
// implementation should use a value receiver.
type PackedDecodable interface {

	// DecodePacked decodes the receiver from the specified reader.
	DecodePacked(reader TypedReader) error
}

// NewLittleEndianPackedDecoder creates a new [PackedDecoder] that is
// configured to read its input in Little Endian order.
func NewLittleEndianPackedDecoder(in io.Reader) *PackedDecoder {
	return &PackedDecoder{
		in: NewLittleEndianReader(in),
	}
}

// NewBigEndianPackedDecoder creates a new [PackedDecoder] that is configured
// to read its input in Big Endian order.
func NewBigEndianPackedDecoder(in io.Reader) *PackedDecoder {
	return &PackedDecoder{
		in: NewBigEndianReader(in),
	}
}

// PackedDecoder decodes Go values from the binary form produced by a
// [PackedEncoder] of the same byte order, by going through each field in
// sequence and deserializing it without any padding.
//
// The same types as with [PackedEncoder] are supported. Types can provide a
// custom decoding by implementing [PackedDecodable].
type PackedDecoder struct {
	in TypedReader
}

// Decode decodes the specified target value from the underlying [io.Reader].
//
// The target must be a non-nil pointer, unless its type implements
// [PackedDecodable] itself (e.g. a slice type with a value receiver that
// decodes into its existing elements). Otherwise an error is returned.
func (d *PackedDecoder) Decode(target any) error {
	value := reflect.ValueOf(target)
	if !value.IsValid() {
		return fmt.Errorf("invalid decode target: nil")
	}
	if value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return fmt.Errorf("invalid decode target: nil %v", value.Type())
		}
	} else if !value.Type().Implements(decodableType) {
		return fmt.Errorf("invalid decode target: non-pointer %v", value.Type())
	}
	return d.decodeValue(value)
}

func (d *PackedDecoder) decodeValue(value reflect.Value) error {
	if value.Type().Implements(decodableType) {
		if value.Kind() == reflect.Pointer && value.IsNil() {
			value.Set(reflect.New(value.Type().Elem()))
		}
		decodable, _ := reflect.TypeAssert[PackedDecodable](value)
		return decodable.DecodePacked(d.in)
	}
	switch kind := value.Kind(); kind {
	case reflect.Pointer:
		if value.IsNil() {
			value.Set(reflect.New(value.Type().Elem()))
		}
		return d.decodeValue(value.Elem())
	case reflect.Bool:
		v, err := d.in.ReadUint8()
		if err != nil {
			return err
		}
		value.SetBool(v > 0x00)
		return nil
	case reflect.Uint8:
		v, err := d.in.ReadUint8()
		if err != nil {
			return err
		}
		value.SetUint(uint64(v))
		return nil
	case reflect.Int8:
		v, err := d.in.ReadInt8()
		if err != nil {
			return err
		}
		value.SetInt(int64(v))
		return nil
	case reflect.Uint16:
		v, err := d.in.ReadUint16()
		if err != nil {
			return err
		}
		value.SetUint(uint64(v))
		return nil
	case reflect.Int16:
		v, err := d.in.ReadInt16()
		if err != nil {
			return err
		}
		value.SetInt(int64(v))
		return nil
	case reflect.Uint32:
		v, err := d.in.ReadUint32()
		if err != nil {
			return err
		}
		value.SetUint(uint64(v))
		return nil
	case reflect.Int32:
		v, err := d.in.ReadInt32()
		if err != nil {
			return err
		}
		value.SetInt(int64(v))
		return nil
	case reflect.Uint64:
		v, err := d.in.ReadUint64()
		if err != nil {
			return err
		}
		value.SetUint(uint64(v))
		return nil
	case reflect.Int64:
		v, err := d.in.ReadInt64()
		if err != nil {
			return err
		}
		value.SetInt(int64(v))
		return nil
	case reflect.Float32:
		v, err := d.in.ReadFloat32()
		if err != nil {
			return err
		}
		value.SetFloat(float64(v))
		return nil
	case reflect.Float64:
		v, err := d.in.ReadFloat64()
		if err != nil {
			return err
		}
		value.SetFloat(float64(v))
		return nil
	case reflect.Array:
		return d.decodeElements(value)
	case reflect.Struct:
		fieldCount := value.NumField()
		for i := range fieldCount {
			field := value.Field(i)
			// Fields are addressable, so if the field type implements
			// PackedDecodable with a pointer receiver, the method is called
			// through the field's address.
			if reflect.PointerTo(field.Type()).Implements(decodableType) {
				decodable, _ := reflect.TypeAssert[PackedDecodable](field.Addr())
				if err := decodable.DecodePacked(d.in); err != nil {
					return err
				}
				continue
			}
			if err := d.decodeValue(field); err != nil {
				return err
			}
		}
		return nil
	case reflect.Slice:
		count, err := d.in.ReadUint64()
		if err != nil {
			return err
		}
		if value.Type().Elem().Kind() == reflect.Uint8 { // fast track
			// Allocate the slice with the target type directly, since the
			// element type may be a named byte type (e.g. []MyByte), which
			// cannot be converted from []uint8.
			data := reflect.MakeSlice(value.Type(), int(count), int(count))
			if err := d.in.ReadBytes(data.Bytes()); err != nil {
				return err
			}
			value.Set(data)
			return nil
		}
		value.Set(reflect.MakeSlice(value.Type(), int(count), int(count)))
		return d.decodeElements(value)
	case reflect.Map:
		count, err := d.in.ReadUint64()
		if err != nil {
			return err
		}
		value.Set(reflect.MakeMapWithSize(value.Type(), int(count)))
		for range count {
			entryKey := reflect.New(value.Type().Key())
			if err := d.decodeValue(entryKey); err != nil {
				return err
			}
			entryValue := reflect.New(value.Type().Elem())
			if err := d.decodeValue(entryValue); err != nil {
				return err
			}
			value.SetMapIndex(entryKey.Elem(), entryValue.Elem())
		}
		return nil
	case reflect.String:
		count, err := d.in.ReadUint64()
		if err != nil {
			return err
		}
		data := make([]byte, count)
		if err := d.in.ReadBytes(data); err != nil {
			return err
		}
		value.SetString(unsafe.String(unsafe.SliceData(data), len(data)))
		return nil
	default:
		return fmt.Errorf("unsupported type: %v", kind)
	}
}

// decodeElements decodes the elements of the specified array or slice.
//
// Elements are addressable, so if the element type implements
// PackedDecodable with a pointer receiver, the method is called through each
// element's address. The check is performed once for the element type
// instead of for each element.
func (d *PackedDecoder) decodeElements(value reflect.Value) error {
	if reflect.PointerTo(value.Type().Elem()).Implements(decodableType) {
		for i := range value.Len() {
			decodable, _ := reflect.TypeAssert[PackedDecodable](value.Index(i).Addr())
			if err := decodable.DecodePacked(d.in); err != nil {
				return err
			}
		}
		return nil
	}
	for i := range value.Len() {
		if err := d.decodeValue(value.Index(i)); err != nil {
			return err
		}
	}
	return nil
}
