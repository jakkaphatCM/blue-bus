package responseForm

import (
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
)

// CheckInRecordResponse is one check-in. staffId is the staff user's public ID.
type CheckInRecordResponse struct {
	At        string `json:"at" example:"2026-12-03T00:40:00Z"`
	StaffID   string `json:"staffId"`
	StaffName string `json:"staffName"`
	Method    string `json:"method" enums:"qr,manual" example:"qr"`
}

func newCheckInRecordResponse(r *usecase.CheckInRecordView) *CheckInRecordResponse {
	if r == nil {
		return nil
	}
	return &CheckInRecordResponse{At: formatTime(r.At), StaffID: r.StaffID, StaffName: r.StaffName, Method: string(r.Method)}
}

// CheckInVerdictResponse is one ticket judged against the selected trip. For
// invalid_code only outcome is meaningful (the other strings are empty).
type CheckInVerdictResponse struct {
	Outcome          string                 `json:"outcome" enums:"valid,checked_in,already_checked_in,ticket_cancelled,trip_cancelled,not_paid,wrong_trip,too_early,departed,invalid_code"`
	TicketID         string                 `json:"ticketId"`
	PassengerName    string                 `json:"passengerName"`
	SeatNo           string                 `json:"seatNo" example:"1A"`
	BookingID        string                 `json:"bookingId"`
	BookingReference string                 `json:"bookingReference" example:"K7M2QX"`
	BookingStatus    string                 `json:"bookingStatus"`
	PaymentStatus    string                 `json:"paymentStatus"`
	CheckIn          *CheckInRecordResponse `json:"checkIn"`
	RealTrip         *AdminTripResponse     `json:"realTrip" description:"wrong_trip only: the trip the ticket belongs to"`
	OpensAt          *string                `json:"opensAt" example:"2026-12-03T00:00:00Z" description:"too_early only"`
}

func NewCheckInVerdictResponse(v usecase.CheckInTicketView) CheckInVerdictResponse {
	out := CheckInVerdictResponse{
		Outcome: string(v.Outcome), TicketID: v.TicketID, PassengerName: v.PassengerName, SeatNo: v.SeatNo,
		BookingID: v.BookingID, BookingReference: v.BookingReference,
		BookingStatus: string(v.BookingStatus), PaymentStatus: string(v.PaymentStatus),
		CheckIn: newCheckInRecordResponse(v.CheckIn), OpensAt: formatTimePtr(v.OpensAt),
	}
	if v.RealTrip != nil {
		t := NewAdminTripResponse(*v.RealTrip)
		out.RealTrip = &t
	}
	return out
}

// CheckInLookupResponse is a booking found by reference on the selected trip.
// outcome is set when the booking as a whole cannot board (tickets is then empty).
type CheckInLookupResponse struct {
	BookingID        string                   `json:"bookingId"`
	BookingReference string                   `json:"bookingReference" example:"K7M2QX"`
	BookingStatus    string                   `json:"bookingStatus"`
	PaymentStatus    string                   `json:"paymentStatus"`
	Outcome          *string                  `json:"outcome" enums:"not_paid,ticket_cancelled"`
	Tickets          []CheckInVerdictResponse `json:"tickets"`
}

func NewCheckInLookupResponse(v *usecase.LookupView) CheckInLookupResponse {
	tickets := make([]CheckInVerdictResponse, len(v.Tickets))
	for i, t := range v.Tickets {
		tickets[i] = NewCheckInVerdictResponse(t)
	}
	var outcome *string
	if v.Outcome != nil {
		s := string(*v.Outcome)
		outcome = &s
	}
	return CheckInLookupResponse{
		BookingID: v.BookingID, BookingReference: v.BookingReference, BookingStatus: string(v.BookingStatus),
		PaymentStatus: string(v.PaymentStatus), Outcome: outcome, Tickets: tickets,
	}
}

// ManifestRowResponse is one passenger on the manifest. checkIn is null until
// checked in; bookingCancelled marks a checked-in ticket whose booking was
// cancelled later.
type ManifestRowResponse struct {
	TicketID         string                 `json:"ticketId"`
	PassengerName    string                 `json:"passengerName"`
	SeatNo           string                 `json:"seatNo" example:"1A"`
	BookingID        string                 `json:"bookingId"`
	BookingReference string                 `json:"bookingReference" example:"K7M2QX"`
	CheckIn          *CheckInRecordResponse `json:"checkIn"`
	BookingCancelled bool                   `json:"bookingCancelled"`
}

// ManifestResponse is GET /api/v1/trips/{tripId}/manifest. rows are in seat
// order; serverTime is the now the counts were read at.
type ManifestResponse struct {
	Trip       AdminTripResponse     `json:"trip"`
	OpensAt    string                `json:"opensAt" example:"2026-12-03T00:00:00Z"`
	CheckedIn  int                   `json:"checkedIn"`
	Total      int                   `json:"total"`
	ServerTime string                `json:"serverTime" example:"2026-12-03T00:30:00Z"`
	Rows       []ManifestRowResponse `json:"rows"`
	// AllowedSteps are the trip status steps open at serverTime; overdue is a
	// trip still scheduled at or after departure.
	AllowedSteps []string `json:"allowedSteps" enums:"scheduled,departed,completed"`
	Overdue      bool     `json:"overdue"`
}

func NewManifestResponse(v *usecase.ManifestView) ManifestResponse {
	rows := make([]ManifestRowResponse, len(v.Rows))
	for i, r := range v.Rows {
		rows[i] = ManifestRowResponse{
			TicketID: r.TicketID, PassengerName: r.PassengerName, SeatNo: r.SeatNo, BookingID: r.BookingID,
			BookingReference: r.BookingReference, CheckIn: newCheckInRecordResponse(r.CheckIn), BookingCancelled: r.BookingCancelled,
		}
	}
	steps := make([]string, len(v.AllowedSteps))
	for i, s := range v.AllowedSteps {
		steps[i] = string(s)
	}
	return ManifestResponse{
		AllowedSteps: steps, Overdue: v.Overdue,
		Trip: NewAdminTripResponse(v.Trip), OpensAt: formatTime(v.OpensAt), CheckedIn: v.CheckedIn, Total: v.Total,
		ServerTime: formatTime(v.ServerTime), Rows: rows,
	}
}

// CheckInHistoryResponse is one check-in on a trip, newest first.
type CheckInHistoryResponse struct {
	TicketID         string `json:"ticketId"`
	PassengerName    string `json:"passengerName"`
	SeatNo           string `json:"seatNo" example:"1A"`
	BookingReference string `json:"bookingReference" example:"K7M2QX"`
	StaffID          string `json:"staffId"`
	StaffName        string `json:"staffName"`
	Method           string `json:"method" enums:"qr,manual" example:"qr"`
	At               string `json:"at" example:"2026-12-03T00:40:00Z"`
	BookingCancelled bool   `json:"bookingCancelled"`
}

func NewCheckInHistoryResponse(v usecase.CheckInHistoryView) CheckInHistoryResponse {
	return CheckInHistoryResponse{
		TicketID: v.TicketID, PassengerName: v.PassengerName, SeatNo: v.SeatNo, BookingReference: v.BookingReference,
		StaffID: v.StaffID, StaffName: v.StaffName, Method: string(v.Method), At: formatTime(v.At), BookingCancelled: v.BookingCancelled,
	}
}

// Envelopes for the OpenAPI spec.

type CheckInVerdictData struct {
	Kind string                 `json:"kind" example:"staff.checkInVerdict"`
	Item CheckInVerdictResponse `json:"item"`
}
type CheckInVerdictEnvelope struct {
	APIVersion string             `json:"apiVersion" example:"1.0.0"`
	Data       CheckInVerdictData `json:"data"`
}

type CheckInLookupData struct {
	Kind string                `json:"kind" example:"staff.checkInLookup"`
	Item CheckInLookupResponse `json:"item"`
}
type CheckInLookupEnvelope struct {
	APIVersion string            `json:"apiVersion" example:"1.0.0"`
	Data       CheckInLookupData `json:"data"`
}

type CheckInResultData struct {
	Kind  string                   `json:"kind" example:"staff.checkInResult"`
	Items []CheckInVerdictResponse `json:"items"`
}
type CheckInResultEnvelope struct {
	APIVersion string            `json:"apiVersion" example:"1.0.0"`
	Data       CheckInResultData `json:"data"`
}

type ManifestData struct {
	Kind string           `json:"kind" example:"trip.manifest"`
	Item ManifestResponse `json:"item"`
}
type ManifestEnvelope struct {
	APIVersion string       `json:"apiVersion" example:"1.0.0"`
	Data       ManifestData `json:"data"`
}

type CheckInHistoryData struct {
	Kind  string                   `json:"kind" example:"trip.checkIn"`
	Items []CheckInHistoryResponse `json:"items"`
}
type CheckInHistoryEnvelope struct {
	APIVersion string             `json:"apiVersion" example:"1.0.0"`
	Data       CheckInHistoryData `json:"data"`
}
