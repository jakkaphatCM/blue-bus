package usecase

import (
	"bytes"
	"testing"
)

func TestSniffImage(t *testing.T) {
	pad := func(b []byte) []byte { return append(b, make([]byte, 32)...) }
	webp := pad([]byte("RIFF\x24\x00\x00\x00WEBPVP8 "))
	for _, c := range []struct {
		name string
		head []byte
		want string
		ok   bool
	}{
		{"jpeg", pad([]byte{0xFF, 0xD8, 0xFF, 0xE0, 0, 0x10, 'J', 'F', 'I', 'F'}), "image/jpeg", true},
		{"png", pad([]byte("\x89PNG\r\n\x1a\n")), "image/png", true},
		{"webp", webp, "image/webp", true},
		{"html", []byte("<!DOCTYPE html><html>"), "", false},
		{"svg", []byte("<svg xmlns='http://www.w3.org/2000/svg'></svg>"), "", false},
		{"gif", []byte("GIF89a\x01\x00\x01\x00"), "", false},
		{"zip", []byte("PK\x03\x04\x14\x00"), "", false},
		{"empty", nil, "", false},
	} {
		got, ok := SniffImage(c.head)
		if got != c.want || ok != c.ok {
			t.Errorf("%s: SniffImage = %q, %v; want %q, %v", c.name, got, ok, c.want, c.ok)
		}
	}
	if !bytes.HasPrefix(webp, []byte("RIFF")) {
		t.Fatal("fixture")
	}
}

func TestBusImageKeys(t *testing.T) {
	if got := StagingKey("BUS1", "UP1"); got != "staging/BUS1/UP1" {
		t.Errorf("staging = %q", got)
	}
	if got := PublicImageKey("BUS1", "UP1", "png"); got != "bus-images/BUS1/UP1.png" {
		t.Errorf("public = %q", got)
	}
	for ct, ext := range map[string]string{"image/jpeg": "jpg", "image/png": "png", "image/webp": "webp"} {
		if got, ok := BusImageExt(ct); !ok || got != ext {
			t.Errorf("ext(%s) = %q, %v", ct, got, ok)
		}
	}
	if _, ok := BusImageExt("image/gif"); ok {
		t.Error("gif accepted")
	}
}
