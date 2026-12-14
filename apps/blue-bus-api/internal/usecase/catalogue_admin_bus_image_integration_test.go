//go:build integration

package usecase

import (
	"bytes"
	"context"
	"io"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/objectstore"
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

func newImgEnv(t *testing.T) *imgEnv { return newImgEnvWith(t, nil) }

// newImgEnvWith lets wrap replace deps (recording wrappers) before the
// usecase is built.
func newImgEnvWith(t *testing.T, wrap func(*CatalogueAdminDeps)) *imgEnv {
	t.Helper()
	e := newBusEnv(t)
	images := repository.NewBusImageRepository(e.db)
	store := testsupport.NewFakeStore("http://img.test")
	d := CatalogueAdminDeps{
		Tx: e.db, Stations: repository.NewStationRepository(e.db), Routes: repository.NewRouteRepository(e.db),
		Buses: e.buses, Schedules: e.schedules, Trips: e.trips, Generator: e.uc,
		Images: images, Deletions: repository.NewObjectDeletionRepository(e.db), Store: store,
		Clock: e.bus.(*catalogueAdminUsecase).d.Clock,
	}
	if wrap != nil {
		wrap(&d)
	}
	return &imgEnv{busEnv: e, uc: NewCatalogueAdminUsecase(d), images: images, store: store}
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

// --- attach, replace, delete ---------------------------------------------

// imgBody is n bytes starting with head (a type signature), zero padded.
func imgBody(head string, n int) []byte {
	b := make([]byte, n)
	copy(b, head)
	return b
}

const (
	pngSig  = "\x89PNG\r\n\x1a\n"
	jpegSig = "\xFF\xD8\xFF\xE0"
)

// seedUpload stores body at a fresh upload's staging key, as the browser's
// PUT would, and returns the upload ID.
func (e *imgEnv) seedUpload(bus *models.Bus, body []byte, contentType string) string {
	up := id.New()
	e.store.Seed(StagingKey(bus.PublicID, up), body, contentType)
	return up
}

func (e *imgEnv) hasObject(key string) bool {
	e.store.Lock()
	defer e.store.Unlock()
	_, ok := e.store.Objects[key]
	return ok
}

func (e *imgEnv) object(t *testing.T, key string) testsupport.FakeObject {
	t.Helper()
	e.store.Lock()
	defer e.store.Unlock()
	o, ok := e.store.Objects[key]
	if !ok {
		t.Fatalf("object %s missing", key)
	}
	return o
}

func (e *imgEnv) hasObjectWithPrefix(prefix string) bool {
	e.store.Lock()
	defer e.store.Unlock()
	for k := range e.store.Objects {
		if strings.HasPrefix(k, prefix) {
			return true
		}
	}
	return false
}

// deletionAt returns the object_deletions next_at for key, if a row exists.
func (e *imgEnv) deletionAt(t *testing.T, key string) (time.Time, bool) {
	t.Helper()
	var rows []models.ObjectDeletion
	if err := e.db.Gorm().Where("object_key = ?", key).Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if len(rows) == 0 {
		return time.Time{}, false
	}
	return rows[0].NextAt, true
}

func (e *imgEnv) wantDueNow(t *testing.T, key string) {
	t.Helper()
	at, ok := e.deletionAt(t, key)
	if !ok || at.After(ttNow) {
		t.Fatalf("deletion of %s = %v (exists %v), want next_at <= %v", key, at, ok, ttNow)
	}
}

func (e *imgEnv) wantNoDeletion(t *testing.T, key string) {
	t.Helper()
	if at, ok := e.deletionAt(t, key); ok {
		t.Fatalf("deletion row for %s at %v, want none", key, at)
	}
}

func (e *imgEnv) imageRows(t *testing.T, bus *models.Bus) []models.BusImage {
	t.Helper()
	rows, err := e.images.ListByBus(t.Context(), bus.ID)
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	if err == nil {
		t.Fatalf("err = nil, want %s", code)
	}
	if ae := asAppError(t, err); ae.Code != code {
		t.Fatalf("err = %v, want %s", err, code)
	}
}

func TestAttach_Add(t *testing.T) {
	e := newImgEnv(t)
	bus := e.createBus(t, "40-0001", "2-2", 10)
	up := e.seedUpload(bus, imgBody(pngSig, 68), "image/png")

	d, err := e.uc.AttachBusImage(t.Context(), bus.PublicID, BusImageAttachInput{UploadID: up})
	if err != nil {
		t.Fatalf("attach: %v", err)
	}
	key := PublicImageKey(bus.PublicID, up, "png")
	if len(d.Images) != 1 || d.Images[0].Position != 1 || d.Images[0].URL != e.store.PublicURL(key) || d.Images[0].PublicID == "" {
		t.Fatalf("images = %+v, want one at position 1 with URL of %s", d.Images, key)
	}
	o := e.object(t, key)
	if want := (objectstore.PutMeta{ContentType: "image/png", CacheControl: "public, max-age=3600", ContentDisposition: "inline"}); o.Meta != want {
		t.Fatalf("meta = %+v, want %+v", o.Meta, want)
	}
	if !bytes.Equal(o.Body, imgBody(pngSig, 68)) {
		t.Fatal("public object body differs from the upload")
	}
	if e.hasObject(StagingKey(bus.PublicID, up)) {
		t.Fatal("staging object still exists")
	}
	e.wantNoDeletion(t, key)
	rows := e.imageRows(t, bus)
	if len(rows) != 1 || rows[0].ContentType != "image/png" || rows[0].SizeBytes != 68 || rows[0].ObjectKey != key {
		t.Fatalf("rows = %+v", rows)
	}
}

func TestAttach_MissingUpload(t *testing.T) {
	e := newImgEnv(t)
	bus := e.createBus(t, "40-0002", "2-2", 10)
	_, err := e.uc.AttachBusImage(t.Context(), bus.PublicID, BusImageAttachInput{UploadID: id.New()})
	wantCode(t, err, "BUS_IMAGE_UPLOAD_NOT_FOUND")

	// An upload ID that is not a ULID never reaches the store: the server
	// builds the keys and a client cannot steer one.
	e.store.Seed("bus-images/x.png", imgBody(pngSig, 68), "image/png")
	before := e.store.CallCount()
	for _, up := range []string{"", "../../bus-images/x.png", "../" + id.New()} {
		_, err := e.uc.AttachBusImage(t.Context(), bus.PublicID, BusImageAttachInput{UploadID: up})
		wantCode(t, err, "BUS_IMAGE_UPLOAD_NOT_FOUND")
	}
	if n := e.store.CallCount(); n != before {
		t.Fatalf("store calls = %d, want %d: a malformed upload ID reached the store", n, before)
	}
}

func TestAttach_UnknownBus(t *testing.T) {
	e := newImgEnv(t)
	_, err := e.uc.AttachBusImage(t.Context(), id.New(), BusImageAttachInput{UploadID: id.New()})
	wantCode(t, err, "BUS_NOT_FOUND")
	if n := e.store.CallCount(); n != 0 {
		t.Fatalf("store calls = %d, want none for an unknown bus", n)
	}
}

func TestAttach_TooLargeOrWrongStoredType(t *testing.T) {
	e := newImgEnv(t)
	bus := e.createBus(t, "40-0003", "2-2", 10)
	cases := map[string]struct {
		body []byte
		ct   string
	}{
		"too large":   {imgBody(pngSig, 5242881), "image/png"},
		"stored html": {imgBody(pngSig, 68), "text/html"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			up := e.seedUpload(bus, c.body, c.ct)
			_, err := e.uc.AttachBusImage(t.Context(), bus.PublicID, BusImageAttachInput{UploadID: up})
			wantField(t, err, "BUS_IMAGE_INVALID", "file", "CONTENT_MISMATCH")
			if e.hasObject(StagingKey(bus.PublicID, up)) {
				t.Fatal("staging object not deleted")
			}
		})
	}
	if e.hasObjectWithPrefix("bus-images/") || len(e.imageRows(t, bus)) != 0 {
		t.Fatal("an invalid upload reached bus-images/ or bus_images")
	}
}

func TestAttach_ContentMismatch(t *testing.T) {
	e := newImgEnv(t)
	bus := e.createBus(t, "40-0004", "2-2", 10)
	cases := map[string]struct {
		body []byte
		ct   string
	}{
		"html as png": {[]byte("<!DOCTYPE html><html><body><script>alert(1)</script></body></html>"), "image/png"},
		"png as jpeg": {imgBody(pngSig, 68), "image/jpeg"},
		"svg as png":  {[]byte(`<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`), "image/png"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			up := e.seedUpload(bus, c.body, c.ct)
			_, err := e.uc.AttachBusImage(t.Context(), bus.PublicID, BusImageAttachInput{UploadID: up})
			wantField(t, err, "BUS_IMAGE_INVALID", "file", "CONTENT_MISMATCH")
			if ae := asAppError(t, err); ae.Status != 422 {
				t.Fatalf("status = %d, want 422", ae.Status)
			}
			if e.hasObject(StagingKey(bus.PublicID, up)) {
				t.Fatal("staging object not deleted")
			}
		})
	}
	if e.hasObjectWithPrefix("bus-images/") || len(e.imageRows(t, bus)) != 0 {
		t.Fatal("a mismatched upload reached bus-images/ or bus_images")
	}
}

func TestAttach_SameUploadTwice(t *testing.T) {
	e := newImgEnv(t)
	bus := e.createBus(t, "40-0005", "2-2", 10)
	up := e.seedUpload(bus, imgBody(jpegSig, 100), "image/jpeg")
	in := BusImageAttachInput{UploadID: up}
	if _, err := e.uc.AttachBusImage(t.Context(), bus.PublicID, in); err != nil {
		t.Fatal(err)
	}
	_, err := e.uc.AttachBusImage(t.Context(), bus.PublicID, in)
	wantCode(t, err, "BUS_IMAGE_UPLOAD_NOT_FOUND")
	if n := len(e.imageRows(t, bus)); n != 1 {
		t.Fatalf("images = %d, want 1", n)
	}
}

// holdBus locks the bus FOR UPDATE in a side transaction until release is
// called; waitLockWaiters blocks until n other sessions wait on a lock.
func holdBus(t *testing.T, e *imgEnv, bus *models.Bus) (release func()) {
	t.Helper()
	locked := make(chan struct{})
	free := make(chan struct{})
	var once sync.Once
	release = func() { once.Do(func() { close(free) }) }
	done := make(chan error, 1)
	go func() {
		done <- e.db.InTx(context.Background(), func(ctx context.Context) error {
			if _, err := e.buses.FindByPublicIDForUpdate(ctx, bus.PublicID); err != nil {
				return err
			}
			close(locked)
			<-free
			return nil
		})
	}()
	select {
	case <-locked:
	case err := <-done:
		t.Fatalf("side tx ended before locking: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("side tx never locked the bus")
	}
	t.Cleanup(func() {
		release()
		if err := <-done; err != nil {
			t.Errorf("side tx: %v", err)
		}
	})
	return release
}

func waitLockWaiters(t *testing.T, e *imgEnv, n int) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		var got int64
		if err := e.db.Raw(`SELECT count(*) FROM pg_stat_activity
			WHERE datname = current_database() AND wait_event_type = 'Lock' AND pid <> pg_backend_pid()`).Scan(&got).Error; err != nil {
			t.Fatal(err)
		}
		if got >= int64(n) {
			return
		}
	}
	t.Fatalf("never saw %d sessions waiting on a lock", n)
}

// raceAttach runs both attaches at once behind a start barrier while the bus
// is held FOR UPDATE, so both finish their store steps (Head, sniff, guard,
// copy) and then queue on the lock; it releases the lock once both wait.
func raceAttach(t *testing.T, e *imgEnv, bus *models.Bus, ins [2]BusImageAttachInput) [2]error {
	t.Helper()
	release := holdBus(t, e, bus)
	start := make(chan struct{})
	var wg sync.WaitGroup
	var errs [2]error
	for i := range ins {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, errs[i] = e.uc.AttachBusImage(context.Background(), bus.PublicID, ins[i])
		}()
	}
	close(start)
	waitLockWaiters(t, e, 2)
	release()
	wg.Wait()
	return errs
}

// raceSameUpload runs two attaches of one upload at once behind a start
// barrier while the bus is held FOR UPDATE. Only the attach whose guard
// inserts may copy and queue on the lock; the other must be refused before
// Copy, while the lock is still held. It then releases the lock.
func raceSameUpload(t *testing.T, e *imgEnv, bus *models.Bus, in BusImageAttachInput) [2]error {
	t.Helper()
	release := holdBus(t, e, bus)
	start := make(chan struct{})
	type result struct {
		i   int
		err error
	}
	results := make(chan result, 2)
	for i := range 2 {
		go func() {
			<-start
			_, err := e.uc.AttachBusImage(context.Background(), bus.PublicID, in)
			results <- result{i, err}
		}()
	}
	close(start)
	var errs [2]error
	select {
	case r := <-results: // the loser, refused while the bus is still locked
		errs[r.i] = r.err
		if r.err == nil {
			t.Fatal("an attach succeeded while the bus was held FOR UPDATE")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("neither attach was refused before the bus lock")
	}
	waitLockWaiters(t, e, 1)
	release()
	select {
	case r := <-results:
		errs[r.i] = r.err
	case <-time.After(10 * time.Second):
		t.Fatal("the winner did not finish after the lock was released")
	}
	return errs
}

func (e *imgEnv) copyCalls() int {
	e.store.Lock()
	defer e.store.Unlock()
	n := 0
	for _, c := range e.store.Calls {
		if c == "Copy" {
			n++
		}
	}
	return n
}

func TestAttach_SameUploadTwiceConcurrently(t *testing.T) {
	e := newImgEnv(t)
	bus := e.createBus(t, "40-0006", "2-2", 10)
	up := e.seedUpload(bus, imgBody(pngSig, 68), "image/png")
	in := BusImageAttachInput{UploadID: up}
	errs := raceSameUpload(t, e, bus, in)

	var ok, lost int
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		default:
			wantCode(t, err, "BUS_IMAGE_UPLOAD_NOT_FOUND")
			lost++
		}
	}
	if ok != 1 || lost != 1 {
		t.Fatalf("errs = %v, want one success and one BUS_IMAGE_UPLOAD_NOT_FOUND", errs)
	}
	if n := len(e.imageRows(t, bus)); n != 1 {
		t.Fatalf("images = %d, want 1", n)
	}
	key := PublicImageKey(bus.PublicID, up, "png")
	if !e.hasObject(key) {
		t.Fatal("the linked public object was deleted")
	}
	e.wantNoDeletion(t, key)
	if n := e.copyCalls(); n != 1 {
		t.Fatalf("Copy calls = %d, want 1: the losing attach must not copy", n)
	}
}

// A double-clicked replace: without the linked-key check under the lock, the
// second call would read the new key as the "old" one and queue the live
// image for deletion.
func TestAttach_SameReplaceTwiceConcurrently(t *testing.T) {
	e := newImgEnv(t)
	bus := e.createBus(t, "40-0019", "2-2", 10)
	imgs := e.addImages(t, bus, 1)
	up := e.seedUpload(bus, imgBody(pngSig, 68), "image/png")
	in := BusImageAttachInput{UploadID: up, ReplaceImageID: &imgs[0].PublicID}
	errs := raceSameUpload(t, e, bus, in)

	if (errs[0] == nil) == (errs[1] == nil) {
		t.Fatalf("errs = %v, want exactly one success", errs)
	}
	for _, err := range errs {
		if err != nil {
			wantCode(t, err, "BUS_IMAGE_UPLOAD_NOT_FOUND")
		}
	}
	key := PublicImageKey(bus.PublicID, up, "png")
	rows := e.imageRows(t, bus)
	if len(rows) != 1 || rows[0].ObjectKey != key {
		t.Fatalf("rows = %+v, want the one image on %s", rows, key)
	}
	e.wantNoDeletion(t, key)
	e.wantDueNow(t, imgs[0].ObjectKey)
	if n := e.copyCalls(); n != 1 {
		t.Fatalf("Copy calls = %d, want 1: the losing attach must not copy", n)
	}
}

// A re-attach of an upload already linked, its staging object still there,
// must neither guard the live key nor overwrite its object.
func TestAttach_RelinkAlreadyLinkedNoCopy(t *testing.T) {
	e := newImgEnv(t)
	bus := e.createBus(t, "40-0020", "2-2", 10)
	body := imgBody(pngSig, 68)
	up := e.seedUpload(bus, body, "image/png")
	in := BusImageAttachInput{UploadID: up}
	if _, err := e.uc.AttachBusImage(t.Context(), bus.PublicID, in); err != nil {
		t.Fatal(err)
	}
	e.store.Seed(StagingKey(bus.PublicID, up), body, "image/png")
	_, err := e.uc.AttachBusImage(t.Context(), bus.PublicID, in)
	wantCode(t, err, "BUS_IMAGE_UPLOAD_NOT_FOUND")
	if n := e.copyCalls(); n != 1 {
		t.Fatalf("Copy calls = %d, want 1: the re-attach overwrote the live object", n)
	}
	key := PublicImageKey(bus.PublicID, up, "png")
	e.wantNoDeletion(t, key)
	if n := len(e.imageRows(t, bus)); n != 1 {
		t.Fatalf("images = %d, want 1", n)
	}
}

// An upload whose key is already queued for deletion (a settled, refused
// attach) must not be copied again: the worker may be deleting it.
func TestAttach_QueuedKeyRefused(t *testing.T) {
	e := newImgEnv(t)
	bus := e.createBus(t, "40-0021", "2-2", 10)
	up := e.seedUpload(bus, imgBody(pngSig, 68), "image/png")
	key := PublicImageKey(bus.PublicID, up, "png")
	queued := ttNow.Add(-time.Hour)
	if err := repository.NewObjectDeletionRepository(e.db).Enqueue(t.Context(), []string{key}, queued); err != nil {
		t.Fatal(err)
	}
	_, err := e.uc.AttachBusImage(t.Context(), bus.PublicID, BusImageAttachInput{UploadID: up})
	wantCode(t, err, "BUS_IMAGE_UPLOAD_NOT_FOUND")
	if n := e.copyCalls(); n != 0 {
		t.Fatalf("Copy calls = %d, want 0", n)
	}
	if at, ok := e.deletionAt(t, key); !ok || !at.Equal(queued) {
		t.Fatalf("deletion = %v (exists %v), want next_at unchanged at %v", at, ok, queued)
	}
	if n := len(e.imageRows(t, bus)); n != 0 {
		t.Fatalf("images = %d, want 0", n)
	}
}

func TestAttach_LimitRace(t *testing.T) {
	e := newImgEnv(t)
	bus := e.createBus(t, "40-0007", "2-2", 10)
	e.addImages(t, bus, 2)
	ups := [2]string{e.seedUpload(bus, imgBody(pngSig, 68), "image/png"), e.seedUpload(bus, imgBody(pngSig, 70), "image/png")}
	errs := raceAttach(t, e, bus, [2]BusImageAttachInput{{UploadID: ups[0]}, {UploadID: ups[1]}})

	winner, loser := -1, -1
	for i, err := range errs {
		if err == nil {
			winner = i
		} else {
			wantField(t, err, "BUS_IMAGE_LIMIT", "images", "LIMIT_REACHED")
			loser = i
		}
	}
	if winner < 0 || loser < 0 {
		t.Fatalf("errs = %v, want one success and one BUS_IMAGE_LIMIT", errs)
	}
	rows := e.imageRows(t, bus)
	if len(rows) != 3 || rows[2].Position != 3 || rows[2].ObjectKey != PublicImageKey(bus.PublicID, ups[winner], "png") {
		t.Fatalf("rows = %+v, want 3 with the winner at position 3", rows)
	}
	e.wantNoDeletion(t, PublicImageKey(bus.PublicID, ups[winner], "png"))
	e.wantDueNow(t, PublicImageKey(bus.PublicID, ups[loser], "png"))
}

func TestAttach_Replace(t *testing.T) {
	e := newImgEnv(t)
	bus := e.createBus(t, "40-0008", "2-2", 10)
	imgs := e.addImages(t, bus, 3)
	up := e.seedUpload(bus, imgBody(jpegSig, 90), "image/jpeg")

	d, err := e.uc.AttachBusImage(t.Context(), bus.PublicID, BusImageAttachInput{UploadID: up, ReplaceImageID: &imgs[1].PublicID})
	if err != nil {
		t.Fatalf("replace at the limit: %v", err)
	}
	newKey := PublicImageKey(bus.PublicID, up, "jpg")
	if len(d.Images) != 3 {
		t.Fatalf("images = %+v, want 3", d.Images)
	}
	got := d.Images[1]
	if got.PublicID != imgs[1].PublicID || got.Position != 2 || got.URL != e.store.PublicURL(newKey) {
		t.Fatalf("replaced = %+v, want id %s at 2 with URL of %s", got, imgs[1].PublicID, newKey)
	}
	rows := e.imageRows(t, bus)
	if rows[1].ContentType != "image/jpeg" || rows[1].SizeBytes != 90 {
		t.Fatalf("row = %+v", rows[1])
	}
	e.wantDueNow(t, imgs[1].ObjectKey)
	e.wantNoDeletion(t, newKey)
	if e.hasObject(StagingKey(bus.PublicID, up)) {
		t.Fatal("staging object still exists")
	}
}

func TestAttach_ReplaceTargetDeleted(t *testing.T) {
	e := newImgEnv(t)
	bus := e.createBus(t, "40-0009", "2-2", 10)
	imgs := e.addImages(t, bus, 2)
	up := e.seedUpload(bus, imgBody(pngSig, 68), "image/png")
	if _, err := e.uc.DeleteBusImage(t.Context(), bus.PublicID, imgs[0].PublicID); err != nil {
		t.Fatal(err)
	}
	_, err := e.uc.AttachBusImage(t.Context(), bus.PublicID, BusImageAttachInput{UploadID: up, ReplaceImageID: &imgs[0].PublicID})
	wantCode(t, err, "BUS_IMAGE_NOT_FOUND")
	newKey := PublicImageKey(bus.PublicID, up, "png")
	if !e.hasObject(newKey) {
		t.Fatal("copy missing: the test no longer exercises the cleanup")
	}
	e.wantDueNow(t, newKey)
	if n := len(e.imageRows(t, bus)); n != 1 {
		t.Fatalf("images = %d, want 1", n)
	}
}

func TestAttach_StoreDown(t *testing.T) {
	log := &callLog{}
	e := newImgEnvWith(t, func(d *CatalogueAdminDeps) { recordDeps(d, log) })
	bus := e.createBus(t, "40-0010", "2-2", 10)
	up := e.seedUpload(bus, imgBody(pngSig, 68), "image/png")
	e.store.FailAll = true
	_, err := e.uc.AttachBusImage(t.Context(), bus.PublicID, BusImageAttachInput{UploadID: up})
	wantCode(t, err, "STORAGE_UNAVAILABLE")
	if n := len(e.imageRows(t, bus)); n != 0 {
		t.Fatalf("images = %d, want 0", n)
	}
	for _, c := range log.all() {
		if c == "tx:begin" || c == "db:bus-lock" {
			t.Fatalf("calls = %v: a store outage must fail before any bus lock", log.all())
		}
	}
}

// hookStore runs afterReadHead once ReadHead has returned, so a test can
// change the staging object between the sniff and Copy.
type hookStore struct {
	objectstore.Store
	afterReadHead func()
}

func (s hookStore) ReadHead(ctx context.Context, key string, n int64, ifMatch string) ([]byte, error) {
	b, err := s.Store.ReadHead(ctx, key, n, ifMatch)
	if s.afterReadHead != nil {
		s.afterReadHead()
	}
	return b, err
}

// The presigned PUT stays usable for its TTL: an upload swapped for other
// bytes after the sniff must not be published. Copy is pinned to the ETag
// Head saw, so it fails and the attach is refused.
func TestAttach_UploadSwappedAfterSniff(t *testing.T) {
	var swap func()
	e := newImgEnvWith(t, func(d *CatalogueAdminDeps) {
		d.Store = hookStore{Store: d.Store, afterReadHead: func() { swap() }}
	})
	bus := e.createBus(t, "40-0023", "2-2", 10)
	up := e.seedUpload(bus, imgBody(pngSig, 68), "image/png")
	staging := StagingKey(bus.PublicID, up)
	swap = func() { e.store.Seed(staging, []byte(strings.Repeat("<", 68)), "image/png") }

	_, err := e.uc.AttachBusImage(t.Context(), bus.PublicID, BusImageAttachInput{UploadID: up})
	wantCode(t, err, "BUS_IMAGE_UPLOAD_NOT_FOUND")
	if e.hasObjectWithPrefix("bus-images/") {
		t.Fatal("swapped bytes reached bus-images/")
	}
	if e.hasObject(staging) {
		t.Fatal("the changed staging object was kept")
	}
	if n := len(e.imageRows(t, bus)); n != 0 {
		t.Fatalf("images = %d, want 0", n)
	}
}

// hookImages runs afterExists once, right after the first ExistsByKey
// returns, so a test can interleave another attach at that point.
type hookImages struct {
	repository.BusImageRepository
	afterExists *func()
}

func (i hookImages) ExistsByKey(ctx context.Context, key string) (bool, error) {
	ok, err := i.BusImageRepository.ExistsByKey(ctx, key)
	if f := *i.afterExists; f != nil {
		*i.afterExists = nil
		f()
	}
	return ok, err
}

// Attach B's unlocked ExistsByKey runs before attach A commits; A then links
// the key and cancels its guard, so B's Guard inserts. B must re-check the
// link after its Guard and refuse before Copy: copying would overwrite the
// live object with unchecked bytes. B's own guard is cancelled (the key is
// linked, it must not stay queued).
func TestAttach_LinkedBetweenCheckAndGuard(t *testing.T) {
	var hook func()
	e := newImgEnvWith(t, func(d *CatalogueAdminDeps) {
		d.Images = hookImages{BusImageRepository: d.Images, afterExists: &hook}
	})
	bus := e.createBus(t, "40-0024", "2-2", 10)
	body := imgBody(pngSig, 68)
	up := e.seedUpload(bus, body, "image/png")
	in := BusImageAttachInput{UploadID: up}
	hook = func() { // inside B, after its pre-Guard check saw "not linked"
		if _, err := e.uc.AttachBusImage(t.Context(), bus.PublicID, in); err != nil {
			t.Errorf("attach A: %v", err)
		}
		e.store.Seed(StagingKey(bus.PublicID, up), body, "image/png") // the browser's PUT again
	}

	_, err := e.uc.AttachBusImage(t.Context(), bus.PublicID, in)
	wantCode(t, err, "BUS_IMAGE_UPLOAD_NOT_FOUND")
	if n := e.copyCalls(); n != 1 {
		t.Fatalf("Copy calls = %d, want 1: B copied over the linked object", n)
	}
	key := PublicImageKey(bus.PublicID, up, "png")
	if rows := e.imageRows(t, bus); len(rows) != 1 || rows[0].ObjectKey != key {
		t.Fatalf("rows = %+v, want A's image on %s", rows, key)
	}
	if !e.hasObject(key) {
		t.Fatal("the linked object is gone")
	}
	e.wantNoDeletion(t, key)
}

func TestAttach_CrashAfterCopyLeavesGuard(t *testing.T) {
	e := newImgEnv(t)
	bus := e.createBus(t, "40-0011", "2-2", 10)
	up := e.seedUpload(bus, imgBody(pngSig, 68), "image/png")
	staged, err := e.uc.(*catalogueAdminUsecase).stageBusImage(t.Context(), bus.PublicID, up)
	if err != nil {
		t.Fatal(err)
	}
	if staged.key != PublicImageKey(bus.PublicID, up, "png") || !e.hasObject(staged.key) {
		t.Fatalf("staged = %+v, want the copy at the public key", staged)
	}
	at, ok := e.deletionAt(t, staged.key)
	if !ok || !at.Equal(ttNow.Add(BusImageGuardDelay)) {
		t.Fatalf("guard = %v (exists %v), want next_at %v", at, ok, ttNow.Add(BusImageGuardDelay))
	}
	if n := len(e.imageRows(t, bus)); n != 0 {
		t.Fatalf("images = %d, want 0", n)
	}
}

func TestDeleteBusImage_Compacts(t *testing.T) {
	e := newImgEnv(t)
	bus := e.createBus(t, "40-0012", "2-2", 10)
	imgs := e.addImages(t, bus, 3)
	d, err := e.uc.DeleteBusImage(t.Context(), bus.PublicID, imgs[0].PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Images) != 2 || d.Images[0].PublicID != imgs[1].PublicID || d.Images[0].Position != 1 ||
		d.Images[1].PublicID != imgs[2].PublicID || d.Images[1].Position != 2 {
		t.Fatalf("images = %+v, want the later two at positions 1, 2", d.Images)
	}
	e.wantDueNow(t, imgs[0].ObjectKey)
	if n := e.store.CallCount(); n != 0 {
		t.Fatalf("store calls = %d, want none (the worker deletes the object)", n)
	}
}

func TestDeleteBusImage_NotFound(t *testing.T) {
	e := newImgEnv(t)
	a := e.createBus(t, "40-0013", "2-2", 10)
	b := e.createBus(t, "40-0014", "2-2", 10)
	other := e.addImages(t, b, 1)
	_, err := e.uc.DeleteBusImage(t.Context(), a.PublicID, other[0].PublicID)
	wantCode(t, err, "BUS_IMAGE_NOT_FOUND")
	_, err = e.uc.DeleteBusImage(t.Context(), id.New(), other[0].PublicID)
	wantCode(t, err, "BUS_NOT_FOUND")
	if n := len(e.imageRows(t, b)); n != 1 {
		t.Fatalf("other bus images = %d, want 1", n)
	}
}

func TestDeleteBus_QueuesImageKeys(t *testing.T) {
	e := newImgEnv(t)
	bus := e.createBus(t, "40-0015", "2-2", 10)
	imgs := e.addImages(t, bus, 2)
	if err := e.uc.DeleteBus(t.Context(), bus.PublicID); err != nil {
		t.Fatal(err)
	}
	for _, img := range imgs {
		e.wantDueNow(t, img.ObjectKey)
	}
	var n int64
	if err := e.db.Gorm().Model(&models.BusImage{}).Count(&n).Error; err != nil || n != 0 {
		t.Fatalf("bus_images = %d, %v; want the rows cascaded", n, err)
	}
}

func TestDeleteBus_RefusedQueuesNothing(t *testing.T) {
	e := newImgEnv(t)
	bus := e.createBus(t, "40-0016", "2-2", 10)
	imgs := e.addImages(t, bus, 1)
	e.tripOn(t, bus, ttNow.Add(48*time.Hour), "scheduled")
	err := e.uc.DeleteBus(t.Context(), bus.PublicID)
	wantCode(t, err, "BUS_NOT_DELETABLE")
	e.wantNoDeletion(t, imgs[0].ObjectKey)
}

func TestBusDetail_ImagesEmptyNotNil(t *testing.T) {
	e := newImgEnv(t)
	bus := e.createBus(t, "40-0017", "2-2", 10)
	d, err := e.uc.GetBus(t.Context(), bus.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if d.Images == nil || len(d.Images) != 0 {
		t.Fatalf("images = %#v, want an empty non-nil slice", d.Images)
	}
}

// --- call-order recording (R1) ---------------------------------------------

// callLog is one ordered record of store calls, transaction bounds and the
// image writes, shared by the wrappers below.
type callLog struct {
	mu      sync.Mutex
	entries []string
}

func (l *callLog) add(s string) {
	l.mu.Lock()
	l.entries = append(l.entries, s)
	l.mu.Unlock()
}

func (l *callLog) all() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.entries)
}

type logStore struct {
	objectstore.Store
	log *callLog
}

func (s logStore) Head(ctx context.Context, key string) (objectstore.ObjectInfo, error) {
	s.log.add("store:Head")
	return s.Store.Head(ctx, key)
}

func (s logStore) ReadHead(ctx context.Context, key string, n int64, ifMatch string) ([]byte, error) {
	s.log.add("store:ReadHead")
	return s.Store.ReadHead(ctx, key, n, ifMatch)
}

func (s logStore) Copy(ctx context.Context, src, dst, ifMatch string, meta objectstore.PutMeta) error {
	s.log.add("store:Copy")
	return s.Store.Copy(ctx, src, dst, ifMatch, meta)
}

func (s logStore) Put(ctx context.Context, key string, body io.Reader, size int64, meta objectstore.PutMeta) error {
	s.log.add("store:Put")
	return s.Store.Put(ctx, key, body, size, meta)
}

func (s logStore) Delete(ctx context.Context, key string) error {
	s.log.add("store:Delete")
	return s.Store.Delete(ctx, key)
}

type logTx struct {
	TxRunner
	log *callLog
}

func (x logTx) InTx(ctx context.Context, fn func(ctx context.Context) error) error {
	x.log.add("tx:begin")
	err := x.TxRunner.InTx(ctx, fn)
	x.log.add("tx:end")
	return err
}

type logBuses struct {
	repository.BusRepository
	log *callLog
}

func (b logBuses) FindByPublicIDForUpdate(ctx context.Context, publicID string) (*models.Bus, error) {
	b.log.add("db:bus-lock")
	return b.BusRepository.FindByPublicIDForUpdate(ctx, publicID)
}

type logImages struct {
	repository.BusImageRepository
	log *callLog
}

func (i logImages) ExistsByKey(ctx context.Context, key string) (bool, error) {
	i.log.add("db:images.ExistsByKey")
	return i.BusImageRepository.ExistsByKey(ctx, key)
}

func (i logImages) Insert(ctx context.Context, img *models.BusImage) error {
	i.log.add("db:images.Insert")
	return i.BusImageRepository.Insert(ctx, img)
}

func (i logImages) ReplaceObject(ctx context.Context, img *models.BusImage) error {
	i.log.add("db:images.ReplaceObject")
	return i.BusImageRepository.ReplaceObject(ctx, img)
}

func (i logImages) DeleteAndCompact(ctx context.Context, img *models.BusImage) error {
	i.log.add("db:images.DeleteAndCompact")
	return i.BusImageRepository.DeleteAndCompact(ctx, img)
}

type logDeletions struct {
	repository.ObjectDeletionRepository
	log *callLog
}

func (d logDeletions) Enqueue(ctx context.Context, keys []string, at time.Time) error {
	d.log.add("db:deletions.Enqueue")
	return d.ObjectDeletionRepository.Enqueue(ctx, keys, at)
}

func (d logDeletions) Guard(ctx context.Context, key string, at time.Time) (bool, error) {
	d.log.add("db:deletions.Guard")
	return d.ObjectDeletionRepository.Guard(ctx, key, at)
}

func (d logDeletions) Cancel(ctx context.Context, key string) error {
	d.log.add("db:deletions.Cancel")
	return d.ObjectDeletionRepository.Cancel(ctx, key)
}

func (d logDeletions) DueNow(ctx context.Context, key string, now time.Time) error {
	d.log.add("db:deletions.DueNow")
	return d.ObjectDeletionRepository.DueNow(ctx, key, now)
}

// recordDeps wraps the store, the transaction runner, the bus lock and the
// image writes so they all record into log.
func recordDeps(d *CatalogueAdminDeps, log *callLog) {
	d.Store = logStore{Store: d.Store, log: log}
	d.Tx = logTx{TxRunner: d.Tx, log: log}
	d.Buses = logBuses{BusRepository: d.Buses, log: log}
	d.Images = logImages{BusImageRepository: d.Images, log: log}
	d.Deletions = logDeletions{ObjectDeletionRepository: d.Deletions, log: log}
}

// noStoreUnderLock fails when a store call falls between a bus lock and the
// end of its transaction.
func noStoreUnderLock(t *testing.T, calls []string) {
	t.Helper()
	locked := false
	for _, c := range calls {
		switch {
		case c == "db:bus-lock":
			locked = true
		case c == "tx:end":
			locked = false
		case locked && strings.HasPrefix(c, "store:"):
			t.Fatalf("calls = %v: %s while the bus lock was held", calls, c)
		}
	}
}

func TestImageWrites_NoStoreCallUnderLock(t *testing.T) {
	log := &callLog{}
	e := newImgEnvWith(t, func(d *CatalogueAdminDeps) { recordDeps(d, log) })
	bus := e.createBus(t, "40-0018", "2-2", 10)
	ctx := t.Context()

	steps := []struct {
		name string
		run  func() error
		want []string
	}{
		{"add", func() error {
			_, err := e.uc.AttachBusImage(ctx, bus.PublicID, BusImageAttachInput{UploadID: e.seedUpload(bus, imgBody(pngSig, 68), "image/png")})
			return err
		}, []string{
			"store:Head", "store:ReadHead", "db:images.ExistsByKey", "db:deletions.Guard", "db:images.ExistsByKey", "store:Copy",
			"tx:begin", "db:bus-lock", "db:images.ExistsByKey", "db:images.Insert", "db:deletions.Cancel", "tx:end",
			"store:Delete",
		}},
		{"replace", func() error {
			cur := e.imageRows(t, bus)
			_, err := e.uc.AttachBusImage(ctx, bus.PublicID, BusImageAttachInput{
				UploadID: e.seedUpload(bus, imgBody(jpegSig, 68), "image/jpeg"), ReplaceImageID: &cur[0].PublicID,
			})
			return err
		}, []string{
			"store:Head", "store:ReadHead", "db:images.ExistsByKey", "db:deletions.Guard", "db:images.ExistsByKey", "store:Copy",
			"tx:begin", "db:bus-lock", "db:images.ExistsByKey", "db:images.ReplaceObject", "db:deletions.Enqueue", "db:deletions.Cancel", "tx:end",
			"store:Delete",
		}},
		{"limit refusal", func() error {
			for n := len(e.imageRows(t, bus)); n < BusImageMax; n++ {
				img := &models.BusImage{
					BusID: bus.ID, Position: int16(n + 1),
					ObjectKey: "bus-images/" + bus.PublicID + "/" + id.New() + ".png", ContentType: "image/png", SizeBytes: 1,
				}
				if err := e.images.Insert(ctx, img); err != nil {
					t.Fatal(err)
				}
			}
			_, err := e.uc.AttachBusImage(ctx, bus.PublicID, BusImageAttachInput{UploadID: e.seedUpload(bus, imgBody(pngSig, 68), "image/png")})
			if ae := asAppError(t, err); ae.Code != "BUS_IMAGE_LIMIT" {
				return err
			}
			return nil
		}, []string{
			"store:Head", "store:ReadHead", "db:images.ExistsByKey", "db:deletions.Guard", "db:images.ExistsByKey", "store:Copy",
			"tx:begin", "db:bus-lock", "db:images.ExistsByKey", "tx:end",
			"db:deletions.DueNow",
		}},
		{"delete", func() error {
			cur := e.imageRows(t, bus)
			_, err := e.uc.DeleteBusImage(ctx, bus.PublicID, cur[0].PublicID)
			return err
		}, []string{"tx:begin", "db:bus-lock", "db:images.DeleteAndCompact", "db:deletions.Enqueue", "tx:end"}},
	}
	for _, s := range steps {
		before := len(log.all())
		if err := s.run(); err != nil {
			t.Fatalf("%s: %v", s.name, err)
		}
		got := log.all()[before:]
		if !reflect.DeepEqual(got, s.want) {
			t.Fatalf("%s calls = %v, want %v", s.name, got, s.want)
		}
		noStoreUnderLock(t, got)
	}
}
