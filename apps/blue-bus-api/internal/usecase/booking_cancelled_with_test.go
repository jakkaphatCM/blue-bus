package usecase

import (
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

func TestCancelledWithView(t *testing.T) {
	reason := func(r enums.CancellationReason) *enums.CancellationReason { return &r }
	self := models.Booking{ID: 1, PublicID: "B1", Reference: "YRQA53", OrderID: 7,
		Status: enums.BookingStatusCancelled, CancellationReason: reason(enums.CancellationReasonTripCancelled)}
	sibling := models.Booking{ID: 2, PublicID: "B2", Reference: "RJ33ZR", OrderID: 7,
		Status: enums.BookingStatusCancelled, CancellationReason: reason(enums.CancellationReasonTripCancelled)}
	otherOrder := models.Booking{ID: 3, PublicID: "B3", Reference: "ZZZZZZ", OrderID: 8}
	cancelledLeg := BookingListLegView{TripPublicID: "T2", TripCancelled: true}
	legs := map[uint][]BookingListLegView{
		1: {{TripPublicID: "T1"}},
		2: {cancelledLeg},
		3: {{TripPublicID: "T3", TripCancelled: true}},
	}
	all := []models.Booking{self, sibling, otherOrder}

	got := cancelledWithView(&self, false, all, legs)
	if got == nil || got.PublicID != "B2" || got.Reference != "RJ33ZR" || got.Leg != cancelledLeg {
		t.Fatalf("cancelled with its order = %+v, want RJ33ZR on T2", got)
	}

	customer := self
	customer.CancellationReason = reason(enums.CancellationReasonCustomer)
	confirmed := self
	confirmed.Status, confirmed.CancellationReason = enums.BookingStatusConfirmed, nil
	runningSibling := map[uint][]BookingListLegView{2: {{TripPublicID: "T2"}}}
	for name, v := range map[string]*CancelledWithView{
		"own trip cancelled": cancelledWithView(&self, true, all, legs),
		"customer cancel":    cancelledWithView(&customer, false, all, legs),
		"confirmed":          cancelledWithView(&confirmed, false, all, legs),
		"sibling trip runs":  cancelledWithView(&self, false, all, runningSibling),
		"no siblings":        cancelledWithView(&self, false, []models.Booking{self}, legs),
		"other order only":   cancelledWithView(&self, false, []models.Booking{self, otherOrder}, legs),
	} {
		if v != nil {
			t.Errorf("%s = %+v, want nil", name, v)
		}
	}
}
