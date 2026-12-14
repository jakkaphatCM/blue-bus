//go:build integration

package usecase

import (
	"strings"
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/testsupport"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

// imgEnv is the bus env with the image deps wired on a FakeStore.
type imgEnv struct {
	*busEnv
	uc     CatalogueAdminUsecase
	images repository.BusImageRepository
	store  *testsupport.FakeStore
}

func newImgEnv(t *testing.T) *imgEnv {
	t.Helper()
	e := newBusEnv(t)
	images := repository.NewBusImageRepository(e.db)
	store := testsupport.NewFakeStore("http://img.test")
	uc := NewCatalogueAdminUsecase(CatalogueAdminDeps{
		Tx: e.db, Stations: repository.NewStationRepository(e.db), Routes: repository.NewRouteRepository(e.db),
		Buses: e.buses, Schedules: e.schedules, Trips: e.trips, Generator: e.uc,
		Images: images, Deletions: repository.NewObjectDeletionRepository(e.db), Store: store,
		Clock: e.bus.(*catalogueAdminUsecase).d.Clock,
	})
	return &imgEnv{busEnv: e, uc: uc, images: images, store: store}
}

// addImages inserts n images (positions 1..n) for the bus.
func (e *imgEnv) addImages(t *testing.T, bus *models.Bus, n int) []*models.BusImage {
	t.Helper()
	var out []*models.BusImage
	for i := 1; i <= n; i++ {
		img := &models.BusImage{
			PublicID: id.New(), BusID: bus.ID, Position: int16(i),
			ObjectKey: "bus-images/" + bus.PublicID + "/" + id.New() + ".png", ContentType: "image/png", SizeBytes: 100,
		}
		if err := e.images.Insert(t.Context(), img); err != nil {
			t.Fatalf("insert image: %v", err)
		}
		out = append(out, img)
	}
	return out
}

func wantField(t *testing.T, err error, code, field, fieldCode string) {
	t.Helper()
	ae := asAppError(t, err)
	if ae.Code != code || len(ae.Fields) != 1 || ae.Fields[0].Field != field || ae.Fields[0].Code != fieldCode {
		t.Fatalf("err = %v %+v, want %s %s/%s", err, ae.Fields, code, field, fieldCode)
	}
}

func okPresign(t *testing.T, e *imgEnv, bus *models.Bus, in BusImageUploadInput) {
	t.Helper()
	up, err := e.uc.PresignBusImage(t.Context(), bus.PublicID, in)
	if err != nil {
		t.Fatalf("presign: %v", err)
	}
	if up.UploadID == "" || !strings.Contains(up.URL, "staging/"+bus.PublicID+"/"+up.UploadID) {
		t.Fatalf("upload = %+v", up)
	}
	if want := ttNow.Add(BusImageUploadTTL); !up.ExpiresAt.Equal(want) {
		t.Fatalf("expiresAt = %v, want %v", up.ExpiresAt, want)
	}
}

func TestPresign_Validates(t *testing.T) {
	e := newImgEnv(t)
	bus := e.createBus(t, "30-0001", "2-2", 10)
	_, err := e.uc.PresignBusImage(t.Context(), bus.PublicID, BusImageUploadInput{ContentType: "image/gif", Size: 100})
	wantField(t, err, "VALIDATION_FAILED", "contentType", "UNSUPPORTED_TYPE")
	_, err = e.uc.PresignBusImage(t.Context(), bus.PublicID, BusImageUploadInput{ContentType: "image/png", Size: 5242881})
	wantField(t, err, "VALIDATION_FAILED", "size", "TOO_LARGE")
	_, err = e.uc.PresignBusImage(t.Context(), bus.PublicID, BusImageUploadInput{ContentType: "image/png", Size: 0})
	wantField(t, err, "VALIDATION_FAILED", "size", "INVALID_VALUE")
	okPresign(t, e, bus, BusImageUploadInput{ContentType: "image/webp", Size: 5242880})
}

func TestPresign_UnknownBus(t *testing.T) {
	e := newImgEnv(t)
	_, err := e.uc.PresignBusImage(t.Context(), id.New(), BusImageUploadInput{ContentType: "image/png", Size: 10})
	if ae := asAppError(t, err); ae.Code != "BUS_NOT_FOUND" {
		t.Fatalf("err = %v", err)
	}
}

func TestPresign_LimitReached(t *testing.T) {
	e := newImgEnv(t)
	bus := e.createBus(t, "30-0002", "2-2", 10)
	e.addImages(t, bus, 3)
	_, err := e.uc.PresignBusImage(t.Context(), bus.PublicID, BusImageUploadInput{ContentType: "image/png", Size: 10})
	wantField(t, err, "BUS_IMAGE_LIMIT", "images", "LIMIT_REACHED")
	if ae := asAppError(t, err); ae.Status != 409 {
		t.Fatalf("status = %d", ae.Status)
	}
}

func TestPresign_ReplaceAllowedAtLimit(t *testing.T) {
	e := newImgEnv(t)
	bus := e.createBus(t, "30-0003", "2-2", 10)
	imgs := e.addImages(t, bus, 3)
	okPresign(t, e, bus, BusImageUploadInput{ContentType: "image/jpeg", Size: 10, ReplaceImageID: &imgs[1].PublicID})
}

func TestPresign_ReplaceOtherBusImage(t *testing.T) {
	e := newImgEnv(t)
	a := e.createBus(t, "30-0004", "2-2", 10)
	b := e.createBus(t, "30-0005", "2-2", 10)
	other := e.addImages(t, b, 1)
	_, err := e.uc.PresignBusImage(t.Context(), a.PublicID, BusImageUploadInput{ContentType: "image/png", Size: 10, ReplaceImageID: &other[0].PublicID})
	if ae := asAppError(t, err); ae.Code != "BUS_IMAGE_NOT_FOUND" || ae.Status != 404 {
		t.Fatalf("err = %v", err)
	}
	missing := id.New()
	_, err = e.uc.PresignBusImage(t.Context(), a.PublicID, BusImageUploadInput{ContentType: "image/png", Size: 10, ReplaceImageID: &missing})
	if ae := asAppError(t, err); ae.Code != "BUS_IMAGE_NOT_FOUND" {
		t.Fatalf("err = %v", err)
	}
}

func TestPresign_StoreDown(t *testing.T) {
	e := newImgEnv(t)
	bus := e.createBus(t, "30-0006", "2-2", 10)
	e.store.FailAll = true
	okPresign(t, e, bus, BusImageUploadInput{ContentType: "image/png", Size: 10})
}
