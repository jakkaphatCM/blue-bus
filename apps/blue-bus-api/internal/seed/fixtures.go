package seed

import (
	"fmt"
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// Addresses are approximate demo data.
var Stations = []StationFixture{
	{"กรุงเทพฯ (หมอชิต 2)", "Bangkok (Mo Chit 2)", "กรุงเทพมหานคร", "999 ถนนกำแพงเพชร 2 แขวงจตุจักร เขตจตุจักร", true},
	{"เชียงใหม่ (อาเขต)", "Chiang Mai (Arcade)", "เชียงใหม่", "ถนนมหิดล ตำบลช้างคลาน อำเภอเมืองเชียงใหม่", true},
	{"ขอนแก่น (บขส. 3)", "Khon Kaen (Terminal 3)", "ขอนแก่น", "ถนนมิตรภาพ ตำบลในเมือง อำเภอเมืองขอนแก่น", true},
	{"ภูเก็ต (บขส. 2)", "Phuket (Terminal 2)", "ภูเก็ต", "ถนนเยาวราช ตำบลตลาดใหญ่ อำเภอเมืองภูเก็ต", true},
	{"พัทยา", "Pattaya", "ชลบุรี", "ถนนสุขุมวิท ตำบลหนองปรือ อำเภอบางละมุง", true},
	{"เชียงราย (บขส. 2)", "Chiang Rai (Terminal 2)", "เชียงราย", "ถนนพหลโยธิน ตำบลรอบเวียง อำเภอเมืองเชียงราย", true},
	{"พะเยา", "Phayao", "พะเยา", "ถนนพหลโยธิน ตำบลเวียง อำเภอเมืองพะเยา", true},
	{"นครราชสีมา (บขส. 2)", "Nakhon Ratchasima (Terminal 2)", "นครราชสีมา", "ถนนมิตรภาพ ตำบลในเมือง อำเภอเมืองนครราชสีมา", false},
}

func std(n int) string { return fmt.Sprintf("10-%d กรุงเทพมหานคร", 1000+n) }
func vip(n int) string { return fmt.Sprintf("30-%d กรุงเทพมหานคร", 3000+n) }

func stdBus(n int, active bool) BusFixture {
	return BusFixture{std(n), enums.BusTypeStandard, enums.Layout22, 10, active}
}

func vipBus(n int) BusFixture {
	return BusFixture{vip(n), enums.BusTypeVIP, enums.Layout21, 8, true}
}

// 15 standard (the last one inactive and unused) and 12 VIP buses.
var Buses = func() []BusFixture {
	var out []BusFixture
	for n := 1; n <= 15; n++ {
		out = append(out, stdBus(n, n != 15))
	}
	for n := 1; n <= 12; n++ {
		out = append(out, vipBus(n))
	}
	return out
}()

func fare(std, vip string) Fare {
	return Fare{decimal.RequireFromString(std), decimal.RequireFromString(vip)}
}

var RoutePairs = []RoutePair{
	{"กรุงเทพฯ (หมอชิต 2)", "เชียงใหม่ (อาเขต)", fare("550.00", "850.00")},
	{"กรุงเทพฯ (หมอชิต 2)", "ขอนแก่น (บขส. 3)", fare("380.00", "560.00")},
	{"กรุงเทพฯ (หมอชิต 2)", "ภูเก็ต (บขส. 2)", fare("750.00", "1050.00")},
	{"กรุงเทพฯ (หมอชิต 2)", "พัทยา", fare("130.00", "180.00")},
	{"กรุงเทพฯ (หมอชิต 2)", "เชียงราย (บขส. 2)", fare("620.00", "950.00")},
	{"กรุงเทพฯ (หมอชิต 2)", "พะเยา", fare("580.00", "880.00")},
	{"เชียงใหม่ (อาเขต)", "เชียงราย (บขส. 2)", fare("170.00", "250.00")},
}

// ClosedService indexes the service whose A→B trip is created with
// BookingOpen=false on every date where DayNumber%7 == 0.
var ClosedService = 7

const (
	h  = time.Hour
	hm = 30 * time.Minute
)

func at(hours int, mins int) time.Duration {
	return time.Duration(hours)*h + time.Duration(mins)*time.Minute
}

var Services = []Service{
	{0, enums.BusTypeStandard, at(8, 0), at(8, 0), 10 * h, []string{std(1), std(2)}},
	{0, enums.BusTypeStandard, at(20, 0), at(20, 0), 10 * h, []string{std(3), std(4)}},
	{0, enums.BusTypeVIP, at(21, 0), at(21, 0), 10 * h, []string{vip(1), vip(2)}},
	{1, enums.BusTypeStandard, at(7, 0), at(15, 0), 6*h + hm, []string{std(5)}},
	{1, enums.BusTypeVIP, at(22, 0), at(22, 0), 6*h + hm, []string{vip(3), vip(4)}},
	{2, enums.BusTypeStandard, at(18, 0), at(18, 0), 12 * h, []string{std(6), std(7)}},
	{2, enums.BusTypeVIP, at(19, 30), at(19, 30), 12 * h, []string{vip(5), vip(6)}},
	{3, enums.BusTypeStandard, at(6, 0), at(10, 0), 2*h + hm, []string{std(8)}},
	{3, enums.BusTypeStandard, at(9, 0), at(13, 0), 2*h + hm, []string{std(9)}},
	{3, enums.BusTypeVIP, at(12, 0), at(16, 0), 2*h + hm, []string{vip(7)}},
	{3, enums.BusTypeStandard, at(15, 0), at(19, 0), 2*h + hm, []string{std(10)}},
	{4, enums.BusTypeStandard, at(19, 0), at(19, 0), 11*h + hm, []string{std(11), std(12)}},
	{4, enums.BusTypeVIP, at(20, 30), at(20, 30), 11*h + hm, []string{vip(8), vip(9)}},
	{5, enums.BusTypeVIP, at(20, 0), at(20, 0), 10*h + hm, []string{vip(10), vip(11)}},
	{6, enums.BusTypeStandard, at(7, 0), at(11, 0), 3 * h, []string{std(13)}},
	{6, enums.BusTypeStandard, at(10, 30), at(15, 0), 3 * h, []string{std(14)}},
	{6, enums.BusTypeVIP, at(13, 0), at(17, 0), 3 * h, []string{vip(12)}},
}
