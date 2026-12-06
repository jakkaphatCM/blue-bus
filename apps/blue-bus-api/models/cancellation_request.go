package models

import (
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// CancellationRequest is a customer's request to cancel a confirmed booking.
// Notes are customer free text and are never logged.
type CancellationRequest struct {
	ID           uint   `gorm:"primaryKey" json:"-"`
	PublicID     string `gorm:"column:public_id"`
	BookingID    uint   `gorm:"column:booking_id"`
	UserID       uint   `gorm:"column:user_id"`
	Reason       enums.CancellationRequestReason
	Note         *string
	Status       enums.CancellationRequestStatus
	DecidedBy    *uint `gorm:"column:decided_by"`
	DecisionNote *string
	CreatedAt    time.Time
	DecidedAt    *time.Time `gorm:"column:decided_at"`
	UpdatedAt    time.Time
}

func (CancellationRequest) TableName() string { return "cancellation_requests" }

// ShownStatus is the shown status at now, and the only Go definition of it: a
// request still pending at or past the booking's first departure reads lapsed
// even though nothing is stored. SQL that filters on it must agree.
func (r CancellationRequest) ShownStatus(firstDeparture, now time.Time) enums.CancellationRequestStatus {
	if r.Status == enums.CancellationRequestStatusPending && !now.Before(firstDeparture) {
		return enums.CancellationRequestStatusLapsed
	}
	return r.Status
}
