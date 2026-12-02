package enums

// CatalogueStatus is the active flag of stations and buses.
type CatalogueStatus string

const (
	CatalogueStatusActive   CatalogueStatus = "active"
	CatalogueStatusInactive CatalogueStatus = "inactive"
)

func (s CatalogueStatus) Valid() bool {
	return s == CatalogueStatusActive || s == CatalogueStatusInactive
}

type BusType string

const (
	BusTypeStandard BusType = "standard"
	BusTypeVIP      BusType = "vip"
)

func (b BusType) Valid() bool {
	return b == BusTypeStandard || b == BusTypeVIP
}

// LayoutTemplate names a seat layout: seats left of the aisle, then right.
type LayoutTemplate string

const (
	Layout22 LayoutTemplate = "2-2"
	Layout21 LayoutTemplate = "2-1"
)

func (l LayoutTemplate) Valid() bool {
	return l == Layout22 || l == Layout21
}

type TripStatus string

const (
	TripStatusScheduled TripStatus = "scheduled"
	TripStatusDeparted  TripStatus = "departed"
	TripStatusCompleted TripStatus = "completed"
	TripStatusCancelled TripStatus = "cancelled"
)

func (s TripStatus) Valid() bool {
	switch s {
	case TripStatusScheduled, TripStatusDeparted, TripStatusCompleted, TripStatusCancelled:
		return true
	}
	return false
}
