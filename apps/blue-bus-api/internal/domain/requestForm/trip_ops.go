package requestForm

// EditTripRequest is the body of PATCH /api/v1/admin/trips/{tripId}. Every
// field is required, also the ones that do not change. Shape only: the
// usecase validates the values.
type EditTripRequest struct {
	RouteID     string `json:"routeId" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PA"`
	BusID       string `json:"busId" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PA"`
	DepartureAt string `json:"departureAt" description:"RFC 3339" example:"2026-12-12T01:00:00Z"`
	ArrivalAt   string `json:"arrivalAt" description:"RFC 3339" example:"2026-12-12T03:00:00Z"`
	Price       string `json:"price" description:"Decimal string in THB" example:"650.00"`
}

// EditTripPath documents the path and body of PATCH /api/v1/admin/trips/{tripId}.
type EditTripPath struct {
	TripPath
	EditTripRequest
}
