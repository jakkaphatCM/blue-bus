package omise

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateCharge_SendsFormAndAuth(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "skey_test_x" || pass != "" {
			t.Errorf("basic auth = %q %q %v", user, pass, ok)
		}
		if r.Header.Get("Omise-Version") != "2019-05-29" {
			t.Errorf("version = %q", r.Header.Get("Omise-Version"))
		}
		if r.Method != http.MethodPost || r.URL.Path != "/charges" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		want := map[string]string{
			"amount": "130000", "currency": "thb", "card": "tokn_1", "return_uri": "http://x/r",
			"description": "d1", "ref_id": "ref1", "metadata[order_id]": "o1",
		}
		for k, v := range want {
			if got := r.PostForm.Get(k); got != v {
				t.Errorf("%s = %q, want %q", k, got, v)
			}
		}
		w.Write([]byte(`{"object":"charge","id":"chrg_test_1","status":"pending","amount":130000,"currency":"thb","authorize_uri":"https://pay/auth","failure_code":null}`))
	}))
	defer srv.Close()
	c := New(srv.URL, "skey_test_x", nil)
	ch, err := c.CreateCharge(context.Background(), CreateChargeParams{
		AmountSatang: 130000, Token: "tokn_1", ReturnURI: "http://x/r", Description: "d1", RefID: "ref1",
		Metadata: map[string]string{"order_id": "o1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if ch.ID != "chrg_test_1" || ch.Status != "pending" || ch.AuthorizeURI != "https://pay/auth" || ch.Amount != 130000 || ch.FailureCode != nil {
		t.Errorf("charge = %+v", ch)
	}
}

func TestAPIError_Definitive(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/charges/bad" {
			w.WriteHeader(400)
			w.Write([]byte(`{"object":"error","code":"used_token","message":"secret-ish"}`))
			return
		}
		w.WriteHeader(503)
		w.Write([]byte(`oops`))
	}))
	c := New(srv.URL, "skey_test_x", nil)
	_, err := c.RetrieveCharge(context.Background(), "bad")
	ae, ok := err.(*APIError)
	if !ok || ae.Code != "used_token" || ae.Status != 400 || !IsDefinitive(err) {
		t.Fatalf("err = %#v", err)
	}
	if _, err := c.RetrieveCharge(context.Background(), "x"); err == nil || IsDefinitive(err) {
		t.Errorf("503 should be non-definitive: %v", err)
	}
	srv.Close()
	if _, err := c.RetrieveCharge(context.Background(), "x"); err == nil || IsDefinitive(err) {
		t.Errorf("closed server should be non-definitive: %v", err)
	}
}

func TestListRefunds_DecodesMetadata(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/charges/chrg_1/refunds" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		w.Write([]byte(`{"object":"list","data":[{"id":"rfnd_test_1","amount":5000,"metadata":{"payment_refund_id":"p1"}}]}`))
	}))
	defer srv.Close()
	rs, err := New(srv.URL, "k", nil).ListRefunds(context.Background(), "chrg_1")
	if v, _ := rs[0].MetaString("payment_refund_id"); err != nil || len(rs) != 1 || rs[0].ID != "rfnd_test_1" || rs[0].Amount != 5000 || v != "p1" {
		t.Fatalf("rs = %+v err = %v", rs, err)
	}
}

func TestCreateRefund_Amount(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.Method != http.MethodPost || r.URL.Path != "/charges/chrg_1/refunds" ||
			r.PostForm.Get("amount") != "7000" || r.PostForm.Get("metadata[payment_refund_id]") != "p1" {
			t.Errorf("request = %s %s %v", r.Method, r.URL.Path, r.PostForm)
		}
		w.Write([]byte(`{"id":"rfnd_test_2","amount":7000,"metadata":{"payment_refund_id":"p1"}}`))
	}))
	defer srv.Close()
	rf, err := New(srv.URL, "k", nil).CreateRefund(context.Background(), "chrg_1", 7000, map[string]string{"payment_refund_id": "p1"})
	if err != nil || rf.ID != "rfnd_test_2" || rf.Amount != 7000 {
		t.Fatalf("rf = %+v err = %v", rf, err)
	}
}

func TestFindChargeByDescription(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search" || r.URL.Query().Get("scope") != "charge" {
			t.Errorf("url = %s", r.URL)
		}
		if r.URL.Query().Get("query") == "none" {
			w.Write([]byte(`{"object":"search","data":[]}`))
			return
		}
		w.Write([]byte(`{"object":"search","data":[{"id":"chrg_other","description":"x"},{"id":"chrg_test_9","description":"want","status":"successful"}]}`))
	}))
	defer srv.Close()
	c := New(srv.URL, "k", nil)
	ch, err := c.FindChargeByDescription(context.Background(), "none")
	if err != nil || ch != nil {
		t.Fatalf("none: %+v %v", ch, err)
	}
	ch, err = c.FindChargeByDescription(context.Background(), "want")
	if err != nil || ch == nil || ch.ID != "chrg_test_9" {
		t.Fatalf("want: %+v %v", ch, err)
	}
}

// A refund made in the dashboard may carry non-string metadata values; the
// list still decodes and string values stay readable.
func TestListRefunds_ToleratesNonStringMetadata(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"object":"list","data":[` +
			`{"id":"rfnd_test_dash","amount":100,"metadata":{"ticket":42,"note":{"a":1},"flag":true,"payment_refund_id":null}},` +
			`{"id":"rfnd_test_1","amount":5000,"metadata":{"payment_refund_id":"p1"}}]}`))
	}))
	defer srv.Close()
	rs, err := New(srv.URL, "k", nil).ListRefunds(context.Background(), "chrg_1")
	if err != nil || len(rs) != 2 {
		t.Fatalf("rs = %+v err = %v", rs, err)
	}
	if v, ok := rs[0].MetaString("payment_refund_id"); ok || v != "" {
		t.Errorf("null value read as %q %v", v, ok)
	}
	if v, ok := rs[0].MetaString("ticket"); ok || v != "" {
		t.Errorf("numeric value read as %q %v", v, ok)
	}
	if v, ok := rs[1].MetaString("payment_refund_id"); !ok || v != "p1" {
		t.Errorf("string value = %q %v, want p1", v, ok)
	}
}

// A rejected key (401/403) is our configuration, not the customer's card:
// it is not a definitive refusal of the charge, and it is told apart.
func TestAuthFailure_NotDefinitive(t *testing.T) {
	for _, st := range []int{401, 403} {
		err := error(&APIError{Status: st, Code: "authentication_failure"})
		if IsDefinitive(err) || !IsAuthFailure(err) {
			t.Errorf("%d: definitive %v auth %v, want false / true", st, IsDefinitive(err), IsAuthFailure(err))
		}
	}
	for _, err := range []error{&APIError{Status: 400, Code: "used_token"}, &APIError{Status: 503}, context.DeadlineExceeded} {
		if IsAuthFailure(err) {
			t.Errorf("%v: auth failure, want not", err)
		}
	}
}
