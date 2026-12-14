//go:build integration

package usecase

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"os"
	"testing"

	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/objectstore"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
)

// This test needs the dev MinIO (task db:up) besides Postgres. It writes to
// the bluebus bucket under staging/<bus>/ and bus-images/<bus>/ of a bus it
// creates (a fresh ULID) and deletes both keys when it ends.

func s3EnvOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func realStore(t *testing.T) objectstore.Store {
	t.Helper()
	s, err := objectstore.NewS3Store(&config.Config{Storage: config.StorageConfig{
		Endpoint:      s3EnvOr("STORAGE_ENDPOINT", "http://localhost:9000"),
		Region:        s3EnvOr("STORAGE_REGION", "us-east-1"),
		Bucket:        s3EnvOr("STORAGE_BUCKET", "bluebus"),
		AccessKey:     s3EnvOr("STORAGE_ACCESS_KEY", "bluebus"),
		SecretKey:     s3EnvOr("STORAGE_SECRET_KEY", "bluebus-minio-secret"),
		PublicBaseURL: s3EnvOr("STORAGE_PUBLIC_BASE_URL", "http://localhost:9000/bluebus"),
		PathStyle:     true,
	}})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// realPNG encodes a small but genuine PNG.
func realPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 16, 8))
	for x := range 16 {
		for y := range 8 {
			img.Set(x, y, color.RGBA{R: uint8(x * 16), G: uint8(y * 32), B: 200, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func anonStatus(t *testing.T, url string) (int, string) {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, res.Body)
	return res.StatusCode, res.Header.Get("Content-Type")
}

// The whole image path over the real store and DB: presign, the browser's
// PUT with the returned headers, attach, the anonymous public URL, delete,
// and the deletion worker removing the object.
func TestBusImage_EndToEndOverS3(t *testing.T) {
	store := realStore(t)
	e := newImgEnvWith(t, func(d *CatalogueAdminDeps) { d.Store = store })
	bus := e.createBus(t, "40-0099", "2-2", 10)
	ctx := t.Context()
	body := realPNG(t)

	up, err := e.uc.PresignBusImage(ctx, bus.PublicID, BusImageUploadInput{ContentType: "image/png", Size: int64(len(body))})
	if err != nil {
		t.Fatal(err)
	}
	staging := StagingKey(bus.PublicID, up.UploadID)
	key := PublicImageKey(bus.PublicID, up.UploadID, "png")
	t.Cleanup(func() {
		for _, k := range []string{staging, key} {
			if err := store.Delete(context.Background(), k); err != nil {
				t.Errorf("cleanup %s: %v", k, err)
			}
		}
	})

	req, err := http.NewRequest(http.MethodPut, up.URL, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range up.Headers {
		if http.CanonicalHeaderKey(k) == "Content-Length" {
			continue // net/http sends req.ContentLength
		}
		req.Header.Set(k, v)
	}
	req.ContentLength = int64(len(body))
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("PUT = %d, want 200", res.StatusCode)
	}

	d, err := e.uc.AttachBusImage(ctx, bus.PublicID, BusImageAttachInput{UploadID: up.UploadID})
	if err != nil {
		t.Fatalf("attach: %v", err)
	}
	if len(d.Images) != 1 || d.Images[0].URL != store.PublicURL(key) {
		t.Fatalf("images = %+v, want one at %s", d.Images, store.PublicURL(key))
	}
	if code, ct := anonStatus(t, d.Images[0].URL); code != http.StatusOK || ct != "image/png" {
		t.Fatalf("anonymous GET = %d %q, want 200 image/png", code, ct)
	}
	if _, err := store.Head(ctx, staging); err == nil {
		t.Fatal("staging object kept after the attach")
	}

	if _, err := e.uc.DeleteBusImage(ctx, bus.PublicID, d.Images[0].PublicID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	worker := NewObjectDeletionUsecase(repository.NewObjectDeletionRepository(e.db), e.images, store,
		e.bus.(*catalogueAdminUsecase).d.Clock, zap.NewNop())
	if _, err := worker.DeleteDue(ctx); err != nil {
		t.Fatal(err)
	}
	e.wantNoDeletion(t, key)
	if code, _ := anonStatus(t, d.Images[0].URL); code != http.StatusForbidden && code != http.StatusNotFound {
		t.Fatalf("anonymous GET after delete = %d, want 403 or 404", code)
	}
}
