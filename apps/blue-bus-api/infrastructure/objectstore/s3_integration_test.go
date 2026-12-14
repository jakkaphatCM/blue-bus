//go:build integration

package objectstore_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/objectstore"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

// These tests need only the dev MinIO (task db:up). They write to the
// bluebus bucket under test-<ulid>/ and bus-images/test-<ulid>/ and delete
// what they wrote.

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func storageConfig() *config.Config {
	return &config.Config{Storage: config.StorageConfig{
		Endpoint:      envOr("STORAGE_ENDPOINT", "http://localhost:9000"),
		Region:        envOr("STORAGE_REGION", "us-east-1"),
		Bucket:        envOr("STORAGE_BUCKET", "bluebus"),
		AccessKey:     envOr("STORAGE_ACCESS_KEY", "bluebus"),
		SecretKey:     envOr("STORAGE_SECRET_KEY", "bluebus-minio-secret"),
		PublicBaseURL: envOr("STORAGE_PUBLIC_BASE_URL", "http://localhost:9000/bluebus"),
		PathStyle:     true,
	}}
}

type fixture struct {
	store  objectstore.Store
	prefix string // test-<ulid>
}

// setup builds the store and deletes every key the test names through
// f.key or f.publicKey when it ends.
func setup(t *testing.T) *fixture {
	t.Helper()
	s, err := objectstore.NewS3Store(storageConfig())
	if err != nil {
		t.Fatal(err)
	}
	return &fixture{store: s, prefix: "test-" + id.New()}
}

func (f *fixture) key(t *testing.T, name string) string {
	t.Helper()
	k := f.prefix + "/" + name
	f.cleanup(t, k)
	return k
}

func (f *fixture) publicKey(t *testing.T, name string) string {
	t.Helper()
	k := "bus-images/" + f.prefix + "/" + name
	f.cleanup(t, k)
	return k
}

func (f *fixture) cleanup(t *testing.T, key string) {
	t.Cleanup(func() {
		if err := f.store.Delete(context.Background(), key); err != nil {
			t.Errorf("cleanup %s: %v", key, err)
		}
	})
}

func pngBytes(n int) []byte {
	b := bytes.Repeat([]byte{0xAB}, n)
	copy(b, []byte("\x89PNG\r\n\x1a\n"))
	return b
}

// upload PUTs body to a presigned URL with its headers, overriding the
// content type when contentType is not empty.
func upload(t *testing.T, p objectstore.PresignedPut, body []byte, contentType string) int {
	t.Helper()
	req, err := http.NewRequest(http.MethodPut, p.URL, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range p.Headers {
		if http.CanonicalHeaderKey(k) == "Content-Length" {
			continue // net/http sends req.ContentLength
		}
		req.Header.Set(k, v)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	req.ContentLength = int64(len(body))
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, res.Body)
	return res.StatusCode
}

func anonGet(t *testing.T, url string) *http.Response {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { res.Body.Close() })
	return res
}

func TestS3Store_PresignPutRoundTrip(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	key := f.key(t, "upload")
	before := time.Now()
	p, err := f.store.PresignPut(ctx, key, "image/png", 68, 5*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if p.Headers["Content-Type"] != "image/png" || p.Headers["Content-Length"] != "68" {
		t.Errorf("Headers = %v, want Content-Type image/png and Content-Length 68", p.Headers)
	}
	if p.ExpiresAt.Before(before.Add(5*time.Minute)) || p.ExpiresAt.After(time.Now().Add(5*time.Minute)) {
		t.Errorf("ExpiresAt = %v, want now + 5m", p.ExpiresAt)
	}
	if code := upload(t, p, pngBytes(68), ""); code != http.StatusOK {
		t.Fatalf("PUT = %d, want 200", code)
	}
	info, err := f.store.Head(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size != 68 || info.ContentType != "image/png" || info.ETag == "" {
		t.Errorf("Head = %+v, want {68 image/png <etag>}", info)
	}
}

func TestS3Store_PresignPutRejectsOtherLength(t *testing.T) {
	f := setup(t)
	key := f.key(t, "upload")
	p, err := f.store.PresignPut(context.Background(), key, "image/png", 68, 5*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if code := upload(t, p, pngBytes(69), ""); code >= 200 && code < 300 {
		t.Fatalf("PUT of 69 bytes = %d, want non-2xx", code)
	}
	if _, err := f.store.Head(context.Background(), key); !errors.Is(err, objectstore.ErrNotFound) {
		t.Errorf("Head after refused PUT = %v, want ErrNotFound", err)
	}
}

func TestS3Store_PresignPutRejectsOtherType(t *testing.T) {
	f := setup(t)
	key := f.key(t, "upload")
	p, err := f.store.PresignPut(context.Background(), key, "image/png", 68, 5*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if code := upload(t, p, pngBytes(68), "text/html"); code >= 200 && code < 300 {
		t.Fatalf("PUT as text/html = %d, want non-2xx", code)
	}
}

func TestS3Store_ReadHead(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	key := f.key(t, "obj")
	body := make([]byte, 100)
	for i := range body {
		body[i] = byte(i)
	}
	if err := f.store.Put(ctx, key, bytes.NewReader(body), 100, objectstore.PutMeta{ContentType: "application/octet-stream"}); err != nil {
		t.Fatal(err)
	}
	got, err := f.store.ReadHead(ctx, key, 10, "")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, body[:10]) {
		t.Errorf("ReadHead(10) = %v, want %v", got, body[:10])
	}
	got, err = f.store.ReadHead(ctx, key, 500, "")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, body) {
		t.Errorf("ReadHead(500) of a 100-byte object = %d bytes, want the whole object", len(got))
	}
	if _, err := f.store.ReadHead(ctx, f.key(t, "missing"), 10, ""); !errors.Is(err, objectstore.ErrNotFound) {
		t.Errorf("ReadHead(missing) = %v, want ErrNotFound", err)
	}
}

// Put accepts a reader that cannot seek (the SDK needs one over plain HTTP).
func TestS3Store_PutUnseekable(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	key := f.key(t, "obj")
	body := pngBytes(50)
	if err := f.store.Put(ctx, key, io.MultiReader(bytes.NewReader(body)), 50, objectstore.PutMeta{ContentType: "image/png"}); err != nil {
		t.Fatal(err)
	}
	info, err := f.store.Head(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size != 50 {
		t.Errorf("Size = %d, want 50", info.Size)
	}
}

func TestS3Store_CopySetsMeta(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	src := f.key(t, "upload")
	dst := f.publicKey(t, "img.png")
	if err := f.store.Put(ctx, src, bytes.NewReader(pngBytes(68)), 68, objectstore.PutMeta{ContentType: "application/octet-stream"}); err != nil {
		t.Fatal(err)
	}
	meta := objectstore.PutMeta{ContentType: "image/png", CacheControl: "public, max-age=3600", ContentDisposition: "inline"}
	if err := f.store.Copy(ctx, src, dst, "", meta); err != nil {
		t.Fatal(err)
	}
	res := anonGet(t, f.store.PublicURL(dst))
	if res.StatusCode != http.StatusOK {
		t.Fatalf("anonymous GET = %d, want 200", res.StatusCode)
	}
	for h, want := range map[string]string{
		"Cache-Control":       "public, max-age=3600",
		"Content-Type":        "image/png",
		"Content-Disposition": "inline",
		"Content-Length":      strconv.Itoa(68),
	} {
		if got := res.Header.Get(h); got != want {
			t.Errorf("%s = %q, want %q", h, got, want)
		}
	}
	if err := f.store.Copy(ctx, f.key(t, "missing"), f.publicKey(t, "nope.png"), "", meta); !errors.Is(err, objectstore.ErrNotFound) {
		t.Errorf("Copy(missing) = %v, want ErrNotFound", err)
	}
}

func TestS3Store_StagingNotPublic(t *testing.T) {
	f := setup(t)
	key := f.key(t, "upload")
	if err := f.store.Put(context.Background(), key, bytes.NewReader(pngBytes(68)), 68, objectstore.PutMeta{ContentType: "image/png"}); err != nil {
		t.Fatal(err)
	}
	if res := anonGet(t, f.store.PublicURL(key)); res.StatusCode != http.StatusForbidden {
		t.Fatalf("anonymous GET of a non-public key = %d, want 403", res.StatusCode)
	}
}

func TestS3Store_DeleteMissing(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	if err := f.store.Delete(ctx, f.key(t, "never-written")); err != nil {
		t.Fatalf("Delete(missing) = %v, want nil", err)
	}
	key := f.publicKey(t, "img.png")
	if err := f.store.Put(ctx, key, bytes.NewReader(pngBytes(68)), 68, objectstore.PutMeta{ContentType: "image/png"}); err != nil {
		t.Fatal(err)
	}
	if res := anonGet(t, f.store.PublicURL(key)); res.StatusCode != http.StatusOK {
		t.Fatalf("anonymous GET before delete = %d, want 200", res.StatusCode)
	}
	if err := f.store.Delete(ctx, key); err != nil {
		t.Fatal(err)
	}
	if res := anonGet(t, f.store.PublicURL(key)); res.StatusCode != http.StatusNotFound && res.StatusCode != http.StatusForbidden {
		t.Fatalf("anonymous GET after delete = %d, want 404 or 403", res.StatusCode)
	}
}

func TestS3Store_HeadMissing(t *testing.T) {
	f := setup(t)
	if _, err := f.store.Head(context.Background(), f.key(t, "missing")); !errors.Is(err, objectstore.ErrNotFound) {
		t.Fatalf("Head(missing) = %v, want ErrNotFound", err)
	}
}

func TestS3Store_Unreachable(t *testing.T) {
	cfg := storageConfig()
	cfg.Storage.Endpoint = "http://127.0.0.1:1"
	s, err := objectstore.NewS3Store(cfg)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	_, err = s.Head(context.Background(), "test-unreachable/x")
	if !errors.Is(err, objectstore.ErrUnavailable) {
		t.Fatalf("Head = %v, want ErrUnavailable", err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("Head took %v, want under 5s", d)
	}
	if _, err := s.PresignPut(context.Background(), "test-unreachable/x", "image/png", 68, 5*time.Minute); err != nil {
		t.Errorf("PresignPut on an unreachable store = %v, want nil (local only)", err)
	}
}

// An object re-uploaded after Head (the presigned PUT stays usable for its
// whole TTL) fails ReadHead and Copy pinned to the ETag Head saw, so bytes
// that were never checked cannot be published.
func TestS3Store_ETagPreconditions(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	src := f.key(t, "upload")
	dst := f.publicKey(t, "img.png")
	p, err := f.store.PresignPut(ctx, src, "image/png", 68, 5*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if code := upload(t, p, pngBytes(68), ""); code != http.StatusOK {
		t.Fatalf("first PUT = %d", code)
	}
	info, err := f.store.Head(ctx, src)
	if err != nil {
		t.Fatal(err)
	}
	if info.ETag == "" {
		t.Fatal("Head returned no ETag")
	}
	if _, err := f.store.ReadHead(ctx, src, 8, info.ETag); err != nil {
		t.Fatalf("ReadHead with the current ETag = %v", err)
	}

	swapped := bytes.Repeat([]byte("<"), 68) // same length, different bytes
	if code := upload(t, p, swapped, ""); code != http.StatusOK {
		t.Fatalf("second PUT with the same URL = %d", code)
	}
	if _, err := f.store.ReadHead(ctx, src, 8, info.ETag); !errors.Is(err, objectstore.ErrChanged) {
		t.Fatalf("ReadHead after a re-PUT = %v, want ErrChanged", err)
	}
	meta := objectstore.PutMeta{ContentType: "image/png", CacheControl: "public, max-age=3600", ContentDisposition: "inline"}
	if err := f.store.Copy(ctx, src, dst, info.ETag, meta); !errors.Is(err, objectstore.ErrChanged) {
		t.Fatalf("Copy after a re-PUT = %v, want ErrChanged", err)
	}
	if _, err := f.store.Head(ctx, dst); !errors.Is(err, objectstore.ErrNotFound) {
		t.Fatalf("Head(dst) after a refused Copy = %v, want ErrNotFound", err)
	}
	now, err := f.store.Head(ctx, src)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.store.Copy(ctx, src, dst, now.ETag, meta); err != nil {
		t.Fatalf("Copy with the new ETag = %v", err)
	}
}
