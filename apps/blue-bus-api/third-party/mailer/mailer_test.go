package mailer

import (
	"mime"
	"strings"
	"testing"
)

func TestBuildResetMessage_ContainsLinkAndBothLanguages(t *testing.T) {
	msg, err := buildResetMessage("Blue Bus <no-reply@bluebus.local>", "a@b.com", "Somchai", "http://x/reset?token=abc")
	if err != nil {
		t.Fatal(err)
	}
	s := string(msg)
	for _, want := range []string{
		"To: a@b.com\r\n",
		"http://x/reset?token=abc",
		"MIME-Version: 1.0\r\n",
		"charset=UTF-8",
		"สวัสดี Somchai",
		"Hello Somchai",
		"30 นาที",
		"30 minutes",
		"ครั้งเดียว",
		"only once",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("message missing %q", want)
		}
	}
	if strings.Index(s, "สวัสดี") > strings.Index(s, "Hello") {
		t.Error("Thai section must come first")
	}
	var subj string
	for _, l := range strings.Split(s, "\r\n") {
		if strings.HasPrefix(l, "Subject: ") {
			subj = strings.TrimPrefix(l, "Subject: ")
		}
	}
	dec, err := new(mime.WordDecoder).DecodeHeader(subj)
	if err != nil || dec != "รีเซ็ตรหัสผ่าน Blue Bus / Reset your Blue Bus password" {
		t.Errorf("subject decode = %q, %v", dec, err)
	}
}

func TestBuildResetMessage_RejectsHeaderInjection(t *testing.T) {
	if _, err := buildResetMessage("Blue Bus <n@b.local>", "a@b.com\r\nBcc: x@y.com", "N", "l"); err == nil {
		t.Error("expected error for CRLF in to")
	}
	if _, err := buildResetMessage("Blue Bus <n@b.local>", "a@b.com", "N\r\nBcc: x@y.com", "l"); err == nil {
		t.Error("expected error for CRLF in name")
	}
}
