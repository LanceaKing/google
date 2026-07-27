package play

import (
	"bytes"
	"errors"
	"io"
	"net/http"
)

type Checkin [1]wireMessage

func (c *Checkin) Unmarshal(data Byte[Checkin]) error {
	message, err := parseWire(data)
	if err != nil {
		return err
	}
	c[0] = message
	return nil
}

func (d *Device) Checkin() (Byte[Checkin], error) {
	var value wireBuilder
	value.message(4, func(m *wireBuilder) {
		m.message(1, func(m *wireBuilder) {
			m.varint(10, android_api)
		})
	})
	value.varint(14, 3)
	value.message(18, func(m *wireBuilder) {
		m.varint(1, 3)
		m.varint(2, 2)
		m.varint(3, 2)
		m.varint(4, 2)
		m.varint(5, 1)
		m.varint(6, 1)
		m.varint(7, 420)
		m.varint(8, gl_es_version)
		for _, library := range d.Library {
			m.byteField(9, []byte(library))
		}
		m.byteField(11, []byte(d.Abi))
		for _, texture := range d.Texture {
			m.byteField(15, []byte(texture))
		}
		for _, feature := range d.Feature {
			// this line needs to be in the loop:
			m.message(26, func(m *wireBuilder) {
				m.byteField(1, []byte(feature))
			})
		}
	})
	resp, err := http.Post(
		"https://android.googleapis.com/checkin",
		"application/x-protobuffer",
		bytes.NewReader(value.bytes()),
	)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New(resp.Status)
	}
	return io.ReadAll(resp.Body)
}

func (c Checkin) field_7() uint64 {
	for value := range c[0].fixed64s(7) {
		return value
	}
	return 0
}
