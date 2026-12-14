package testsupport

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/objectstore"
)

var _ objectstore.Store = (*FakeStore)(nil)

// FakeObject is one object held by FakeStore.
type FakeObject struct {
	Body []byte
	Meta objectstore.PutMeta
}

// FakeStore is an in-memory objectstore.Store. Set FailAll to make every
// network method return objectstore.ErrUnavailable (PresignPut, which is
// local, and PublicURL, which is pure, still work). Calls lists the methods
// called, in order, except PublicURL, so a test can assert that a path made
// no store call. Lock with Lock/Unlock when reading Objects or Calls while
// other goroutines may still use the store.
type FakeStore struct {
	sync.Mutex
	Objects    map[string]FakeObject
	FailAll    bool
	Calls      []string
	publicBase string
}

// NewFakeStore returns an empty store whose PublicURL is publicBase + "/" + key.
func NewFakeStore(publicBase string) *FakeStore {
	return &FakeStore{Objects: map[string]FakeObject{}, publicBase: strings.TrimRight(publicBase, "/")}
}

// Seed stores body under key as if it had been uploaded.
func (f *FakeStore) Seed(key string, body []byte, contentType string) {
	f.Lock()
	defer f.Unlock()
	f.Objects[key] = FakeObject{Body: bytes.Clone(body), Meta: objectstore.PutMeta{ContentType: contentType}}
}

// CallCount returns how many store calls were made.
func (f *FakeStore) CallCount() int {
	f.Lock()
	defer f.Unlock()
	return len(f.Calls)
}

// begin records the call and reports whether it must fail. The caller holds
// the lock until it returns.
func (f *FakeStore) begin(method string) error {
	f.Lock()
	f.Calls = append(f.Calls, method)
	if f.FailAll {
		return fmt.Errorf("%w: fake store is down", objectstore.ErrUnavailable)
	}
	return nil
}

func (f *FakeStore) PresignPut(_ context.Context, key, contentType string, size int64, ttl time.Duration) (objectstore.PresignedPut, error) {
	f.Lock()
	defer f.Unlock()
	f.Calls = append(f.Calls, "PresignPut")
	return objectstore.PresignedPut{
		URL:       "http://fake-store.local/" + key,
		Headers:   map[string]string{"Content-Type": contentType, "Content-Length": fmt.Sprint(size)},
		ExpiresAt: time.Now().Add(ttl),
	}, nil
}

func (f *FakeStore) Head(_ context.Context, key string) (objectstore.ObjectInfo, error) {
	err := f.begin("Head")
	defer f.Unlock()
	if err != nil {
		return objectstore.ObjectInfo{}, err
	}
	o, ok := f.Objects[key]
	if !ok {
		return objectstore.ObjectInfo{}, objectstore.ErrNotFound
	}
	return objectstore.ObjectInfo{Size: int64(len(o.Body)), ContentType: o.Meta.ContentType, ETag: fakeETag(o.Body)}, nil
}

// fakeETag is the fake's ETag: a quoted hash of the body, so it changes
// whenever the bytes do.
func fakeETag(body []byte) string {
	sum := sha256.Sum256(body)
	return `"` + hex.EncodeToString(sum[:16]) + `"`
}

func (f *FakeStore) ReadHead(_ context.Context, key string, n int64, ifMatch string) ([]byte, error) {
	if n <= 0 {
		return nil, fmt.Errorf("fake store: ReadHead n must be positive, got %d", n)
	}
	err := f.begin("ReadHead")
	defer f.Unlock()
	if err != nil {
		return nil, err
	}
	o, ok := f.Objects[key]
	if !ok {
		return nil, objectstore.ErrNotFound
	}
	if ifMatch != "" && ifMatch != fakeETag(o.Body) {
		return nil, objectstore.ErrChanged
	}
	return bytes.Clone(o.Body[:min(n, int64(len(o.Body)))]), nil
}

func (f *FakeStore) Copy(_ context.Context, src, dst, ifMatch string, meta objectstore.PutMeta) error {
	err := f.begin("Copy")
	defer f.Unlock()
	if err != nil {
		return err
	}
	o, ok := f.Objects[src]
	if !ok {
		return objectstore.ErrNotFound
	}
	if ifMatch != "" && ifMatch != fakeETag(o.Body) {
		return objectstore.ErrChanged
	}
	f.Objects[dst] = FakeObject{Body: bytes.Clone(o.Body), Meta: meta}
	return nil
}

func (f *FakeStore) Put(_ context.Context, key string, body io.Reader, size int64, meta objectstore.PutMeta) error {
	b, readErr := io.ReadAll(body)
	err := f.begin("Put")
	defer f.Unlock()
	if err != nil {
		return err
	}
	if readErr != nil {
		return readErr
	}
	if int64(len(b)) != size {
		return fmt.Errorf("fake store: body is %d bytes, want %d", len(b), size)
	}
	f.Objects[key] = FakeObject{Body: b, Meta: meta}
	return nil
}

func (f *FakeStore) Delete(_ context.Context, key string) error {
	err := f.begin("Delete")
	defer f.Unlock()
	if err != nil {
		return err
	}
	delete(f.Objects, key)
	return nil
}

func (f *FakeStore) PublicURL(key string) string { return f.publicBase + "/" + key }
