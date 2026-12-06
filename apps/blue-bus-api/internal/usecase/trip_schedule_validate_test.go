package usecase

import (
	"slices"
	"testing"
)

func TestValidateScheduleInput(t *testing.T) {
	const route = "01JDX3M8Q5Z7K2V9W4Y6T1R0PA"
	on := true
	base := func() ScheduleInput {
		return ScheduleInput{
			RouteID: route, DepartureTime: "08:00", DurationMinutes: 120, Weekdays: []int{1, 3},
			BusID: "01JDX3M8Q5Z7K2V9W4Y6T1R0PB", Price: "850.00", Active: &on,
		}
	}
	tests := []struct {
		name      string
		edit      func(*ScheduleInput)
		slotRoute string // "" validates a create
		field     string
		code      string
	}{
		{"missing active", func(in *ScheduleInput) { in.Active = nil }, "", "active", "REQUIRED"},
		{"missing route on create", func(in *ScheduleInput) { in.RouteID = "" }, "", "routeId", "REQUIRED"},
		{"missing bus", func(in *ScheduleInput) { in.BusID = "" }, "", "busId", "REQUIRED"},
		{"missing departure", func(in *ScheduleInput) { in.DepartureTime = "" }, "", "departureTime", "REQUIRED"},
		{"one-digit hour", func(in *ScheduleInput) { in.DepartureTime = "8:00" }, "", "departureTime", "INVALID_VALUE"},
		{"seconds", func(in *ScheduleInput) { in.DepartureTime = "08:00:00" }, "", "departureTime", "INVALID_VALUE"},
		{"hour 24", func(in *ScheduleInput) { in.DepartureTime = "24:00" }, "", "departureTime", "INVALID_VALUE"},
		{"duration 0", func(in *ScheduleInput) { in.DurationMinutes = 0 }, "", "durationMinutes", "INVALID_VALUE"},
		{"duration 1440", func(in *ScheduleInput) { in.DurationMinutes = 1440 }, "", "durationMinutes", "INVALID_VALUE"},
		{"no weekdays", func(in *ScheduleInput) { in.Weekdays = []int{} }, "", "weekdays", "REQUIRED"},
		{"weekday 0", func(in *ScheduleInput) { in.Weekdays = []int{0} }, "", "weekdays", "INVALID_VALUE"},
		{"duplicate weekday", func(in *ScheduleInput) { in.Weekdays = []int{2, 2} }, "", "weekdays", "INVALID_VALUE"},
		{"missing price", func(in *ScheduleInput) { in.Price = "" }, "", "price", "REQUIRED"},
		{"price 0", func(in *ScheduleInput) { in.Price = "0" }, "", "price", "INVALID_VALUE"},
		{"price -1", func(in *ScheduleInput) { in.Price = "-1" }, "", "price", "INVALID_VALUE"},
		{"price 3 decimals", func(in *ScheduleInput) { in.Price = "1.234" }, "", "price", "INVALID_VALUE"},
		{"price abc", func(in *ScheduleInput) { in.Price = "abc" }, "", "price", "INVALID_VALUE"},
		{"price too big", func(in *ScheduleInput) { in.Price = "100000000.00" }, "", "price", "INVALID_VALUE"},
		{"other route on update", func(in *ScheduleInput) { in.RouteID = "01JDX3M8Q5Z7K2V9W4Y6T1R0PC" }, route, "routeId", "INVALID_VALUE"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := base()
			tt.edit(&in)
			_, err := validateScheduleInput(in, tt.slotRoute)
			ae := asAppError(t, err)
			if ae.Code != "VALIDATION_FAILED" || len(ae.Fields) != 1 ||
				ae.Fields[0].Field != tt.field || ae.Fields[0].Code != tt.code {
				t.Fatalf("err = %s %+v, want %s %s", ae.Code, ae.Fields, tt.field, tt.code)
			}
		})
	}

	t.Run("valid create", func(t *testing.T) {
		in := base()
		in.Price = "850"
		in.DepartureTime = "23:59"
		in.DurationMinutes = 1439
		in.Weekdays = []int{7, 1}
		got, err := validateScheduleInput(in, "")
		if err != nil {
			t.Fatal(err)
		}
		if got.price.StringFixed(2) != "850.00" || !got.active {
			t.Errorf("price, active = %s, %v", got.price.StringFixed(2), got.active)
		}
		if got.slot.DepartureMinute != 23*60+59 || got.slot.DurationMinutes != 1439 ||
			!slices.Equal(got.slot.Weekdays.ISO(), []int{1, 7}) {
			t.Errorf("slot = %+v", got.slot)
		}
	})
	t.Run("update without route or with the same route", func(t *testing.T) {
		in := base()
		in.RouteID = ""
		if _, err := validateScheduleInput(in, route); err != nil {
			t.Fatalf("no routeId: %v", err)
		}
		if _, err := validateScheduleInput(base(), route); err != nil {
			t.Fatalf("same routeId: %v", err)
		}
	})
	t.Run("collects every field", func(t *testing.T) {
		_, err := validateScheduleInput(ScheduleInput{}, "")
		ae := asAppError(t, err)
		var got []string
		for _, f := range ae.Fields {
			got = append(got, f.Field)
		}
		want := []string{"routeId", "departureTime", "durationMinutes", "weekdays", "busId", "price", "active"}
		if !slices.Equal(got, want) {
			t.Fatalf("fields = %v, want %v", got, want)
		}
	})
}
