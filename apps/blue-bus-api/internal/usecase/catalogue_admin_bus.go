package usecase

import (
	"context"
	"errors"
	"time"

	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/seatlayout"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

// Bus writes lock the buses row FOR UPDATE first and hold no other lock
// before it; now is read after that lock. Every path that puts a trip on a
// bus takes the bus FOR KEY SHARE first, so the counts read under the lock
// are final. A layout change or delete is refused by its rule before any
// DELETE is issued: relying on the foreign keys would make this FOR UPDATE
// holder wait on trip_seats rows a seat hold has locked. The FK errors are
// only a backstop.

func (u *catalogueAdminUsecase) GetBus(ctx context.Context, publicID string) (*AdminBusDetail, error) {
	now := u.d.Clock()
	var out *AdminBusDetail
	err := u.d.Tx.InReadSnapshot(ctx, func(ctx context.Context) error {
		b, err := u.d.Buses.FindByPublicID(ctx, publicID)
		if err != nil {
			return busLookupErr(err)
		}
		out, err = u.busDetail(ctx, *b, now)
		return err
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return out, nil
}

// CreateBus inserts an active bus with the seats of its layout. It takes no
// lock: nothing refers to the new row yet.
func (u *catalogueAdminUsecase) CreateBus(ctx context.Context, in BusInput) (*AdminBusDetail, error) {
	in, err := validateBusInput(in)
	if err != nil {
		return nil, err
	}
	layout := enums.LayoutTemplate(in.Layout)
	seats, err := seatlayout.Generate(layout, in.RowCount)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	var out *AdminBusDetail
	err = u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		b := &models.Bus{
			PublicID: id.New(), PlateNumber: in.Plate, BusType: enums.BusType(in.Type),
			LayoutTemplate: layout, RowCount: in.RowCount, Status: enums.CatalogueStatusActive,
		}
		if err := u.d.Buses.CreateWithSeats(ctx, b, seats); err != nil {
			return busWriteErr(err)
		}
		out, err = u.busDetail(ctx, *b, u.d.Clock())
		return err
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return out, nil
}

// UpdateBus applies the patch under the bus lock. A layout change (layout or
// rowCount differing from the stored row) is refused once any trip used the
// bus (BusLayoutBlock); plate and type may always change.
func (u *catalogueAdminUsecase) UpdateBus(ctx context.Context, publicID string, p BusPatch) (*AdminBusDetail, error) {
	p, err := validateBusPatch(p)
	if err != nil {
		return nil, err
	}
	var out *AdminBusDetail
	err = u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		b, err := u.d.Buses.FindByPublicIDForUpdate(ctx, publicID)
		if err != nil {
			return busLookupErr(err)
		}
		now := u.d.Clock() // after the bus lock: a wait must not judge a stale instant
		layout, rows := b.LayoutTemplate, b.RowCount
		if p.Layout != nil {
			layout = enums.LayoutTemplate(*p.Layout)
		}
		if p.RowCount != nil {
			rows = *p.RowCount
		}
		layoutChange := layout != b.LayoutTemplate || rows != b.RowCount
		if layoutChange {
			usage, err := u.d.Buses.Usage(ctx, b.ID, now)
			if err != nil {
				return err
			}
			if reason, blocked := BusLayoutBlock(usage.AllTrips); blocked {
				return catalogueRefusal(apperror.ErrBusLayoutLocked, "bus", reason)
			}
		}
		plate, typ := b.PlateNumber, b.BusType
		if p.Plate != nil {
			plate = *p.Plate
		}
		if p.Type != nil {
			typ = enums.BusType(*p.Type)
		}
		show := b.ShowImages
		if p.ShowImages != nil {
			show = *p.ShowImages
		}
		if plate != b.PlateNumber || typ != b.BusType || show != b.ShowImages {
			b.PlateNumber, b.BusType, b.ShowImages = plate, typ, show
			if err := u.d.Buses.UpdateInfo(ctx, b); err != nil {
				return busWriteErr(err)
			}
		}
		if layoutChange {
			seats, err := seatlayout.Generate(layout, rows)
			if err != nil {
				return apperror.Internal(err)
			}
			b.LayoutTemplate, b.RowCount = layout, rows
			switch err := u.d.Buses.ReplaceSeats(ctx, b, seats); {
			case errors.Is(err, repository.ErrReferenced):
				return catalogueRefusal(apperror.ErrBusLayoutLocked, "bus", enums.HasTrips)
			case err != nil:
				return err
			}
		}
		out, err = u.busDetail(ctx, *b, now)
		return err
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return out, nil
}

// SetBusActive writes the status under the bus lock; deactivation is never
// refused (the bus's slots and trips stay; generation then leaves
// bus_inactive gaps). An activation that changed the status generates every
// active slot of the bus after the commit; a generation failure is logged,
// not returned.
func (u *catalogueAdminUsecase) SetBusActive(ctx context.Context, publicID string, active bool) (*AdminBusDetail, error) {
	want := enums.CatalogueStatusInactive
	if active {
		want = enums.CatalogueStatusActive
	}
	var out *AdminBusDetail
	var slots []uint
	err := u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		b, err := u.d.Buses.FindByPublicIDForUpdate(ctx, publicID)
		if err != nil {
			return busLookupErr(err)
		}
		now := u.d.Clock() // after the bus lock: a wait must not judge a stale instant
		if b.Status != want {
			if err := u.d.Buses.SetStatus(ctx, b.ID, want); err != nil {
				return err
			}
			b.Status = want
			if active {
				list, err := u.d.Schedules.ListActiveByBus(ctx, b.ID)
				if err != nil {
					return err
				}
				for _, s := range list {
					slots = append(slots, s.ID)
				}
			}
		}
		out, err = u.busDetail(ctx, *b, now)
		return err
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	// Generation runs after the commit, so a client that disconnects now must
	// not cancel it: the status already changed.
	if len(slots) > 0 && u.generateSlots(context.WithoutCancel(ctx), slots) > 0 {
		// The detail read in the transaction predates the new trips.
		if fresh, err := u.GetBus(ctx, publicID); err == nil {
			out = fresh
		}
	}
	return out, nil
}

// generateSlots runs generation for each slot (outside any transaction) and
// returns how many trips it created. Failures are logged and skipped.
func (u *catalogueAdminUsecase) generateSlots(ctx context.Context, slots []uint) int {
	created := 0
	for _, sid := range slots {
		res, err := u.d.Generator.GenerateSchedule(ctx, sid, u.d.Clock(), repository.ScheduleHorizonDays)
		if err != nil {
			u.d.Log.Error("generate trips after bus activation", zap.Uint("scheduleId", sid), zap.Error(err))
			continue
		}
		created += res.Created
	}
	return created
}

// DeleteBus removes an unused bus (its seats cascade) under the bus lock;
// BusDeleteBlock refuses any trip or slot first.
func (u *catalogueAdminUsecase) DeleteBus(ctx context.Context, publicID string) error {
	err := u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		b, err := u.d.Buses.FindByPublicIDForUpdate(ctx, publicID)
		if err != nil {
			return busLookupErr(err)
		}
		now := u.d.Clock() // after the bus lock: a wait must not judge a stale instant
		usage, err := u.d.Buses.Usage(ctx, b.ID, now)
		if err != nil {
			return err
		}
		if reason, blocked := BusDeleteBlock(usage.AllTrips, usage.AllSchedules); blocked {
			return catalogueRefusal(apperror.ErrBusNotDeletable, "bus", reason)
		}
		// The image rows cascade with the bus; their objects go to the
		// deletion queue in this transaction, so they are queued only if the
		// bus is really deleted.
		keys, err := u.d.Images.KeysByBus(ctx, b.ID)
		if err != nil {
			return err
		}
		if err := u.d.Deletions.Enqueue(ctx, keys, now); err != nil {
			return err
		}
		switch err := u.d.Buses.Delete(ctx, b.ID); {
		case errors.Is(err, repository.ErrReferenced):
			// Backstop only: under the bus FOR UPDATE every insert of a trip
			// or slot waits (it locks the bus KEY SHARE or NO KEY UPDATE, and
			// the FK check takes KEY SHARE anyway), so the counts above are
			// final and this cannot happen in practice. The failed
			// DELETE aborts the transaction, so the usage cannot be re-read
			// to pick the reason; has_trips is the first rule.
			return catalogueRefusal(apperror.ErrBusNotDeletable, "bus", enums.HasTrips)
		case err != nil:
			return busLookupErr(err)
		}
		return nil
	})
	return keepAppErrorNil(err)
}

// busDetail reads the bus's seats and usage and judges a layout change and
// delete.
func (u *catalogueAdminUsecase) busDetail(ctx context.Context, b models.Bus, now time.Time) (*AdminBusDetail, error) {
	usage, err := u.d.Buses.Usage(ctx, b.ID, now)
	if err != nil {
		return nil, err
	}
	rows, err := u.d.Buses.Seats(ctx, b.ID)
	if err != nil {
		return nil, err
	}
	seats := make([]BusSeatView, len(rows))
	for i, s := range rows {
		seats[i] = BusSeatView{SeatNo: s.SeatNo, Row: s.RowNo, Col: s.ColNo}
	}
	scheds := make([]BusDetailSchedule, len(usage.ActiveSchedules))
	for i, s := range usage.ActiveSchedules {
		origin, dest := routeEnds(s.RouteEndsRow)
		scheds[i] = BusDetailSchedule{
			PublicID: s.PublicID, DepartureTime: s.DepartureTime, Weekdays: s.Weekdays, Origin: origin, Destination: dest,
		}
	}
	ids := make([]uint, len(usage.UpcomingTrips))
	for i, t := range usage.UpcomingTrips {
		ids[i] = t.TripID
	}
	act, err := u.d.Trips.Activity(ctx, ids, now)
	if err != nil {
		return nil, err
	}
	trips := make([]BusDetailTrip, len(usage.UpcomingTrips))
	for i, t := range usage.UpcomingTrips {
		origin, dest := routeEnds(t.RouteEndsRow)
		trips[i] = BusDetailTrip{
			PublicID: t.PublicID, DepartureAt: t.DepartureAt, Origin: origin, Destination: dest,
			Booked: t.Booked, Movable: busMovable(t, act[t.TripID]),
		}
	}
	layout := BusLayoutVerdict{Allowed: true, TripCount: usage.AllTrips}
	if reason, blocked := BusLayoutBlock(usage.AllTrips); blocked {
		layout.Allowed, layout.Reason = false, &reason
	}
	del := BusDeleteVerdict{Allowed: true, TripCount: usage.AllTrips, ScheduleCount: usage.AllSchedules}
	if reason, blocked := BusDeleteBlock(usage.AllTrips, usage.AllSchedules); blocked {
		del.Allowed, del.Reason = false, &reason
	}
	imgRows, err := u.d.Images.ListByBus(ctx, b.ID)
	if err != nil {
		return nil, err
	}
	images := make([]BusImageView, len(imgRows))
	for i, img := range imgRows {
		images[i] = BusImageView{PublicID: img.PublicID, URL: u.d.Store.PublicURL(img.ObjectKey), Position: int(img.Position)}
	}
	return &AdminBusDetail{
		PublicID: b.PublicID, Plate: b.PlateNumber, Type: b.BusType, Layout: b.LayoutTemplate,
		RowCount: b.RowCount, Capacity: b.Capacity, Status: b.Status, ShowImages: b.ShowImages,
		Seats: seats, ActiveSchedules: scheds, UpcomingTrips: trips,
		LayoutVerdict: layout, Delete: del, Images: images,
	}, nil
}

// busMovable reports whether trip edit would accept moving the trip to
// another bus: it edits only a scheduled trip, and EditLocksFor locks the bus
// on live business (a live hold included) or any booking row.
func busMovable(t repository.BusUpcomingTripRow, a repository.TripActivity) bool {
	return t.Status == enums.TripStatusScheduled && !EditLocksFor(a.Live, t.BookingRows > 0).Bus
}

// routeEnds builds the standard station refs of a route's two ends.
func routeEnds(r repository.RouteEndsRow) (origin, destination StationRef) {
	return StationRef{
			PublicID: r.OriginPublicID, NameTH: r.OriginNameTH, NameEN: r.OriginNameEN,
			Province: r.OriginProvince, Address: r.OriginAddress,
		}, StationRef{
			PublicID: r.DestinationPublicID, NameTH: r.DestinationNameTH, NameEN: r.DestinationNameEN,
			Province: r.DestinationProvince, Address: r.DestinationAddress,
		}
}

func busLookupErr(err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		return apperror.ErrBusNotFound
	}
	return err
}

// busWriteErr maps a taken plate to BUS_PLATE_TAKEN on plate.
func busWriteErr(err error) error {
	if !errors.Is(err, repository.ErrPlateTaken) {
		return err
	}
	e := *apperror.ErrBusPlateTaken
	e.Fields = []apperror.FieldError{apperror.PlateTaken("plate")}
	return &e
}
