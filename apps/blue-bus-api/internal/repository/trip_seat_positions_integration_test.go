//go:build integration

package repository_test

import (
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/testsupport"
)

// SeatPositions lists every seat of the trip with its position, front to
// back and left to right (2A before 10A: by number, not by string).
func TestTripRepo_SeatPositions(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trip := cat.Trip(t, cat.RouteAB, fixedNow.Add(24*time.Hour)) // 2-2, 10 rows

	got, err := repository.NewTripRepository(db).SeatPositions(ctx, trip.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 40 {
		t.Fatalf("seats = %d, want 40", len(got))
	}
	if got[0] != (repository.SeatPositionRow{SeatNo: "1A", RowNo: 1, ColNo: 0}) {
		t.Errorf("first = %+v, want 1A at row 1 col 0", got[0])
	}
	idx := map[string]int{}
	for i, s := range got {
		idx[s.SeatNo] = i
		if i > 0 && (s.RowNo < got[i-1].RowNo || s.RowNo == got[i-1].RowNo && s.ColNo <= got[i-1].ColNo) {
			t.Fatalf("not in row, col order at %d: %+v after %+v", i, s, got[i-1])
		}
	}
	if idx["2A"] > idx["10A"] {
		t.Error("10A sorts before 2A")
	}
}
