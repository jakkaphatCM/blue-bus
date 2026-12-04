package paysig

import (
	"errors"
	"strconv"
	"testing"
	"time"
)

func TestVerify(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	body := []byte(`{"paymentId":"p1","outcome":"success"}`)
	now := time.Unix(1_800_000_000, 0)
	sign := func(ts time.Time) (string, string) {
		return strconv.FormatInt(ts.Unix(), 10), Sign(secret, ts.Unix(), body)
	}

	tamperedBody := append([]byte(nil), body...)
	tamperedBody[3] ^= 1

	okTS, okSig := sign(now)
	tests := []struct {
		name     string
		secret   []byte
		ts, sig  string
		body     []byte
		wantFail bool
	}{
		{"valid", secret, okTS, okSig, body, false},
		{"changed body", secret, okTS, okSig, tamperedBody, true},
		{"other secret", []byte("another-secret-another-secret-xx"), okTS, okSig, body, true},
		{"non-numeric timestamp", secret, "abc", okSig, body, true},
		{"empty signature", secret, okTS, "", body, true},
		{"non-hex signature", secret, okTS, "zz" + okSig[2:], body, true},
	}
	for _, d := range []struct {
		name string
		off  time.Duration
		fail bool
	}{
		{"exactly 5m old", -Tolerance, false},
		{"exactly 5m ahead", Tolerance, false},
		{"5m1s old", -Tolerance - time.Second, true},
		{"5m1s ahead", Tolerance + time.Second, true},
	} {
		ts, sig := sign(now.Add(d.off))
		tests = append(tests, struct {
			name     string
			secret   []byte
			ts, sig  string
			body     []byte
			wantFail bool
		}{d.name, secret, ts, sig, body, d.fail})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Verify(tt.secret, tt.ts, tt.sig, tt.body, now)
			if tt.wantFail {
				if !errors.Is(err, ErrInvalid) {
					t.Fatalf("err = %v, want ErrInvalid", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
