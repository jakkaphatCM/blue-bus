// Package omise is a minimal Omise REST client (plain net/http). Keys are
// never written into errors or logs.
package omise

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const apiVersion = "2019-05-29"

// DefaultTimeout bounds every call of a client built with a nil http.Client.
const DefaultTimeout = 10 * time.Second

// ConnectTimeout bounds opening one connection (DNS, TCP) for a client built
// with a nil http.Client, so a host that does not answer fails fast and the
// call can try again within its deadline (the create call has 6s).
const ConnectTimeout = 2 * time.Second

// ConnectAttempts is how many times one call tries to open a connection. Only
// a connection that never opened is tried again: then Omise received nothing,
// so no charge or refund can be made twice. A request that was sent is never
// repeated.
const ConnectAttempts = 3

type Client struct {
	base, key string
	http      *http.Client
	// callTimeout bounds one call, connect retries included (DefaultTimeout).
	callTimeout time.Duration
	// retryWait is the pause before connect attempt n+1 (n from 1).
	retryWait func(n int) time.Duration
}

// New builds a client; a nil httpc gets DefaultTimeout and ConnectTimeout.
func New(base, secretKey string, httpc *http.Client) *Client {
	if httpc == nil {
		tr := http.DefaultTransport.(*http.Transport).Clone()
		tr.DialContext = (&net.Dialer{Timeout: ConnectTimeout, KeepAlive: 30 * time.Second}).DialContext
		httpc = &http.Client{Timeout: DefaultTimeout, Transport: tr}
	}
	return &Client{
		base: strings.TrimRight(base, "/"), key: secretKey, http: httpc, callTimeout: DefaultTimeout,
		retryWait: func(n int) time.Duration { return time.Duration(n) * 200 * time.Millisecond },
	}
}

// notSent reports an error from opening the connection (DNS lookup or TCP
// connect): the request never left this machine.
func notSent(err error) bool {
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return true
	}
	var opErr *net.OpError
	return errors.As(err, &opErr) && opErr.Op == "dial"
}

type Charge struct {
	ID             string  `json:"id"`
	Status         string  `json:"status"`
	Currency       string  `json:"currency"`
	Amount         int64   `json:"amount"`
	Description    string  `json:"description"`
	AuthorizeURI   string  `json:"authorize_uri"`
	FailureCode    *string `json:"failure_code"`
	FailureMessage *string `json:"failure_message"`
}

// Refund is a refund on a charge. Metadata values are any JSON value: a
// refund made in the dashboard may carry numbers or objects, and one such
// refund must not break decoding the whole list. Read them with MetaString.
type Refund struct {
	ID       string         `json:"id"`
	Amount   int64          `json:"amount"`
	Metadata map[string]any `json:"metadata"`
}

// MetaString returns the metadata value under key when it is a string.
func (r Refund) MetaString(key string) (string, bool) {
	v, ok := r.Metadata[key].(string)
	return v, ok
}

type CreateChargeParams struct {
	AmountSatang int64
	Token        string
	ReturnURI    string
	Description  string
	RefID        string
	Metadata     map[string]string
}

// APIError is a non-2xx answer from Omise. Error() carries status and code only.
type APIError struct {
	Status        int
	Code, Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("omise: status %d code %s", e.Status, e.Code)
}

// IsDefinitive reports a 4xx answer (except 401/403, 408 and 429): Omise
// refused the request itself, so nothing happened. Network errors, timeouts
// and 5xx are not. A rejected key (401/403, IsAuthFailure) is not either: it
// is our configuration, never the customer's card.
func IsDefinitive(err error) bool {
	var ae *APIError
	if !errors.As(err, &ae) || IsAuthFailure(err) {
		return false
	}
	return ae.Status >= 400 && ae.Status < 500 && ae.Status != 408 && ae.Status != 429
}

// IsAuthFailure reports a 401 or 403: Omise rejected our key (wrong, revoked
// or lacking permission). Nothing was done.
func IsAuthFailure(err error) bool {
	var ae *APIError
	return errors.As(err, &ae) && (ae.Status == 401 || ae.Status == 403)
}

func (c *Client) do(ctx context.Context, method, path string, form url.Values, out any) error {
	ctx, cancel := context.WithTimeout(ctx, c.callTimeout)
	defer cancel()
	resp, err := c.send(ctx, method, path, form)
	if err != nil {
		// url.Error holds only the URL (no key); keep the cause for timeouts.
		return fmt.Errorf("omise: request failed: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("omise: read body: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		ae := &APIError{Status: resp.StatusCode}
		var e struct{ Code, Message string }
		if json.Unmarshal(raw, &e) == nil {
			ae.Code, ae.Message = e.Code, e.Message
		}
		return ae
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("omise: decode response: %w", err)
	}
	return nil
}

// send makes the request, opening the connection up to ConnectAttempts times
// while it fails before anything is sent (notSent) and ctx allows.
func (c *Client) send(ctx context.Context, method, path string, form url.Values) (*http.Response, error) {
	for attempt := 1; ; attempt++ {
		var body io.Reader
		if form != nil {
			body = strings.NewReader(form.Encode())
		}
		req, err := http.NewRequestWithContext(ctx, method, c.base+path, body)
		if err != nil {
			return nil, errors.New("omise: build request")
		}
		req.SetBasicAuth(c.key, "")
		req.Header.Set("Omise-Version", apiVersion)
		if form != nil {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		resp, err := c.http.Do(req)
		if err == nil || attempt >= ConnectAttempts || !notSent(err) || ctx.Err() != nil {
			return resp, err
		}
		t := time.NewTimer(c.retryWait(attempt))
		select {
		case <-ctx.Done():
			t.Stop()
			return nil, err
		case <-t.C:
		}
	}
}

func (c *Client) CreateCharge(ctx context.Context, p CreateChargeParams) (*Charge, error) {
	f := url.Values{}
	f.Set("amount", strconv.FormatInt(p.AmountSatang, 10))
	f.Set("currency", "thb")
	f.Set("card", p.Token)
	f.Set("return_uri", p.ReturnURI)
	f.Set("description", p.Description)
	f.Set("ref_id", p.RefID)
	for k, v := range p.Metadata {
		f.Set("metadata["+k+"]", v)
	}
	var ch Charge
	if err := c.do(ctx, http.MethodPost, "/charges", f, &ch); err != nil {
		return nil, err
	}
	return &ch, nil
}

func (c *Client) RetrieveCharge(ctx context.Context, id string) (*Charge, error) {
	var ch Charge
	if err := c.do(ctx, http.MethodGet, "/charges/"+url.PathEscape(id), nil, &ch); err != nil {
		return nil, err
	}
	return &ch, nil
}

// FindChargeByDescription returns the charge whose description equals d, or nil, nil.
func (c *Client) FindChargeByDescription(ctx context.Context, d string) (*Charge, error) {
	var res struct {
		Data []Charge `json:"data"`
	}
	q := url.Values{"scope": {"charge"}, "query": {d}}
	if err := c.do(ctx, http.MethodGet, "/search?"+q.Encode(), nil, &res); err != nil {
		return nil, err
	}
	for i := range res.Data {
		if res.Data[i].Description == d {
			return &res.Data[i], nil
		}
	}
	return nil, nil
}

func (c *Client) ListRefunds(ctx context.Context, chargeID string) ([]Refund, error) {
	var res struct {
		Data []Refund `json:"data"`
	}
	if err := c.do(ctx, http.MethodGet, "/charges/"+url.PathEscape(chargeID)+"/refunds", nil, &res); err != nil {
		return nil, err
	}
	return res.Data, nil
}

func (c *Client) CreateRefund(ctx context.Context, chargeID string, amountSatang int64, metadata map[string]string) (*Refund, error) {
	f := url.Values{}
	f.Set("amount", strconv.FormatInt(amountSatang, 10))
	for k, v := range metadata {
		f.Set("metadata["+k+"]", v)
	}
	var rf Refund
	if err := c.do(ctx, http.MethodPost, "/charges/"+url.PathEscape(chargeID)+"/refunds", f, &rf); err != nil {
		return nil, err
	}
	return &rf, nil
}
