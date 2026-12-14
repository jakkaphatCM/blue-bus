package testsupport

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/objectstore"
)

func TestFakeStore_FailAll(t *testing.T) {
	ctx := context.Background()
	f := NewFakeStore("http://cdn.test/b")
	f.Seed("k", []byte("hello"), "image/png")
	f.FailAll = true

	if _, err := f.PresignPut(ctx, "k", "image/png", 5, time.Minute); err != nil {
		t.Errorf("PresignPut = %v, want nil (local only)", err)
	}
	for name, call := range map[string]func() error{
		"Head":     func() error { _, err := f.Head(ctx, "k"); return err },
		"ReadHead": func() error { _, err := f.ReadHead(ctx, "k", 2); return err },
		"Copy":     func() error { return f.Copy(ctx, "k", "k2", objectstore.PutMeta{}) },
		"Put":      func() error { return f.Put(ctx, "k3", bytes.NewReader([]byte("x")), 1, objectstore.PutMeta{}) },
		"Delete":   func() error { return f.Delete(ctx, "k") },
	} {
		if err := call(); !errors.Is(err, objectstore.ErrUnavailable) {
			t.Errorf("%s = %v, want ErrUnavailable", name, err)
		}
	}
	if got := f.PublicURL("bus-images/x.png"); got != "http://cdn.test/b/bus-images/x.png" {
		t.Errorf("PublicURL = %q", got)
	}
	if len(f.Objects) != 1 {
		t.Errorf("Objects = %v, want the seeded object only", f.Objects)
	}
	if f.CallCount() != 6 {
		t.Errorf("Calls = %v, want 6 (PublicURL not recorded)", f.Calls)
	}
}

func TestFakeStore_Behaviour(t *testing.T) {
	ctx := context.Background()
	f := NewFakeStore("http://cdn.test/b/")
	f.Seed("src", []byte("abcdef"), "application/octet-stream")

	if info, err := f.Head(ctx, "src"); err != nil || info != (objectstore.ObjectInfo{Size: 6, ContentType: "application/octet-stream"}) {
		t.Errorf("Head = %+v, %v", info, err)
	}
	if b, err := f.ReadHead(ctx, "src", 3); err != nil || string(b) != "abc" {
		t.Errorf("ReadHead(3) = %q, %v", b, err)
	}
	if b, err := f.ReadHead(ctx, "src", 50); err != nil || string(b) != "abcdef" {
		t.Errorf("ReadHead(50) = %q, %v", b, err)
	}
	meta := objectstore.PutMeta{ContentType: "image/png", CacheControl: "public, max-age=3600", ContentDisposition: "inline"}
	if err := f.Copy(ctx, "src", "dst", meta); err != nil || f.Objects["dst"].Meta != meta {
		t.Errorf("Copy = %v, dst = %+v", err, f.Objects["dst"])
	}
	for name, err := range map[string]error{
		"Head":     func() error { _, err := f.Head(ctx, "nope"); return err }(),
		"ReadHead": func() error { _, err := f.ReadHead(ctx, "nope", 1); return err }(),
		"Copy":     f.Copy(ctx, "nope", "x", meta),
	} {
		if !errors.Is(err, objectstore.ErrNotFound) {
			t.Errorf("%s(missing) = %v, want ErrNotFound", name, err)
		}
	}
	if err := f.Delete(ctx, "nope"); err != nil {
		t.Errorf("Delete(missing) = %v, want nil", err)
	}
	if got := f.PublicURL("k"); got != "http://cdn.test/b/k" {
		t.Errorf("PublicURL = %q", got)
	}
}

func TestFakeStore_ReadHeadRejectsNonPositive(t *testing.T) {
	f := NewFakeStore("http://img.test")
	f.Seed("k", []byte("abc"), "image/png")
	for _, n := range []int64{0, -1} {
		if _, err := f.ReadHead(t.Context(), "k", n); err == nil {
			t.Errorf("ReadHead(%d) = nil error, want a refusal like the adapter", n)
		}
	}
}
