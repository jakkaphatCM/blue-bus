package usecase

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/third-party/mailer"
)

func TestEmailLease_CoversFullBatch(t *testing.T) {
	if worst := time.Duration(EmailBatch) * EmailSendTimeout; EmailLease <= worst {
		t.Fatalf("EmailLease %s must exceed a full batch (%s)", EmailLease, worst)
	}
}

func TestRenderEmail_BookingCancelledByAdmin(t *testing.T) {
	raw, err := json.Marshal(mailer.BookingCancelledByAdminData{
		Reference: "ABC123", Route: "A → B", DepartureTH: "th", DepartureEN: "en", Refund: "1,300.00", Link: "http://c/bookings/X",
	})
	if err != nil {
		t.Fatal(err)
	}
	msg, err := renderEmail(models.EmailOutbox{Kind: enums.EmailKindBookingCancelledByAdmin, ToEmail: "c@example.com", Payload: raw})
	if err != nil {
		t.Fatalf("renderEmail: %v", err)
	}
	if msg.To != "c@example.com" || !strings.Contains(msg.Subject, "cancelled by our staff") ||
		!strings.Contains(msg.Body, "ABC123") || !strings.Contains(msg.Body, "1,300.00") || !strings.Contains(msg.Body, "http://c/bookings/X") {
		t.Errorf("message = %+v", msg)
	}
	if _, err := renderEmail(models.EmailOutbox{Kind: enums.EmailKindBookingCancelledByAdmin, Payload: []byte("{")}); err == nil {
		t.Error("bad payload decoded without error")
	}
}
