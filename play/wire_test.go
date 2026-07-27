package play

import (
	"bytes"
	"testing"

	"google.golang.org/protobuf/encoding/protowire"
)

func TestBuilderParse(t *testing.T) {
	var builder wireBuilder
	builder.varint(1, 42)
	builder.byteField(2, []byte("text"))
	builder.message(3, func(child *wireBuilder) {
		child.varint(4, 7)
	})

	message, err := parseWire(builder.bytes())
	if err != nil {
		t.Fatal(err)
	}
	varints := collect(message.varints(1))
	if len(varints) != 1 || varints[0] != 42 {
		t.Fatalf("varints = %v", varints)
	}
	byteFields := collect(message.byteFields(2))
	if len(byteFields) != 1 || !bytes.Equal(byteFields[0], []byte("text")) {
		t.Fatalf("byte fields = %q", byteFields)
	}
	children := collect(message.messages(3))
	if len(children) != 1 {
		t.Fatalf("children = %v", children)
	}
	childVarints := collect(children[0].varints(4))
	if len(childVarints) != 1 || childVarints[0] != 7 {
		t.Fatalf("child varints = %v", childVarints)
	}
}

func TestMessagesIgnoresNonMessageBytes(t *testing.T) {
	var builder wireBuilder
	builder.byteField(1, []byte("not a protobuf message"))

	message, err := parseWire(builder.bytes())
	if err != nil {
		t.Fatal(err)
	}
	if messages := collect(message.messages(1)); len(messages) != 0 {
		t.Fatalf("messages = %v", messages)
	}
	byteFields := collect(message.byteFields(1))
	if len(byteFields) != 1 ||
		!bytes.Equal(byteFields[0], []byte("not a protobuf message")) {
		t.Fatalf("byte fields = %q", byteFields)
	}
}

func TestParseFixed64(t *testing.T) {
	data := protowire.AppendTag(nil, 7, protowire.Fixed64Type)
	data = protowire.AppendFixed64(data, 0x123456789abcdef0)

	message, err := parseWire(data)
	if err != nil {
		t.Fatal(err)
	}
	values := collect(message.fixed64s(7))
	if len(values) != 1 || values[0] != 0x123456789abcdef0 {
		t.Fatalf("fixed64 values = %x", values)
	}
}

func collect[T any](sequence func(func(T) bool)) []T {
	var values []T
	sequence(func(value T) bool {
		values = append(values, value)
		return true
	})
	return values
}
