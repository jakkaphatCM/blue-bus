// Package objectstore is the port to the S3-compatible object store that
// holds bus images, and its S3 adapter. The API never pings the store at
// startup, and PublicURL is a pure string join, so paths that only render
// image URLs (the seat map, bookings) never depend on the store being up.
package objectstore

import (
	"context"
	"errors"
	"io"
	"time"
)

// ErrNotFound means the key does not exist.
var ErrNotFound = errors.New("objectstore: not found")

// ErrUnavailable wraps every transport, timeout and server-side error: the
// store could not answer, so the caller should retry later.
var ErrUnavailable = errors.New("objectstore: unavailable")

// ErrChanged means the object no longer has the ETag the caller pinned
// (it was re-uploaded since Head): the precondition failed.
var ErrChanged = errors.New("objectstore: changed")

// ObjectInfo is what Head reports about an object. ETag identifies its
// current bytes; pass it to ReadHead and Copy so they act on those bytes
// only.
type ObjectInfo struct {
	Size        int64
	ContentType string
	ETag        string
}

// PutMeta is the metadata stored with an object written by Put or Copy.
type PutMeta struct {
	ContentType, CacheControl, ContentDisposition string
}

// PresignedPut is a signed upload URL plus the headers the uploader must
// send unchanged (they are part of the signature).
type PresignedPut struct {
	URL       string
	Headers   map[string]string
	ExpiresAt time.Time
}

// Store is the object store port.
type Store interface {
	// PresignPut signs a PUT of exactly size bytes of contentType to key,
	// valid for ttl. It is computed locally and makes no network call.
	PresignPut(ctx context.Context, key, contentType string, size int64, ttl time.Duration) (PresignedPut, error)
	// Head returns the object's size, type and ETag, or ErrNotFound.
	Head(ctx context.Context, key string) (ObjectInfo, error)
	// ReadHead returns the first n bytes of the object (fewer if it is
	// shorter), or ErrNotFound. A non-empty ifMatch is an If-Match
	// precondition: ErrChanged when the object's ETag differs.
	ReadHead(ctx context.Context, key string, n int64, ifMatch string) ([]byte, error)
	// Copy copies src to dst, replacing the metadata with meta. A non-empty
	// ifMatch must be src's current ETag, else ErrChanged and nothing is
	// written.
	Copy(ctx context.Context, src, dst, ifMatch string, meta PutMeta) error
	// Put writes size bytes from body to key.
	Put(ctx context.Context, key string, body io.Reader, size int64, meta PutMeta) error
	// Delete removes key; a missing key is not an error.
	Delete(ctx context.Context, key string) error
	// PublicURL is the object's anonymous URL. Pure: no network call.
	PublicURL(key string) string
}
