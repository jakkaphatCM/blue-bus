package engine

import (
	"context"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestServeShutsDownGracefully(t *testing.T) {
	started := make(chan struct{})
	r := New()
	r.GET("/slow", func(c *Context) {
		close(started)
		time.Sleep(200 * time.Millisecond)
		c.String(http.StatusOK, "done")
	})

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	served := make(chan error, 1)
	go func() { served <- r.serve(ctx, ln, ServerConfig{}.withDefaults()) }()

	resp := make(chan int, 1)
	go func() {
		res, err := http.Get("http://" + ln.Addr().String() + "/slow")
		if err != nil {
			resp <- -1
			return
		}
		res.Body.Close()
		resp <- res.StatusCode
	}()

	<-started
	cancel() // shutdown while request is in flight

	if code := <-resp; code != 200 {
		t.Fatalf("in-flight request should finish, got %d", code)
	}
	if err := <-served; err != nil {
		t.Fatalf("serve: %v", err)
	}
}

// Review Focus 3: a long-lived response that returns on Draining lets
// shutdown finish well before ShutdownTimeout.
func TestServe_DrainingClosesStreams(t *testing.T) {
	r := New()
	select {
	case <-r.Draining():
		t.Fatal("Draining closed before Serve")
	default:
	}

	started := make(chan struct{})
	r.GET("/stream", func(c *Context) {
		c.Status(http.StatusOK)
		c.Writer.Flush()
		close(started)
		<-r.Draining()
	})

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	served := make(chan error, 1)
	go func() { served <- r.serve(ctx, ln, ServerConfig{}.withDefaults()) }()

	clientDone := make(chan struct{})
	go func() {
		defer close(clientDone)
		res, err := http.Get("http://" + ln.Addr().String() + "/stream")
		if err != nil {
			return
		}
		_, _ = io.Copy(io.Discard, res.Body)
		_ = res.Body.Close()
	}()

	<-started
	cancel()

	select {
	case err := <-served:
		if err != nil {
			t.Fatalf("serve: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Serve did not return within 1s of shutdown with an open stream")
	}
	<-clientDone
}
