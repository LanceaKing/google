package play

import (
	"41.neocities.org/protobuf"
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
	value := protobuf.Message{
		{1, protobuf.Message{
			{1, protobuf.Message{
				{1, protobuf.Bytes(id)},
				{2, protobuf.Varint(1)},
				{3, protobuf.Varint(3)},
			}},
			{2, protobuf.Varint(1)},
		}},
		{12, protobuf.Message{
			{1, protobuf.Varint(version)},
			{3, protobuf.Varint(0)},
		}},
		{13, protobuf.Varint(1)},
		{15, protobuf.Varint(0)},
		{22, protobuf.Bytes(
			"nonce=" + base64.RawURLEncoding.EncodeToString(nonce),
		)},
		{25, protobuf.Varint(2)},
		{30, protobuf.Message{
			{1, protobuf.Varint(2)},
			{2, protobuf.Varint(0)},
		}},
	}
	req, err := http.NewRequest(
		"POST", "https://android.clients.google.com/fdfe/acquire",
		bytes.NewReader(value.Marshal()),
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
	value = nil
	err = value.Unmarshal(data)
	if err != nil {
		return err
	}
	for value := range value.Get(1) {
		for value := range value.Get(94) {
			for value := range value.Get(1) {
				for value := range value.Get(2) {
					for value := range value.Get(147291249) {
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
	for m := range a[0].Get(1) {
		for m := range m.Get(10) {
			for m := range m.Get(1) {
				for b := range m.GetBytes(1) {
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

type acquire_error [1]protobuf.Message
