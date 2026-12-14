package objectstore

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awshttp "github.com/aws/aws-sdk-go-v2/aws/transport/http"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
)

// callTimeout bounds every network call to the store.
const callTimeout = 10 * time.Second

type s3Store struct {
	client     *s3.Client
	presign    *s3.PresignClient
	bucket     string
	publicBase string
}

// NewS3Store builds the S3 adapter from cfg.Storage. It makes no network
// call: the API never pings the store at startup.
func NewS3Store(cfg *config.Config) (Store, error) {
	sc := cfg.Storage
	if sc.Endpoint == "" || sc.Bucket == "" {
		return nil, errors.New("objectstore: endpoint and bucket are required")
	}
	// s3.New rather than config.LoadDefaultConfig: nothing is read from the
	// host's ~/.aws files or AWS_* variables.
	client := s3.New(s3.Options{
		Region:       sc.Region,
		BaseEndpoint: aws.String(sc.Endpoint),
		UsePathStyle: sc.PathStyle,
		Credentials:  credentials.NewStaticCredentialsProvider(sc.AccessKey, sc.SecretKey, ""),
		// Checksums only where S3 requires them, so a presigned PUT carries
		// no checksum header a browser would have to send.
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
	})
	return &s3Store{
		client:     client,
		presign:    s3.NewPresignClient(client),
		bucket:     sc.Bucket,
		publicBase: strings.TrimRight(sc.PublicBaseURL, "/"),
	}, nil
}

func (s *s3Store) PresignPut(ctx context.Context, key, contentType string, size int64, ttl time.Duration) (PresignedPut, error) {
	expires := time.Now().Add(ttl)
	req, err := s.presign.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(s.bucket),
		Key:           aws.String(key),
		ContentType:   aws.String(contentType),
		ContentLength: aws.Int64(size),
	}, s3.WithPresignExpires(ttl))
	if err != nil {
		return PresignedPut{}, fmt.Errorf("objectstore: presign: %w", err)
	}
	// Both are signed (SignedHeaders), so the upload must send them as is.
	return PresignedPut{
		URL: req.URL,
		Headers: map[string]string{
			"Content-Type":   contentType,
			"Content-Length": strconv.FormatInt(size, 10),
		},
		ExpiresAt: expires,
	}, nil
}

func (s *s3Store) Head(ctx context.Context, key string) (ObjectInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	out, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{Bucket: aws.String(s.bucket), Key: aws.String(key)})
	if err != nil {
		return ObjectInfo{}, mapErr(err)
	}
	return ObjectInfo{Size: aws.ToInt64(out.ContentLength), ContentType: aws.ToString(out.ContentType), ETag: aws.ToString(out.ETag)}, nil
}

func (s *s3Store) ReadHead(ctx context.Context, key string, n int64, ifMatch string) ([]byte, error) {
	if n <= 0 {
		return nil, fmt.Errorf("objectstore: ReadHead n must be positive, got %d", n)
	}
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	out, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket:  aws.String(s.bucket),
		Key:     aws.String(key),
		Range:   aws.String(fmt.Sprintf("bytes=0-%d", n-1)),
		IfMatch: optional(ifMatch),
	})
	if err != nil {
		return nil, mapErr(err)
	}
	defer out.Body.Close()
	b, err := io.ReadAll(io.LimitReader(out.Body, n))
	if err != nil {
		return nil, mapErr(err)
	}
	return b, nil
}

func (s *s3Store) Copy(ctx context.Context, src, dst, ifMatch string, meta PutMeta) error {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	_, err := s.client.CopyObject(ctx, &s3.CopyObjectInput{
		Bucket:             aws.String(s.bucket),
		Key:                aws.String(dst),
		CopySource:         aws.String(s.bucket + "/" + src),
		CopySourceIfMatch:  optional(ifMatch),
		MetadataDirective:  types.MetadataDirectiveReplace,
		ContentType:        optional(meta.ContentType),
		CacheControl:       optional(meta.CacheControl),
		ContentDisposition: optional(meta.ContentDisposition),
	})
	return mapErr(err)
}

func (s *s3Store) Put(ctx context.Context, key string, body io.Reader, size int64, meta PutMeta) error {
	// Over plain HTTP the SDK hashes the payload, which needs a seekable
	// body. Images are small (5 MiB at most), so buffer one that is not.
	rs, ok := body.(io.ReadSeeker)
	if !ok {
		b, err := io.ReadAll(io.LimitReader(body, size+1))
		if err != nil {
			return fmt.Errorf("objectstore: read body: %w", err)
		}
		if int64(len(b)) != size {
			return fmt.Errorf("objectstore: body is %d bytes, want %d", len(b), size)
		}
		rs = bytes.NewReader(b)
	}
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:             aws.String(s.bucket),
		Key:                aws.String(key),
		Body:               rs,
		ContentLength:      aws.Int64(size),
		ContentType:        optional(meta.ContentType),
		CacheControl:       optional(meta.CacheControl),
		ContentDisposition: optional(meta.ContentDisposition),
	})
	return mapErr(err)
}

func (s *s3Store) Delete(ctx context.Context, key string) error {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(s.bucket), Key: aws.String(key)})
	if err = mapErr(err); errors.Is(err, ErrNotFound) {
		return nil
	}
	return err
}

func (s *s3Store) PublicURL(key string) string { return s.publicBase + "/" + key }

func optional(v string) *string {
	if v == "" {
		return nil
	}
	return aws.String(v)
}

// mapErr turns a missing key into ErrNotFound, a failed If-Match into
// ErrChanged and everything else (transport errors, timeouts, 5xx, refusals)
// into ErrUnavailable.
func mapErr(err error) error {
	if err == nil {
		return nil
	}
	var api smithy.APIError
	if errors.As(err, &api) && api.ErrorCode() == "PreconditionFailed" {
		return ErrChanged
	}
	var nsk *types.NoSuchKey
	var nf *types.NotFound
	if errors.As(err, &nsk) || errors.As(err, &nf) {
		return ErrNotFound
	}
	var re *awshttp.ResponseError
	if errors.As(err, &re) && re.HTTPStatusCode() == http.StatusPreconditionFailed {
		return ErrChanged
	}
	if errors.As(err, &re) && re.HTTPStatusCode() == http.StatusNotFound {
		// A missing bucket is a misconfiguration, not a missing object.
		if !errors.As(err, &api) || api.ErrorCode() != "NoSuchBucket" {
			return ErrNotFound
		}
	}
	return fmt.Errorf("%w: %v", ErrUnavailable, err)
}
