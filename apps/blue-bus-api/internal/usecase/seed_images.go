package usecase

import (
	"bytes"
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/seed"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/seed/busimages"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

// seedImageBuses is how many VIP buses (the first by fixture order, so
// 11-1101..11-1103) get demo images.
const seedImageBuses = 3

// seedBusImages attaches the demo illustrations to the first VIP buses that
// have no image yet. It runs after the catalogue transaction and trip
// generation, and never fails the seed: a storage or database error logs a
// warning and ends the step. Every store call is made before the bus lock
// (no store call under it); a bus found to have images under the lock has its
// just-uploaded objects queued for deletion.
func (u *seedUsecase) seedBusImages(ctx context.Context, now time.Time, res *SeedResult) {
	fixtures, err := busimages.All()
	if err != nil {
		u.log.Warn("seed: bus images unavailable", zap.Error(err))
		return
	}
	var plates []string
	for _, b := range seed.Buses {
		if b.Type == enums.BusTypeVIP && len(plates) < seedImageBuses {
			plates = append(plates, NormalizePlate(b.Plate))
		}
	}
	for _, plate := range plates {
		bus, err := u.buses.FindByPlate(ctx, plate)
		if err != nil {
			u.log.Warn("seed: bus images skipped, bus not found", zap.String("plate", plate), zap.Error(err))
			return
		}
		if n, err := u.images.Count(ctx, bus.ID); err != nil {
			u.log.Warn("seed: bus images skipped", zap.Error(err))
			return
		} else if n > 0 {
			continue
		}
		keys := make([]string, 0, len(fixtures))
		for _, f := range fixtures {
			ext, _ := BusImageExt(f.ContentType)
			key := PublicImageKey(bus.PublicID, id.New(), ext)
			if err := u.store.Put(ctx, key, bytes.NewReader(f.Body), int64(len(f.Body)), BusImageMeta(f.ContentType)); err != nil {
				u.log.Warn("seed: bus images skipped, storage unavailable", zap.Error(err))
				u.queueSeedKeys(ctx, keys, now)
				return
			}
			keys = append(keys, key)
		}
		added := 0
		err = u.tx.InTx(ctx, func(ctx context.Context) error {
			added = 0
			b, err := u.buses.FindByPublicIDForUpdate(ctx, bus.PublicID)
			if err != nil {
				return err
			}
			n, err := u.images.Count(ctx, b.ID)
			if err != nil || n > 0 {
				return err // n > 0: someone attached meanwhile; keys are queued below
			}
			for i, f := range fixtures {
				img := &models.BusImage{BusID: b.ID, Position: int16(i + 1), ObjectKey: keys[i],
					ContentType: f.ContentType, SizeBytes: len(f.Body)}
				if err := u.images.Insert(ctx, img); err != nil {
					return err
				}
				added++
			}
			// The demo shows the images: switch on in the same transaction.
			b.ShowImages = true
			return u.buses.UpdateInfo(ctx, b)
		})
		if err != nil || added == 0 {
			if err != nil {
				u.log.Warn("seed: bus images skipped", zap.String("plate", plate), zap.Error(err))
			}
			u.queueSeedKeys(ctx, keys, now)
			if err != nil {
				return
			}
			continue
		}
		res.BusImagesAdded += added
	}
}

// queueSeedKeys queues uploaded-but-unlinked objects for the deletion worker.
func (u *seedUsecase) queueSeedKeys(ctx context.Context, keys []string, now time.Time) {
	if len(keys) == 0 {
		return
	}
	if err := u.deletions.Enqueue(ctx, keys, now); err != nil {
		u.log.Warn("seed: could not queue unlinked images", zap.Error(err))
	}
}
