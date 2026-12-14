package usecase

import (
	"context"
	"errors"
	"time"

	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/objectstore"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

// Bus image writes (attach, replace, delete) lock the buses row FOR UPDATE
// alone (FindByPublicIDForUpdate), read now after it, and then touch only
// bus_images and object_deletions. No store call is made while that
// transaction is open: every store call (Head, ReadHead, Copy, the staging
// Delete) runs before InTx or after it returns. A copy is guarded before it
// is made (an object_deletions row due at now + BusImageGuardDelay, its own
// statement) and the guard is cancelled in the transaction that links the
// copy, so a public object is always either linked or guarded, whatever the
// commit outcome. Only the attach whose Guard inserted the row may Copy: an
// existing row means another attach owns the key or it is queued for
// deletion, and that attach is refused before it touches the public object.

// BusImageUploadInput declares the file the browser is about to upload.
// ReplaceImageID names one of the bus's images the upload will replace.
type BusImageUploadInput struct {
	ContentType    string
	Size           int64
	ReplaceImageID *string
}

// BusImageUpload is a signed upload: the browser PUTs the file to URL with
// Headers unchanged, then attaches UploadID.
type BusImageUpload struct {
	UploadID  string
	URL       string
	Headers   map[string]string
	ExpiresAt time.Time
}

// PresignBusImage validates the declared type and size, then signs a PUT to
// the upload's staging key. It takes no lock: it reads the bus, counts its
// images and finds the replace target, and the attach re-checks everything
// under the bus lock. Signing is local, so a store outage does not fail it.
func (u *catalogueAdminUsecase) PresignBusImage(ctx context.Context, busPublicID string, in BusImageUploadInput) (*BusImageUpload, error) {
	var fields []apperror.FieldError
	if _, ok := BusImageExt(in.ContentType); !ok {
		fields = append(fields, apperror.UnsupportedType("contentType"))
	}
	switch {
	case in.Size <= 0:
		fields = append(fields, apperror.InvalidValue("size"))
	case in.Size > BusImageMaxBytes:
		fields = append(fields, apperror.TooLarge("size", BusImageMaxBytes))
	}
	if len(fields) > 0 {
		return nil, apperror.Validation(fields...)
	}
	now := u.d.Clock()

	b, err := u.d.Buses.FindByPublicID(ctx, busPublicID)
	if err != nil {
		return nil, keepAppError(busLookupErr(err))
	}
	if in.ReplaceImageID != nil {
		if _, err := u.d.Images.FindForBus(ctx, b.ID, *in.ReplaceImageID); err != nil {
			return nil, keepAppError(busImageLookupErr(err))
		}
	} else {
		n, err := u.d.Images.Count(ctx, b.ID)
		if err != nil {
			return nil, keepAppError(err)
		}
		if n >= BusImageMax {
			return nil, busImageLimitErr()
		}
	}

	uploadID := id.New()
	p, err := u.d.Store.PresignPut(ctx, StagingKey(b.PublicID, uploadID), in.ContentType, in.Size, BusImageUploadTTL)
	if err != nil {
		return nil, keepAppError(storeErr(err))
	}
	return &BusImageUpload{UploadID: uploadID, URL: p.URL, Headers: p.Headers, ExpiresAt: now.Add(BusImageUploadTTL)}, nil
}

// BusImageAttachInput names a finished upload. ReplaceImageID names one of
// the bus's images to replace in place; nil adds a new slot.
type BusImageAttachInput struct {
	UploadID       string
	ReplaceImageID *string
}

// stagedImage is an upload verified and copied to its public key, guarded but
// not yet linked.
type stagedImage struct {
	staging, key, contentType string
	size                      int64
}

// AttachBusImage verifies the upload and copies it to its public key with no
// lock held, then links it under the bus lock (see the file comment).
func (u *catalogueAdminUsecase) AttachBusImage(ctx context.Context, busPublicID string, in BusImageAttachInput) (*AdminBusDetail, error) {
	staged, err := u.stageBusImage(ctx, busPublicID, in.UploadID)
	if err != nil {
		return nil, keepAppError(err)
	}
	if err := u.linkBusImage(ctx, busPublicID, staged, in.ReplaceImageID); err != nil {
		var ae *apperror.AppError
		if errors.As(err, &ae) && ae.Code != apperror.ErrBusImageUploadNotFound.Code {
			// Refused (limit, replace target gone, bus gone): the copy is
			// not linked, so let the worker delete it now. The upload-taken
			// case leaves the guard alone: the key belongs to a linked image.
			if derr := u.d.Deletions.DueNow(ctx, staged.key, u.d.Clock()); derr != nil {
				u.d.Log.Warn("bus image: mark refused copy due", zap.String("key", staged.key), zap.Error(derr))
			}
		}
		// Any other error (the commit outcome may be unknown) keeps the guard,
		// which deletes the copy later unless the link committed.
		return nil, keepAppError(err)
	}
	if err := u.d.Store.Delete(ctx, staged.staging); err != nil {
		u.d.Log.Warn("bus image: delete staging object", zap.String("key", staged.staging), zap.Error(err))
	}
	return u.GetBus(ctx, busPublicID)
}

// stageBusImage runs the attach steps before the bus lock: it checks the
// staging object's size, stored type and sniffed bytes, writes the guard row,
// then copies the object to its public key. It takes no lock.
func (u *catalogueAdminUsecase) stageBusImage(ctx context.Context, busPublicID, uploadID string) (stagedImage, error) {
	b, err := u.d.Buses.FindByPublicID(ctx, busPublicID)
	if err != nil {
		return stagedImage{}, busLookupErr(err)
	}
	if !id.Valid(uploadID) { // the key is built from it: never let a client shape it
		return stagedImage{}, apperror.ErrBusImageUploadNotFound
	}
	staging := StagingKey(b.PublicID, uploadID)
	info, err := u.d.Store.Head(ctx, staging)
	if err != nil {
		return stagedImage{}, u.uploadErr(ctx, staging, err)
	}
	ext, ok := BusImageExt(info.ContentType)
	if !ok || info.Size < 1 || info.Size > BusImageMaxBytes {
		return stagedImage{}, u.rejectUpload(ctx, staging)
	}
	// ReadHead and Copy are pinned to the ETag Head saw: the presigned PUT
	// stays usable for its TTL, so the bytes could be swapped after the
	// checks, and those unchecked bytes must never be published.
	head, err := u.d.Store.ReadHead(ctx, staging, BusImageSniffBytes, info.ETag)
	if err != nil {
		return stagedImage{}, u.uploadErr(ctx, staging, err)
	}
	if sniffed, ok := SniffImage(head); !ok || sniffed != info.ContentType {
		return stagedImage{}, u.rejectUpload(ctx, staging)
	}

	key := PublicImageKey(b.PublicID, uploadID, ext)
	// Early refusal only (no lock): an upload already linked must not get a
	// fresh guard or have its live object overwritten by Copy. The check under
	// the bus lock stays authoritative.
	linked, err := u.d.Images.ExistsByKey(ctx, key)
	if err != nil {
		return stagedImage{}, err
	}
	if linked {
		return stagedImage{}, apperror.ErrBusImageUploadNotFound
	}
	// A row that already exists owns the key: another attach of this upload
	// is in flight, or the upload is settled (queued for deletion). Copying
	// now could race the worker's delete, so refuse before Copy. The time is
	// truncated to the column's microseconds so CancelGuard can match it.
	guardAt := u.d.Clock().Add(BusImageGuardDelay).Truncate(time.Microsecond)
	inserted, err := u.d.Deletions.Guard(ctx, key, guardAt)
	if err != nil {
		return stagedImage{}, err
	}
	if !inserted {
		return stagedImage{}, apperror.ErrBusImageUploadNotFound
	}
	// Re-check after the Guard: an attach of the same upload may have linked
	// the key and cancelled its guard after the check above, so this Guard
	// inserted on a live key. Copy would overwrite the linked object, so
	// refuse and drop the guard just written (the key is linked: it must not
	// stay queued). CancelGuard keeps the row if a delete of that image has
	// merged into it since.
	linked, err = u.d.Images.ExistsByKey(ctx, key)
	if err != nil {
		return stagedImage{}, err
	}
	if linked {
		if err := u.d.Deletions.CancelGuard(ctx, key, guardAt); err != nil {
			u.d.Log.Warn("bus image: cancel guard on a linked key", zap.String("key", key), zap.Error(err))
		}
		return stagedImage{}, apperror.ErrBusImageUploadNotFound
	}
	if err := u.d.Store.Copy(ctx, staging, key, info.ETag, BusImageMeta(info.ContentType)); err != nil {
		return stagedImage{}, u.uploadErr(ctx, staging, err) // the guard deletes a partial copy
	}
	return stagedImage{staging: staging, key: key, contentType: info.ContentType, size: info.Size}, nil
}

// linkBusImage links a staged copy under the bus lock and cancels its guard
// in the same transaction.
func (u *catalogueAdminUsecase) linkBusImage(ctx context.Context, busPublicID string, s stagedImage, replaceID *string) error {
	return u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		b, err := u.d.Buses.FindByPublicIDForUpdate(ctx, busPublicID)
		if err != nil {
			return busLookupErr(err)
		}
		now := u.d.Clock() // after the bus lock: a wait must not judge a stale instant
		taken, err := u.d.Images.ExistsByKey(ctx, s.key)
		if err != nil {
			return err
		}
		if taken { // a repeated or racing attach of the same upload
			return apperror.ErrBusImageUploadNotFound
		}
		if replaceID != nil {
			img, err := u.d.Images.FindForBus(ctx, b.ID, *replaceID)
			if err != nil {
				return busImageLookupErr(err)
			}
			oldKey := img.ObjectKey
			img.ObjectKey, img.ContentType, img.SizeBytes = s.key, s.contentType, int(s.size)
			if err := u.d.Images.ReplaceObject(ctx, img); err != nil {
				return imageKeyErr(busImageLookupErr(err))
			}
			if err := u.d.Deletions.Enqueue(ctx, []string{oldKey}, now); err != nil {
				return err
			}
		} else {
			// Under the bus lock the count is final; positions stay compact,
			// so the next slot is count + 1 (the (bus_id, position) constraint
			// is deferred and would only fire at commit).
			n, err := u.d.Images.Count(ctx, b.ID)
			if err != nil {
				return err
			}
			if n >= BusImageMax {
				return busImageLimitErr()
			}
			img := &models.BusImage{
				BusID: b.ID, Position: int16(n + 1), ObjectKey: s.key, ContentType: s.contentType, SizeBytes: int(s.size),
			}
			if err := u.d.Images.Insert(ctx, img); err != nil {
				return imageKeyErr(err)
			}
		}
		return u.d.Deletions.Cancel(ctx, s.key)
	})
}

// DeleteBusImage deletes the row, compacts the later positions and queues the
// object, all under the bus lock; the worker deletes the object later.
func (u *catalogueAdminUsecase) DeleteBusImage(ctx context.Context, busPublicID, imagePublicID string) (*AdminBusDetail, error) {
	err := u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		b, err := u.d.Buses.FindByPublicIDForUpdate(ctx, busPublicID)
		if err != nil {
			return busLookupErr(err)
		}
		now := u.d.Clock() // after the bus lock
		img, err := u.d.Images.FindForBus(ctx, b.ID, imagePublicID)
		if err != nil {
			return busImageLookupErr(err)
		}
		if err := u.d.Images.DeleteAndCompact(ctx, img); err != nil {
			return busImageLookupErr(err)
		}
		return u.d.Deletions.Enqueue(ctx, []string{img.ObjectKey}, now)
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return u.GetBus(ctx, busPublicID)
}

// rejectUpload deletes a staging object that is not an accepted image (best
// effort) and returns BUS_IMAGE_INVALID.
func (u *catalogueAdminUsecase) rejectUpload(ctx context.Context, staging string) error {
	if err := u.d.Store.Delete(ctx, staging); err != nil {
		u.d.Log.Warn("bus image: delete rejected upload", zap.String("key", staging), zap.Error(err))
	}
	e := *apperror.ErrBusImageInvalid
	e.Fields = []apperror.FieldError{apperror.ContentMismatch("file")}
	return &e
}

func busImageLimitErr() error {
	e := *apperror.ErrBusImageLimit
	e.Fields = []apperror.FieldError{apperror.LimitReached("images", BusImageMax)}
	return &e
}

// uploadErr maps a missing staging object to BUS_IMAGE_UPLOAD_NOT_FOUND and
// an unreachable store to STORAGE_UNAVAILABLE. A staging object changed
// since Head (ErrChanged) is BUS_IMAGE_UPLOAD_NOT_FOUND too, and it is
// deleted (best effort): its bytes were never checked.
func (u *catalogueAdminUsecase) uploadErr(ctx context.Context, staging string, err error) error {
	if errors.Is(err, objectstore.ErrChanged) {
		if derr := u.d.Store.Delete(ctx, staging); derr != nil {
			u.d.Log.Warn("bus image: delete changed upload", zap.String("key", staging), zap.Error(derr))
		}
		return apperror.ErrBusImageUploadNotFound
	}
	if errors.Is(err, objectstore.ErrNotFound) {
		return apperror.ErrBusImageUploadNotFound
	}
	return storeErr(err)
}

// imageKeyErr maps a key already linked (a racing attach of the same upload)
// to BUS_IMAGE_UPLOAD_NOT_FOUND.
func imageKeyErr(err error) error {
	if errors.Is(err, repository.ErrImageKeyTaken) {
		return apperror.ErrBusImageUploadNotFound
	}
	return err
}

// busImageLookupErr maps a missing image of the bus to BUS_IMAGE_NOT_FOUND.
func busImageLookupErr(err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		return apperror.ErrBusImageNotFound
	}
	return err
}

// storeErr maps an unreachable store to STORAGE_UNAVAILABLE, keeping the
// cause in Err for the log (the response carries only the code).
func storeErr(err error) error {
	if errors.Is(err, objectstore.ErrUnavailable) {
		e := *apperror.ErrStorageUnavailable
		e.Err = err
		return &e
	}
	return err
}
