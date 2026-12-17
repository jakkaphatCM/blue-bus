package omise

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// flakyDialClient fails its first `fail` dials the way an unreachable host
// does (a dial error: nothing was sent), then dials for real.
func flakyDialClient(fail int32, dials *atomic.Int32) *http.Client {
	var d net.Dialer
	tr := &http.Transport{
		DisableKeepAlives: true,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			if dials.Add(1) <= fail {
				return nil, &net.OpError{Op: "dial", Net: network, Err: errors.New("connect: connection timed out")}
			}
			return d.DialContext(ctx, network, addr)
		},
	}
	return &http.Client{Transport: tr, Timeout: 5 * time.Second}
}

func chargeServer(hits *atomic.Int32) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_, _ = w.Write([]byte(`{"object":"charge","id":"chrg_test_1","status":"successful","amount":100,"currency":"THB"}`))
	}))
}

func TestDo_RetriesAConnectionThatNeverOpened(t *testing.T) {
	var dials, hits atomic.Int32
	srv := chargeServer(&hits)
	defer srv.Close()
	c := New(srv.URL, "skey_test_x", flakyDialClient(2, &dials))
	c.retryWait = func(int) time.Duration { return time.Millisecond }

	ch, err := c.CreateCharge(context.Background(), CreateChargeParams{AmountSatang: 100, Token: "tokn_1"})
	if err != nil {
		t.Fatalf("err = %v, want the third dial to succeed", err)
	}
	if ch.ID != "chrg_test_1" || dials.Load() != 3 || hits.Load() != 1 {
		t.Errorf("charge %q, dials %d, server hits %d; want chrg_test_1, 3, 1", ch.ID, dials.Load(), hits.Load())
	}
}

func TestDo_GivesUpAfterMaxConnectAttempts(t *testing.T) {
	var dials, hits atomic.Int32
	srv := chargeServer(&hits)
	defer srv.Close()
	c := New(srv.URL, "skey_test_x", flakyDialClient(100, &dials))
	c.retryWait = func(int) time.Duration { return time.Millisecond }

	_, err := c.CreateCharge(context.Background(), CreateChargeParams{AmountSatang: 100, Token: "tokn_1"})
	if err == nil || IsDefinitive(err) {
		t.Fatalf("err = %v, want a non-definitive error", err)
	}
	if dials.Load() != ConnectAttempts || hits.Load() != 0 {
		t.Errorf("dials %d, hits %d; want %d, 0", dials.Load(), hits.Load(), ConnectAttempts)
	}
}

func TestDo_StopsRetryingWhenTheContextEnds(t *testing.T) {
	var dials, hits atomic.Int32
	srv := chargeServer(&hits)
	defer srv.Close()
	c := New(srv.URL, "skey_test_x", flakyDialClient(100, &dials))
	c.retryWait = func(int) time.Duration { return time.Hour }

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := c.CreateCharge(ctx, CreateChargeParams{AmountSatang: 100, Token: "tokn_1"})
	if err == nil || time.Since(start) > 2*time.Second || dials.Load() != 1 {
		t.Errorf("err %v after %s with %d dials; want an error at the deadline after 1 dial", err, time.Since(start), dials.Load())
	}
}

// A request that reached Omise must never be sent again: the connection
// drops after the server read it, so Omise may have charged.
func TestDo_NeverRetriesARequestThatWasSent(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		conn, _, err := w.(http.Hijacker).Hijack()
		if err == nil {
			_ = conn.Close()
		}
	}))
	defer srv.Close()
	c := New(srv.URL, "skey_test_x", &http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 5 * time.Second})
	c.retryWait = func(int) time.Duration { return time.Millisecond }

	_, err := c.CreateCharge(context.Background(), CreateChargeParams{AmountSatang: 100, Token: "tokn_1"})
	if err == nil || hits.Load() != 1 {
		t.Errorf("err %v, server hits %d; want an error and exactly 1 hit", err, hits.Load())
	}
}

func TestNew_DefaultClientBoundsTheConnect(t *testing.T) {
	c := New("https://api.omise.co", "skey_test_x", nil)
	if c.http.Timeout != DefaultTimeout {
		t.Errorf("timeout = %s, want %s", c.http.Timeout, DefaultTimeout)
	}
	if ConnectTimeout*ConnectAttempts > 2*DefaultTimeout || ConnectTimeout >= DefaultTimeout {
		t.Errorf("ConnectTimeout %s × %d attempts is out of proportion to DefaultTimeout %s", ConnectTimeout, ConnectAttempts, DefaultTimeout)
	}
}

// Lease invariants elsewhere assume one call takes at most DefaultTimeout,
// retries included.
func TestDo_WholeCallBoundedByCallTimeout(t *testing.T) {
	var dials, hits atomic.Int32
	srv := chargeServer(&hits)
	defer srv.Close()
	c := New(srv.URL, "skey_test_x", flakyDialClient(100, &dials))
	c.callTimeout = 50 * time.Millisecond
	c.retryWait = func(int) time.Duration { return 40 * time.Millisecond }

	start := time.Now()
	_, err := c.CreateCharge(context.Background(), CreateChargeParams{AmountSatang: 100, Token: "tokn_1"})
	if err == nil || time.Since(start) > time.Second || dials.Load() >= ConnectAttempts {
		t.Errorf("err %v after %s with %d dials; want an error within the call timeout before all attempts", err, time.Since(start), dials.Load())
	}
}
