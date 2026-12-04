// Package paysig signs and verifies simulated payment callbacks: lowercase
// hex HMAC-SHA256 over timestamp + "." + rawBody.
package paysig

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"time"
)

const (
	HeaderTimestamp = "X-Payment-Timestamp"
	HeaderSignature = "X-Payment-Signature"

	// Tolerance is how far the timestamp may differ from now, either way.
	Tolerance = 5 * time.Minute
)

var ErrInvalid = errors.New("paysig: invalid signature")

// Sign returns the signature for a unix-seconds timestamp and raw body.
func Sign(secret []byte, ts int64, body []byte) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(strconv.FormatInt(ts, 10)))
	mac.Write([]byte("."))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

// Verify checks the headers against body. Any failure returns ErrInvalid.
func Verify(secret []byte, tsHeader, sigHeader string, body []byte, now time.Time) error {
	ts, err := strconv.ParseInt(tsHeader, 10, 64)
	if err != nil {
		return ErrInvalid
	}
	if d := now.Sub(time.Unix(ts, 0)); d > Tolerance || d < -Tolerance {
		return ErrInvalid
	}
	got, err := hex.DecodeString(sigHeader)
	if err != nil {
		return ErrInvalid
	}
	want, _ := hex.DecodeString(Sign(secret, ts, body))
	if !hmac.Equal(got, want) {
		return ErrInvalid
	}
	return nil
}
