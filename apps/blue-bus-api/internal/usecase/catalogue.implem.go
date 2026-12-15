package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/seatlayout"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

const searchDateLayout = "2006-01-02"

func (u *catalogueUsecase) ListStations(ctx context.Context) ([]StationView, error) {
	stations, err := u.stations.ListActive(ctx)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	out := make([]StationView, len(stations))
	for i, s := range stations {
		out[i] = StationView{PublicID: s.PublicID, NameTH: s.NameTH, NameEN: s.NameEN, Province: s.Province}
	}
	return out, nil
}

func (u *catalogueUsecase) SearchTrips(ctx context.Context, in SearchTripsInput) ([]TripSummary, error) {
	now := u.now()
	from, to, date := strings.TrimSpace(in.From), strings.TrimSpace(in.To), strings.TrimSpace(in.Date)
	var fields []apperror.FieldError

	originID, fe, err := u.activeStation(ctx, "from", from)
	if err != nil {
		return nil, err
	}
	fields = append(fields, fe...)

	var destinationID uint
	switch {
	case to == "":
		fields = append(fields, apperror.Required("to"))
	case to == from:
		fields = append(fields, apperror.SameAsOrigin("to"))
	default:
		destinationID, fe, err = u.activeStation(ctx, "to", to)
		if err != nil {
			return nil, err
		}
		fields = append(fields, fe...)
	}

	var day time.Time
	switch d, perr := time.ParseInLocation(searchDateLayout, date, clock.Bangkok); {
	case date == "":
		fields = append(fields, apperror.Required("date"))
	case perr != nil:
		fields = append(fields, apperror.InvalidValue("date"))
	case clock.DayNumber(d) < clock.DayNumber(now):
		fields = append(fields, apperror.DateInPast("date"))
	default:
		day = d
	}

	if len(fields) > 0 {
		return nil, apperror.Validation(fields...)
	}

	rows, err := u.trips.SearchBookable(ctx, repository.TripSearch{
		OriginID: originID, DestinationID: destinationID,
		From: day, To: day.AddDate(0, 0, 1),
	}, now)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	out := make([]TripSummary, len(rows))
	for i := range rows {
		out[i] = tripSummary(&rows[i])
	}
	return out, nil
}

// activeStation resolves a station public ID for field. A blank or unknown
// or inactive station is reported as a field error; err is a lookup failure.
func (u *catalogueUsecase) activeStation(ctx context.Context, field, publicID string) (uint, []apperror.FieldError, error) {
	if publicID == "" {
		return 0, []apperror.FieldError{apperror.Required(field)}, nil
	}
	s, err := u.stations.FindActiveByPublicID(ctx, publicID)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return 0, []apperror.FieldError{apperror.StationNotFound(field)}, nil
	case err != nil:
		return 0, nil, apperror.Internal(err)
	}
	return s.ID, nil, nil
}

func (u *catalogueUsecase) SeatMap(ctx context.Context, tripPublicID string) (*SeatMapView, error) {
	now := u.now()
	row, err := u.trips.FindSummaryByPublicID(ctx, tripPublicID, now)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return nil, apperror.ErrTripNotFound
	case err != nil:
		return nil, apperror.Internal(err)
	}
	tmpl, ok := seatlayout.Lookup(row.Layout)
	if !ok {
		return nil, apperror.Internal(fmt.Errorf("trip %s: unknown layout %q", row.PublicID, row.Layout))
	}
	bookable, err := u.trips.IsBookable(ctx, row.TripID, now)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	seats, err := u.seats.SeatMap(ctx, row.TripID, now)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	// Only the DB is read here; store.PublicURL is a pure string join, so a
	// storage outage cannot touch the seat map.
	// The switch comes with the trip summary row; while off, the image query
	// is skipped and busImages is [].
	var imgRows []models.BusImage
	if row.ShowImages {
		imgRows, err = u.images.ListByBus(ctx, row.BusID)
		if err != nil {
			return nil, apperror.Internal(err)
		}
	}
	images := make([]BusImageView, len(imgRows))
	for i, img := range imgRows {
		images[i] = BusImageView{PublicID: img.PublicID, URL: u.store.PublicURL(img.ObjectKey), Position: int(img.Position)}
	}

	trip := tripSummary(row)
	// Count from the seats returned so the summary and the map agree even if
	// a seat changed between the two reads.
	trip.SeatsLeft = 0
	for _, s := range seats {
		if s.State == enums.SeatStateAvailable {
			trip.SeatsLeft++
		}
	}
	return &SeatMapView{
		Trip:          trip,
		Bookable:      bookable,
		Layout:        row.Layout,
		Rows:          row.RowCount,
		AisleAfterCol: tmpl.Left - 1,
		Seats:         seats,
		ServerTime:    now,
		BusImages:     images,
	}, nil
}

func tripSummary(r *repository.TripSummaryRow) TripSummary {
	return TripSummary{
		PublicID:    r.PublicID,
		DepartureAt: r.DepartureAt,
		ArrivalAt:   r.ArrivalAt,
		Price:       r.Price,
		BusType:     r.BusType,
		Layout:      r.Layout,
		Origin:      StationRef{PublicID: r.OriginPublicID, NameTH: r.OriginNameTH, NameEN: r.OriginNameEN, Province: r.OriginProvince, Address: r.OriginAddress},
		Destination: StationRef{PublicID: r.DestinationPublicID, NameTH: r.DestinationNameTH, NameEN: r.DestinationNameEN, Province: r.DestinationProvince, Address: r.DestinationAddress},
		SeatsLeft:   r.SeatsLeft,
		Capacity:    r.Capacity,
	}
}
