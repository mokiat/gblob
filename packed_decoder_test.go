package gblob_test

import (
	"bytes"
	"fmt"
	"reflect"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mokiat/gblob"
)

var _ = Describe("PackedDecoder", func() {
	var (
		buffer  *bytes.Buffer
		decoder *gblob.PackedDecoder
	)

	seq := func(values ...uint8) []uint8 {
		return values
	}

	type CustomBytes []uint8

	type CustomByte uint8

	type CustomByteElems []CustomByte

	type CustomArray [3]uint16

	type CustomSlice []uint16

	type CustomString string

	type CustomStruct struct {
		A uint16
		B *uint8
		C uint8
	}

	type CustomDecodableStruct struct {
		A uint8
		D testDecodable
	}

	type CustomCodableStruct struct {
		A uint8
		C testCodable
	}

	BeforeEach(func() {
		buffer = new(bytes.Buffer)
		decoder = gblob.NewLittleEndianPackedDecoder(buffer)
	})

	DescribeTable("types",
		func(data []byte, target any, expected any) {
			buffer.Write(data)
			Expect(decoder.Decode(target)).To(Succeed())
			Expect(target).To(Equal(expected))
		},
		Entry("bool",
			seq(0x01),
			new(false),
			new(true),
		),
		Entry("*bool",
			seq(0x01),
			new((*bool)(nil)),
			new(new(true)),
		),
		Entry("uint8",
			seq(0x3F),
			new(uint8(0x00)),
			new(uint8(0x3F)),
		),
		Entry("*uint8",
			seq(0x3F),
			new((*uint8)(nil)),
			new(new(uint8(0x3F))),
		),
		Entry("int8",
			seq(0x3F),
			new(int8(0x00)),
			new(int8(0x3F)),
		),
		Entry("*int8",
			seq(0x3F),
			new((*int8)(nil)),
			new(new(int8(0x3F))),
		),
		Entry("uint16",
			seq(0xCA, 0xF1),
			new(uint16(0x0000)),
			new(uint16(0xF1CA)),
		),
		Entry("*uint16",
			seq(0xCA, 0xF1),
			new((*uint16)(nil)),
			new(new(uint16(0xF1CA))),
		),
		Entry("int16",
			seq(0xCA, 0x31),
			new(int16(0x0000)),
			new(int16(0x31CA)),
		),
		Entry("*int16",
			seq(0xCA, 0x31),
			new((*int16)(nil)),
			new(new(int16(0x31CA))),
		),
		Entry("uint32",
			seq(0x32, 0x76, 0xCA, 0xF1),
			new(uint32(0x00000000)),
			new(uint32(0xF1CA7632)),
		),
		Entry("*uint32",
			seq(0x32, 0x76, 0xCA, 0xF1),
			new((*uint32)(nil)),
			new(new(uint32(0xF1CA7632))),
		),
		Entry("int32",
			seq(0x32, 0x76, 0xCA, 0x51),
			new(int32(0x00000000)),
			new(int32(0x51CA7632)),
		),
		Entry("*int32",
			seq(0x32, 0x76, 0xCA, 0x51),
			new((*int32)(nil)),
			new(new(int32(0x51CA7632))),
		),
		Entry("uint64",
			seq(0x21, 0x73, 0xC4, 0xA3, 0x32, 0x76, 0xCA, 0xF1),
			new(uint64(0x0000000000000000)),
			new(uint64(0xF1CA7632A3C47321)),
		),
		Entry("*uint64",
			seq(0x21, 0x73, 0xC4, 0xA3, 0x32, 0x76, 0xCA, 0xF1),
			new((*uint64)(nil)),
			new(new(uint64(0xF1CA7632A3C47321))),
		),
		Entry("int64",
			seq(0x21, 0x73, 0xC4, 0xA3, 0x32, 0x76, 0xCA, 0x31),
			new(int64(0x0000000000000000)),
			new(int64(0x31CA7632A3C47321)),
		),
		Entry("*int64",
			seq(0x21, 0x73, 0xC4, 0xA3, 0x32, 0x76, 0xCA, 0x31),
			new((*int64)(nil)),
			new(new(int64(0x31CA7632A3C47321))),
		),
		Entry("float32",
			seq(0xCD, 0xCC, 0x6C, 0x40),
			new(float32(0.0)),
			new(float32(3.7)),
		),
		Entry("*float32",
			seq(0xCD, 0xCC, 0x6C, 0x40),
			new((*float32)(nil)),
			new(new(float32(3.7))),
		),
		Entry("float64",
			seq(0x9A, 0x99, 0x99, 0x99, 0x99, 0x99, 0x0D, 0x40),
			new(float64(0.0)),
			new(float64(3.7)),
		),
		Entry("*float64",
			seq(0x9A, 0x99, 0x99, 0x99, 0x99, 0x99, 0x0D, 0x40),
			new((*float64)(nil)),
			new(new(float64(3.7))),
		),
		Entry("array",
			seq(0xFA, 0x31, 0xAC, 0x45, 0x21, 0x5F),
			new([3]uint16{}),
			new([3]uint16{0x31FA, 0x45AC, 0x5F21}),
		),
		Entry("*array",
			seq(0xFA, 0x31, 0xAC, 0x45, 0x21, 0x5F),
			new((*[3]uint16)(nil)),
			new(new([3]uint16{0x31FA, 0x45AC, 0x5F21})),
		),
		Entry("CustomArray",
			seq(0xFA, 0x31, 0xAC, 0x45, 0x21, 0x5F),
			new(CustomArray{}),
			new(CustomArray{0x31FA, 0x45AC, 0x5F21}),
		),
		Entry("*CustomArray",
			seq(0xFA, 0x31, 0xAC, 0x45, 0x21, 0x5F),
			new((*CustomArray)(nil)),
			new(new(CustomArray{0x31FA, 0x45AC, 0x5F21})),
		),
		Entry("bytes",
			seq(
				0x06, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // length
				0x31, 0xFA, 0x45, 0xAC, 0x5F, 0x21, // items
			),
			new([]uint8(nil)),
			new([]uint8{0x31, 0xFA, 0x45, 0xAC, 0x5F, 0x21}),
		),
		Entry("*bytes",
			seq(
				0x06, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // length
				0x31, 0xFA, 0x45, 0xAC, 0x5F, 0x21, // items
			),
			new((*[]uint8)(nil)),
			new(new([]uint8{0x31, 0xFA, 0x45, 0xAC, 0x5F, 0x21})),
		),
		Entry("CustomBytes",
			seq(
				0x06, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // length
				0x31, 0xFA, 0x45, 0xAC, 0x5F, 0x21, // items
			),
			new(CustomBytes(nil)),
			new(CustomBytes{0x31, 0xFA, 0x45, 0xAC, 0x5F, 0x21}),
		),
		Entry("*CustomBytes",
			seq(
				0x06, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // length
				0x31, 0xFA, 0x45, 0xAC, 0x5F, 0x21, // items
			),
			new((*CustomBytes)(nil)),
			new(new(CustomBytes{0x31, 0xFA, 0x45, 0xAC, 0x5F, 0x21})),
		),
		Entry("[]CustomByte",
			seq(
				0x06, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // length
				0x31, 0xFA, 0x45, 0xAC, 0x5F, 0x21, // items
			),
			new([]CustomByte(nil)),
			new([]CustomByte{0x31, 0xFA, 0x45, 0xAC, 0x5F, 0x21}),
		),
		Entry("*[]CustomByte",
			seq(
				0x06, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // length
				0x31, 0xFA, 0x45, 0xAC, 0x5F, 0x21, // items
			),
			new((*[]CustomByte)(nil)),
			new(new([]CustomByte{0x31, 0xFA, 0x45, 0xAC, 0x5F, 0x21})),
		),
		Entry("CustomByteElems",
			seq(
				0x06, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // length
				0x31, 0xFA, 0x45, 0xAC, 0x5F, 0x21, // items
			),
			new(CustomByteElems(nil)),
			new(CustomByteElems{0x31, 0xFA, 0x45, 0xAC, 0x5F, 0x21}),
		),
		Entry("empty bytes",
			seq(
				0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // length
			),
			new([]uint8(nil)),
			new([]uint8{}),
		),
		Entry("slice",
			seq(
				0x03, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // length
				0xFA, 0x31, 0xAC, 0x45, 0x21, 0x5F, // items
			),
			new([]uint16(nil)),
			new([]uint16{0x31FA, 0x45AC, 0x5F21}),
		),
		Entry("*slice",
			seq(
				0x03, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // length
				0xFA, 0x31, 0xAC, 0x45, 0x21, 0x5F, // items
			),
			new((*[]uint16)(nil)),
			new(new([]uint16{0x31FA, 0x45AC, 0x5F21})),
		),
		Entry("CustomSlice",
			seq(
				0x03, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // length
				0xFA, 0x31, 0xAC, 0x45, 0x21, 0x5F, // items
			),
			new(CustomSlice(nil)),
			new(CustomSlice{0x31FA, 0x45AC, 0x5F21}),
		),
		Entry("*CustomSlice",
			seq(
				0x03, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // length
				0xFA, 0x31, 0xAC, 0x45, 0x21, 0x5F, // items
			),
			new((*CustomSlice)(nil)),
			new(new(CustomSlice{0x31FA, 0x45AC, 0x5F21})),
		),
		Entry("map",
			seq(
				0x02, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // length
				0xAC, 0xFA, 0x37, // first entry
				0x05, 0xA2, 0x51, // second entry
			),
			new(map[uint8]uint16(nil)),
			new(map[uint8]uint16{
				0xAC: 0x37FA,
				0x05: 0x51A2,
			}),
		),
		Entry("*map",
			seq(
				0x02, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // length
				0xAC, 0xFA, 0x37, // first entry
				0x05, 0xA2, 0x51, // second entry
			),
			new((*map[uint8]uint16)(nil)),
			new(new(map[uint8]uint16{
				0xAC: 0x37FA,
				0x05: 0x51A2,
			})),
		),
		Entry("string",
			seq(
				0x05, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // length
				0x68, 0x65, 0x6C, 0x6C, 0x6F, // items
			),
			new(""),
			new("hello"),
		),
		Entry("*string",
			seq(
				0x05, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // length
				0x68, 0x65, 0x6C, 0x6C, 0x6F, // items
			),
			new((*string)(nil)),
			new(new("hello")),
		),
		Entry("CustomString",
			seq(
				0x05, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // length
				0x68, 0x65, 0x6C, 0x6C, 0x6F, // items
			),
			new(CustomString("")),
			new(CustomString("hello")),
		),
		Entry("*CustomString",
			seq(
				0x05, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // length
				0x68, 0x65, 0x6C, 0x6C, 0x6F, // items
			),
			new((*CustomString)(nil)),
			new(new(CustomString("hello"))),
		),
		Entry("struct",
			seq(0x66, 0x55, 0xFF, 0x01),
			&CustomStruct{},
			&CustomStruct{
				A: 0x5566,
				B: new(uint8(0xFF)),
				C: 0x01,
			},
		),
		Entry("*struct",
			seq(0x66, 0x55, 0xFF, 0x01),
			new((*CustomStruct)(nil)),
			new(&CustomStruct{
				A: 0x5566,
				B: new(uint8(0xFF)),
				C: 0x01,
			}),
		),
		Entry("Decodable",
			seq(0x39),
			&testDecodable{},
			&testDecodable{
				value: 0x39,
			},
		),
		Entry("*Decodable",
			seq(0x39),
			new((*testDecodable)(nil)),
			new(&testDecodable{
				value: 0x39,
			}),
		),
		Entry("struct with Decodable field",
			seq(0x01, 0x39),
			&CustomDecodableStruct{},
			&CustomDecodableStruct{
				A: 0x01,
				D: testDecodable{value: 0x39},
			},
		),
		Entry("slice of struct with Decodable field",
			seq(
				0x02, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // length
				0x01, 0x39, 0x02, 0x3A, // items
			),
			new([]CustomDecodableStruct(nil)),
			new([]CustomDecodableStruct{
				{A: 0x01, D: testDecodable{value: 0x39}},
				{A: 0x02, D: testDecodable{value: 0x3A}},
			}),
		),
		Entry("slice of Decodable",
			seq(
				0x02, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // length
				0x39, 0x3A, // items
			),
			new([]testDecodable(nil)),
			new([]testDecodable{{value: 0x39}, {value: 0x3A}}),
		),
		Entry("array of Decodable",
			seq(0x39, 0x3A),
			new([2]testDecodable{}),
			new([2]testDecodable{{value: 0x39}, {value: 0x3A}}),
		),
		Entry("nested array of Decodable",
			seq(0x39, 0x3A),
			new([2][1]testDecodable{}),
			new([2][1]testDecodable{{{value: 0x39}}, {{value: 0x3A}}}),
		),
		Entry("slice of pointers to Decodable",
			seq(
				0x02, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // length
				0x39, 0x3A, // items
			),
			new([]*testDecodable(nil)),
			new([]*testDecodable{{value: 0x39}, {value: 0x3A}}),
		),
		Entry("map with Decodable value",
			seq(
				0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // length
				0x01, 0x39, // items
			),
			new(map[uint8]testDecodable(nil)),
			new(map[uint8]testDecodable{0x01: {value: 0x39}}),
		),
		Entry("map with Decodable key",
			seq(
				0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // length
				0x39, 0x01, // items
			),
			new(map[testDecodable]uint8(nil)),
			new(map[testDecodable]uint8{{value: 0x39}: 0x01}),
		),
	)

	DescribeTable("round trip of custom types",
		func(source, target any) {
			encoder := gblob.NewLittleEndianPackedEncoder(buffer)
			Expect(encoder.Encode(source)).To(Succeed())
			Expect(decoder.Decode(target)).To(Succeed())
			Expect(reflect.ValueOf(target).Elem().Interface()).To(Equal(source))
			Expect(buffer.Len()).To(BeZero())
		},
		Entry("top-level",
			testCodable{value: 0x12},
			new(testCodable),
		),
		Entry("struct field",
			CustomCodableStruct{A: 0x01, C: testCodable{value: 0x12}},
			new(CustomCodableStruct),
		),
		Entry("slice of struct",
			[]CustomCodableStruct{
				{A: 0x01, C: testCodable{value: 0x12}},
				{A: 0x02, C: testCodable{value: 0x34}},
			},
			new([]CustomCodableStruct),
		),
		Entry("slice",
			[]testCodable{{value: 0x12}, {value: 0x34}},
			new([]testCodable),
		),
		Entry("array",
			[2]testCodable{{value: 0x12}, {value: 0x34}},
			new([2]testCodable),
		),
		Entry("map value",
			map[uint8]testCodable{0x01: {value: 0x12}},
			new(map[uint8]testCodable),
		),
		Entry("map key",
			map[testCodable]uint8{{value: 0x12}: 0x01},
			new(map[testCodable]uint8),
		),
	)

	DescribeTable("invalid targets",
		func(target any, expectedErr string) {
			buffer.Write(seq(0x01, 0x02, 0x03, 0x04))
			Expect(decoder.Decode(target)).To(MatchError(expectedErr))
			Expect(buffer.Len()).To(Equal(4)) // nothing consumed
		},
		Entry("nil",
			nil,
			"invalid decode target: nil",
		),
		Entry("non-pointer primitive",
			uint32(0),
			"invalid decode target: non-pointer uint32",
		),
		Entry("non-pointer struct",
			CustomStruct{},
			"invalid decode target: non-pointer gblob_test.CustomStruct",
		),
		Entry("non-pointer map",
			map[uint8]uint8{},
			"invalid decode target: non-pointer map[uint8]uint8",
		),
		Entry("nil pointer",
			(*uint32)(nil),
			"invalid decode target: nil *uint32",
		),
		Entry("nil pointer to Decodable",
			(*testDecodable)(nil),
			"invalid decode target: nil *gblob_test.testDecodable",
		),
	)

	It("accepts a non-pointer target that implements PackedDecodable", func() {
		buffer.Write(seq(0x01, 0x02, 0x03))
		target := make(testSliceDecodable, 3)
		Expect(decoder.Decode(target)).To(Succeed())
		Expect(target).To(Equal(testSliceDecodable{0x01, 0x02, 0x03}))
	})
})

type testDecodable struct {
	value byte
}

var _ gblob.PackedDecodable = (*testDecodable)(nil)

func (d *testDecodable) DecodePacked(reader gblob.TypedReader) error {
	v, err := reader.ReadUint8()
	if err != nil {
		return err
	}
	d.value = v
	return nil
}

// testCodable implements PackedEncodable with a value receiver and
// PackedDecodable with a pointer receiver, as recommended. It writes a marker
// byte, so that a mismatch between custom and default encoding is detected.
type testCodable struct {
	value byte
}

var _ gblob.PackedEncodable = testCodable{}

var _ gblob.PackedDecodable = (*testCodable)(nil)

func (c testCodable) EncodePacked(writer gblob.TypedWriter) error {
	if err := writer.WriteUint8(0x47); err != nil {
		return err
	}
	return writer.WriteUint8(c.value)
}

func (c *testCodable) DecodePacked(reader gblob.TypedReader) error {
	marker, err := reader.ReadUint8()
	if err != nil {
		return err
	}
	if marker != 0x47 {
		return fmt.Errorf("unexpected marker: %#x", marker)
	}
	v, err := reader.ReadUint8()
	if err != nil {
		return err
	}
	c.value = v
	return nil
}

// testSliceDecodable implements PackedDecodable with a value receiver,
// decoding into its existing elements.
type testSliceDecodable []byte

var _ gblob.PackedDecodable = testSliceDecodable(nil)

func (s testSliceDecodable) DecodePacked(reader gblob.TypedReader) error {
	return reader.ReadBytes(s)
}
