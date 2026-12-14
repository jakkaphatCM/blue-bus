package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/objectstore"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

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
			e := *apperror.ErrBusImageLimit
			e.Fields = []apperror.FieldError{apperror.LimitReached("images", BusImageMax)}
			return nil, &e
		}
	}

	uploadID := id.New()
	p, err := u.d.Store.PresignPut(ctx, StagingKey(b.PublicID, uploadID), in.ContentType, in.Size, BusImageUploadTTL)
	if err != nil {
		return nil, keepAppError(storeErr(err))
	}
	return &BusImageUpload{UploadID: uploadID, URL: p.URL, Headers: p.Headers, ExpiresAt: now.Add(BusImageUploadTTL)}, nil
}

// busImageLookupErr maps a missing image of the bus to BUS_IMAGE_NOT_FOUND.
func busImageLookupErr(err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		return apperror.ErrBusImageNotFound
	}
	return err
}

// storeErr maps an unreachable store to STORAGE_UNAVAILABLE.
func storeErr(err error) error {
	if errors.Is(err, objectstore.ErrUnavailable) {
		return apperror.ErrStorageUnavailable
	}
	return err
}
