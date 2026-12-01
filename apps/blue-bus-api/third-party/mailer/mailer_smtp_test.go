package mailer

import (
	"bufio"
	"context"
	"net"
	"strings"
	"testing"
	"time"
)

const testFrom = "Blue Bus <no-reply@bluebus.local>"

// listen starts a TCP listener on a free local port that serve handles, one
// connection at a time.
func listen(t *testing.T, serve func(net.Conn)) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				serve(conn)
			}()
		}
	}()
	return ln.Addr().String()
}

// A server that accepts but never speaks must not hold the sender past its
// context deadline (smtp.SendMail has no timeout of its own).
func TestSMTPMailer_HangingServerHonoursContextDeadline(t *testing.T) {
	done := make(chan struct{})
	t.Cleanup(func() { close(done) })
	addr := listen(t, func(net.Conn) { <-done })
	m := &smtpMailer{addr: addr, from: testFrom}

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	result := make(chan error, 1)
	go func() { result <- m.SendPasswordReset(ctx, "a@b.com", "N", "http://x/reset-password?token=t") }()

	select {
	case err := <-result:
		if err == nil {
			t.Fatal("send to a silent server succeeded")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("send ignored the context deadline")
	}
}

// fakeSMTP speaks just enough SMTP for one message and reports what it got.
func fakeSMTP(got chan<- string) func(net.Conn) {
	return func(conn net.Conn) {
		r := bufio.NewReader(conn)
		write := func(s string) { _, _ = conn.Write([]byte(s + "\r\n")) }
		write("220 fake ESMTP")
		var data strings.Builder
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			cmd := strings.ToUpper(strings.TrimSpace(line))
			switch {
			case strings.HasPrefix(cmd, "EHLO"), strings.HasPrefix(cmd, "HELO"):
				write("250 fake")
			case strings.HasPrefix(cmd, "MAIL FROM"), strings.HasPrefix(cmd, "RCPT TO"):
				data.WriteString(strings.TrimSpace(line) + "\n")
				write("250 ok")
			case cmd == "DATA":
				write("354 go ahead")
				for {
					l, err := r.ReadString('\n')
					if err != nil {
						return
					}
					if l == ".\r\n" {
						break
					}
					data.WriteString(l)
				}
				write("250 queued")
			case cmd == "QUIT":
				write("221 bye")
				got <- data.String()
				return
			default:
				write("502 unsupported")
			}
		}
	}
}

func TestSMTPMailer_DeliversMessage(t *testing.T) {
	got := make(chan string, 1)
	m := &smtpMailer{addr: listen(t, fakeSMTP(got)), from: testFrom}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := m.SendPasswordReset(ctx, "a@b.com", "Somchai", "http://x/reset-password?token=abc"); err != nil {
		t.Fatalf("SendPasswordReset: %v", err)
	}
	select {
	case s := <-got:
		for _, want := range []string{"MAIL FROM:<no-reply@bluebus.local>", "RCPT TO:<a@b.com>", "To: a@b.com", "http://x/reset-password?token=abc"} {
			if !strings.Contains(s, want) {
				t.Errorf("server did not receive %q in:\n%s", want, s)
			}
		}
	case <-time.After(2 * time.Second):
		t.Fatal("server never saw QUIT")
	}
}
