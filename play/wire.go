package play

import (
	"errors"
	"iter"

	"google.golang.org/protobuf/encoding/protowire"
)

type wireField struct {
	number    protowire.Number
	fieldType protowire.Type
	varint    uint64
	fixed32   uint32
	fixed64   uint64
	bytes     []byte
}

type wireMessage []wireField

func parseWire(data []byte) (wireMessage, error) {
	var message wireMessage
	for len(data) > 0 {
		number, fieldType, size := protowire.ConsumeTag(data)
		if err := protowire.ParseError(size); err != nil {
			return nil, err
		}
		data = data[size:]

		field := wireField{number: number, fieldType: fieldType}
		switch fieldType {
		case protowire.VarintType:
			field.varint, size = protowire.ConsumeVarint(data)
		case protowire.Fixed32Type:
			field.fixed32, size = protowire.ConsumeFixed32(data)
		case protowire.Fixed64Type:
			field.fixed64, size = protowire.ConsumeFixed64(data)
		case protowire.BytesType:
			field.bytes, size = protowire.ConsumeBytes(data)
		default:
			return nil, errors.New("cannot parse reserved wire type")
		}
		if err := protowire.ParseError(size); err != nil {
			return nil, err
		}
		data = data[size:]
		message = append(message, field)
	}
	return message, nil
}

func (m wireMessage) messages(number protowire.Number) iter.Seq[wireMessage] {
	return func(yield func(wireMessage) bool) {
		for _, field := range m {
			if field.number != number ||
				field.fieldType != protowire.BytesType ||
				len(field.bytes) == 0 {
				continue
			}
			message, err := parseWire(field.bytes)
			if err == nil && !yield(message) {
				return
			}
		}
	}
}

func (m wireMessage) byteFields(number protowire.Number) iter.Seq[[]byte] {
	return func(yield func([]byte) bool) {
		for _, field := range m {
			if field.number == number &&
				field.fieldType == protowire.BytesType &&
				!yield(field.bytes) {
				return
			}
		}
	}
}

func (m wireMessage) varints(number protowire.Number) iter.Seq[uint64] {
	return func(yield func(uint64) bool) {
		for _, field := range m {
			if field.number == number &&
				field.fieldType == protowire.VarintType &&
				!yield(field.varint) {
				return
			}
		}
	}
}

func (m wireMessage) fixed64s(number protowire.Number) iter.Seq[uint64] {
	return func(yield func(uint64) bool) {
		for _, field := range m {
			if field.number == number &&
				field.fieldType == protowire.Fixed64Type &&
				!yield(field.fixed64) {
				return
			}
		}
	}
}

type wireBuilder struct {
	data []byte
}

func (b *wireBuilder) varint(number protowire.Number, value uint64) {
	b.data = protowire.AppendTag(b.data, number, protowire.VarintType)
	b.data = protowire.AppendVarint(b.data, value)
}

func (b *wireBuilder) byteField(number protowire.Number, value []byte) {
	b.data = protowire.AppendTag(b.data, number, protowire.BytesType)
	b.data = protowire.AppendBytes(b.data, value)
}

func (b *wireBuilder) message(number protowire.Number, build func(*wireBuilder)) {
	var child wireBuilder
	build(&child)
	b.byteField(number, child.bytes())
}

func (b *wireBuilder) bytes() []byte {
	return b.data
}
