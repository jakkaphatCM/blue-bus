package enums

// EmailKind is the kind of message an email_outbox row carries.
type EmailKind string

const (
	EmailKindTripCancelled   EmailKind = "trip_cancelled"
	EmailKindTripTimeChanged EmailKind = "trip_time_changed"
)

func (k EmailKind) Valid() bool { return k == EmailKindTripCancelled || k == EmailKindTripTimeChanged }
