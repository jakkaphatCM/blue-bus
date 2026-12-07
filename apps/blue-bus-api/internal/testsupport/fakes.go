//go:build integration

package testsupport

import (
	"context"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/third-party/google"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/third-party/mailer"
)

var (
	_ mailer.Mailer   = (*FakeMailer)(nil)
	_ google.Verifier = (*FakeGoogle)(nil)
)

// ResetMail is one password reset mail captured by FakeMailer.
type ResetMail struct {
	To, Name, Link string
}

// Token returns the token query parameter of the reset link.
func (m ResetMail) Token(t *testing.T) string {
	t.Helper()
	u, err := url.Parse(m.Link)
	if err != nil {
		t.Fatalf("parse reset link %q: %v", m.Link, err)
	}
	tok := u.Query().Get("token")
	if tok == "" {
		t.Fatalf("reset link %q has no token", m.Link)
	}
	return tok
}

// FakeMailer records reset mail on a buffered channel. The auth usecase
// sends reset mail asynchronously, so tests wait on Next rather than sleep.
type FakeMailer struct {
	mails chan ResetMail
}

func NewFakeMailer() *FakeMailer {
	return &FakeMailer{mails: make(chan ResetMail, 16)}
}

func (m *FakeMailer) SendPasswordReset(_ context.Context, to, name, link string) error {
	m.mails <- ResetMail{To: to, Name: name, Link: link}
	return nil
}

func (m *FakeMailer) Send(context.Context, mailer.Message) error { return nil }

// Next waits up to 5s for the next mail and fails the test if none arrives.
func (m *FakeMailer) Next(t *testing.T) ResetMail {
	t.Helper()
	select {
	case mail := <-m.mails:
		return mail
	case <-time.After(5 * time.Second):
		t.Fatal("no reset mail sent within 5s")
		return ResetMail{}
	}
}

// FakeGoogle accepts the ID tokens registered with Add and rejects the rest
// with ErrGoogleTokenInvalid, as the real verifier does.
type FakeGoogle struct {
	mu     sync.Mutex
	tokens map[string]google.Identity
}

func NewFakeGoogle() *FakeGoogle {
	return &FakeGoogle{tokens: map[string]google.Identity{}}
}

// Add makes idToken verify as id.
func (g *FakeGoogle) Add(idToken string, id google.Identity) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.tokens[idToken] = id
}

func (g *FakeGoogle) Verify(_ context.Context, idToken string) (*google.Identity, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	id, ok := g.tokens[idToken]
	if !ok {
		return nil, apperror.ErrGoogleTokenInvalid
	}
	return &id, nil
}
