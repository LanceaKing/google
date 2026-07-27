package play

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"strings"
)

func (a Auth) Acquire(check Checkin, id string) error {
	details, err := a.Details(check, id, false)
	if err != nil {
		return err
	}
	version := details.version_code()
	if version == 0 {
		return errors.New("missing version code")
	}
	nonce := make([]byte, 256)
	_, err = rand.Read(nonce)
	if err != nil {
		return err
	}
	var value wireBuilder
	value.message(1, func(value *wireBuilder) {
		value.message(1, func(value *wireBuilder) {
			value.byteField(1, []byte(id))
			value.varint(2, 1)
			value.varint(3, 3)
		})
		value.varint(2, 1)
	})
	value.message(12, func(value *wireBuilder) {
		value.varint(1, version)
		value.varint(3, 0)
	})
	value.varint(13, 1)
	value.varint(15, 0)
	value.byteField(
		22,
		[]byte("nonce="+base64.RawURLEncoding.EncodeToString(nonce)),
	)
	value.varint(25, 2)
	value.message(30, func(value *wireBuilder) {
		value.varint(1, 2)
		value.varint(2, 0)
	})
	req, err := http.NewRequest(
		"POST", "https://android.clients.google.com/fdfe/acquire",
		bytes.NewReader(value.bytes()),
	)
	if err != nil {
		return err
	}
	authorization(req, a)
	user_agent(req, false)
	x_dfe_device_id(req, check)
	// with a new device, this needs to be included in the first request to
	// /fdfe/acquire, or you get:
	// Please open my apps to establish a connection with the server.
	// on following requests you can omit it
	err = x_ps_rh(req, check)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		var b bytes.Buffer
		resp.Write(&b)
		return errors.New(b.String())
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	message, err := parseWire(data)
	if err != nil {
		return err
	}
	for value := range message.messages(1) {
		for value := range value.messages(94) {
			for value := range value.messages(1) {
				for value := range value.messages(2) {
					for value := range value.messages(147291249) {
						return acquire_error{value}
					}
				}
			}
		}
	}
	return nil
}

func (a acquire_error) Error() string {
	var data strings.Builder
	for m := range a[0].messages(1) {
		for m := range m.messages(10) {
			for m := range m.messages(1) {
				for b := range m.byteFields(1) {
					if data.Len() >= 1 {
						data.WriteByte('\n')
					}
					data.Write(b)
				}
			}
		}
	}
	return data.String()
}

type acquire_error [1]wireMessage
