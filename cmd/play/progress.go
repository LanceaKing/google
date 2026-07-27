package main

import (
	"io"
	"log"
	"net/http"
	"time"
)

type downloadProgress struct {
	read      io.Reader
	startedAt time.Time
	lastLog   int64
	readBytes int64
	remaining int64
}

func (p *downloadProgress) Set(resp *http.Response) {
	p.read = resp.Body
	p.startedAt = time.Now()
	p.lastLog = p.startedAt.Unix()
	p.remaining = resp.ContentLength
}

func (p *downloadProgress) Read(data []byte) (int, error) {
	count, err := p.read.Read(data)
	p.readBytes += int64(count)
	p.remaining -= int64(count)

	now := time.Now()
	if now.Unix() > p.lastLog && p.readBytes > 0 && p.remaining >= 0 {
		elapsed := now.Sub(p.startedAt)
		remaining := elapsed * time.Duration(p.remaining) /
			time.Duration(p.readBytes)
		log.Println(remaining.Truncate(time.Second), "left")
		p.lastLog = now.Unix()
	}
	return count, err
}
