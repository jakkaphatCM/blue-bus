package responseForm

import "github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"

// DashboardRevenueResponse is the revenue of confirmed and completed
// bookings by payment date, as money strings.
type DashboardRevenueResponse struct {
	Today     string `json:"today" example:"1300.00"`
	Last7Days string `json:"last7Days" example:"9100.00"`
	AllTime   string `json:"allTime" example:"52000.00"`
}

// DashboardTripResponse is an upcoming trip with its sold seats and capacity.
type DashboardTripResponse struct {
	AdminTripResponse
	SeatsSold int `json:"seatsSold" example:"12"`
	Capacity  int `json:"capacity" example:"45"`
}

// DashboardCheckInResponse is today's check-in progress; trips counts the
// non-cancelled trips departing today.
type DashboardCheckInResponse struct {
	CheckedIn int `json:"checkedIn" example:"8"`
	Expected  int `json:"expected" example:"30"`
	Trips     int `json:"trips" example:"3"`
}

// AdminDashboardResponse is the Admin dashboard at serverTime.
type AdminDashboardResponse struct {
	ServerTime    string                   `json:"serverTime" format:"date-time"`
	Revenue       DashboardRevenueResponse `json:"revenue"`
	UpcomingTrips []DashboardTripResponse  `json:"upcomingTrips"`
	CheckInToday  DashboardCheckInResponse `json:"checkInToday"`
}

// NewAdminDashboardResponse maps the usecase view; upcomingTrips is never null.
func NewAdminDashboardResponse(v *usecase.AdminDashboardView) AdminDashboardResponse {
	trips := make([]DashboardTripResponse, 0, len(v.UpcomingTrips))
	for _, t := range v.UpcomingTrips {
		trips = append(trips, DashboardTripResponse{
			AdminTripResponse: NewAdminTripResponse(t.Trip), SeatsSold: t.SeatsSold, Capacity: t.Capacity,
		})
	}
	return AdminDashboardResponse{
		ServerTime: formatTime(v.ServerTime),
		Revenue: DashboardRevenueResponse{
			Today:     v.RevenueToday.StringFixed(2),
			Last7Days: v.RevenueLast7Days.StringFixed(2),
			AllTime:   v.RevenueAllTime.StringFixed(2),
		},
		UpcomingTrips: trips,
		CheckInToday:  DashboardCheckInResponse{CheckedIn: v.CheckInToday.CheckedIn, Expected: v.CheckInToday.Expected, Trips: v.CheckInToday.Trips},
	}
}

type AdminDashboardData struct {
	Kind string                 `json:"kind" example:"admin.dashboard"`
	Item AdminDashboardResponse `json:"item"`
}

// AdminDashboardEnvelope documents GET /api/v1/admin/dashboard.
type AdminDashboardEnvelope struct {
	APIVersion string             `json:"apiVersion" example:"1.0.0"`
	Data       AdminDashboardData `json:"data"`
}
