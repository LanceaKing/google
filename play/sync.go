package play

import (
	"bytes"
	"errors"
	"io"
	"net/http"
)

func (d *Device) Sync(check Checkin) error {
	var value wireBuilder
	value.message(1, func(m *wireBuilder) {
		m.message(10, func(m *wireBuilder) {
			for _, feature := range d.Feature {
				m.message(1, func(m *wireBuilder) {
					m.byteField(1, []byte(feature))
				})
			}
			for _, library := range d.Library {
				m.byteField(2, []byte(library))
			}
			for _, texture := range d.Texture {
				m.byteField(4, []byte(texture))
			}
		})
	})
	value.message(1, func(m *wireBuilder) {
		m.message(15, func(m *wireBuilder) {
			m.byteField(4, []byte(d.Abi))
		})
	})
	value.message(1, func(m *wireBuilder) {
		m.message(18, func(m *wireBuilder) {
			m.byteField(1, []byte("am-unknown")) // X-DFE-Client-Id
		})
	})
	value.message(1, func(m *wireBuilder) {
		m.message(19, func(m *wireBuilder) {
			m.varint(2, google_play_store)
		})
	})
	value.message(1, func(m *wireBuilder) {
		m.message(21, func(m *wireBuilder) {
			m.varint(6, gl_es_version)
		})
	})
	req, err := http.NewRequest(
		"POST", "https://android.clients.google.com/fdfe/sync",
		bytes.NewReader(value.bytes()),
	)
	if err != nil {
		return err
	}
	x_dfe_device_id(req, check)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return errors.New(resp.Status)
	}
	_, err = io.Copy(io.Discard, resp.Body)
	if err != nil {
		return err
	}
	return nil
}
