package usecase

import (
	"testing"
	"time"
)

func TestEmailLease_CoversFullBatch(t *testing.T) {
	if worst := time.Duration(EmailBatch) * EmailSendTimeout; EmailLease <= worst {
		t.Fatalf("EmailLease %s must exceed a full batch (%s)", EmailLease, worst)
	}
}
