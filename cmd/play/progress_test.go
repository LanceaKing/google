package main

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestDownloadProgress(t *testing.T) {
	resp := &http.Response{
		Body:          io.NopCloser(strings.NewReader("content")),
		ContentLength: 7,
	}
	var progress downloadProgress
	progress.Set(resp)

	data, err := io.ReadAll(&progress)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "content" {
		t.Fatalf("data = %q", data)
	}
	if progress.remaining != 0 {
		t.Fatalf("remaining = %d", progress.remaining)
	}
}
