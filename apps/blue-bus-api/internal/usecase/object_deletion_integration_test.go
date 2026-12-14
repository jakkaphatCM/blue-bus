//go:build integration

package usecase

import (
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/testsupport"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
)

// A real queue: a stale guard row deletes its object, a row whose key an image
// links to keeps the object, and a failing store backs the row off.
func TestDeleteDue_RealQueue(t *testing.T) {
	e := newBusEnv(t)
	bus := e.createBus(t, "11-1101 กรุงเทพมหานคร", "2-2", 5)
	imgs := repository.NewBusImageRepository(e.db)
	if err := imgs.Insert(t.Context(), &models.BusImage{BusID: bus.ID, Position: 1, ObjectKey: "live", ContentType: "image/jpeg", SizeBytes: 1}); err != nil {
		t.Fatal(err)
	}
	q := repository.NewObjectDeletionRepository(e.db)
	if err := q.Enqueue(t.Context(), []string{"live", "stale"}, ttNow); err != nil {
		t.Fatal(err)
	}
	st := testsupport.NewFakeStore("http://img.test")
	st.Seed("live", []byte("x"), "image/jpeg")
	st.Seed("stale", []byte("x"), "image/jpeg")
	uc := NewObjectDeletionUsecase(q, imgs, st, func() time.Time { return ttNow }, zap.NewNop())

	if n, err := uc.DeleteDue(t.Context()); err != nil || n != 2 {
		t.Fatalf("DeleteDue = %d, %v", n, err)
	}
	if _, ok := st.Objects["stale"]; ok {
		t.Error("stale object kept")
	}
	if _, ok := st.Objects["live"]; !ok {
		t.Error("linked object deleted")
	}
	var left int64
	e.db.Raw("SELECT count(*) FROM object_deletions").Scan(&left)
	if left != 0 {
		t.Errorf("rows left = %d", left)
	}
}
