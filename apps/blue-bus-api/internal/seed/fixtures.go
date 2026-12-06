package seed

import (
	"errors"
	"fmt"
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// MaxDays is the largest trip window the seed accepts.
const MaxDays = 60

// ErrDaysOutOfRange is returned when days is outside 0..MaxDays.
var ErrDaysOutOfRange = errors.New("seed: days out of range")

// StationFixture is one demo station. Names do not repeat the city (the
// province says it), so two provinces may share a name such as "บขส. 2";
// a station is identified by (Province, NameTH), and fixtures refer to each
// other by Key.
type StationFixture struct {
	Key                               string // stable fixture key, never stored
	NameTH, NameEN, Province, Address string
	Active                            bool
	// FormerTH lists earlier name_th values in the same province. A row found
	// under one of them is renamed in place (same public ID), not duplicated.
	FormerTH []string
}

type BusFixture struct {
	Plate string
	// FormerPlates lists earlier plates. A bus found under one of them is
	// renamed in place (same ID, public ID and trips), not duplicated.
	FormerPlates []string
	Type         enums.BusType
	Layout       enums.LayoutTemplate
	Rows         int
	Active       bool
}

type Fare struct{ Standard, VIP decimal.Decimal }

// RoutePair names two stations by Key; both directions are created.
type RoutePair struct {
	A, B string
	Fare Fare
}

// Service is one daily departure each way on RoutePairs[Pair]. It becomes two
// slots (see Slots): A→B at OutDep with Buses[0], B→A at RetDep with the last
// bus.
type Service struct {
	Pair           int
	Type           enums.BusType
	OutDep, RetDep time.Duration // local time after Bangkok midnight
	Duration       time.Duration
	Buses          []string // plates
}

// Addresses are approximate demo data. Bangkok and Chiang Mai have several
// stations each, so the picker shows provinces with more than one station.
var Stations = []StationFixture{
	{Key: "bkk-mochit2", NameTH: "หมอชิต 2", NameEN: "Mo Chit 2", Province: "กรุงเทพมหานคร",
		Address: "999 ถนนกำแพงเพชร 2 แขวงจตุจักร เขตจตุจักร", Active: true, FormerTH: []string{"กรุงเทพฯ (หมอชิต 2)"}},
	{Key: "bkk-saitaimai", NameTH: "สายใต้ใหม่", NameEN: "Sai Tai Mai", Province: "กรุงเทพมหานคร",
		Address: "ถนนบรมราชชนนี แขวงฉิมพลี เขตตลิ่งชัน", Active: true},
	{Key: "bkk-ekkamai", NameTH: "เอกมัย", NameEN: "Ekkamai", Province: "กรุงเทพมหานคร",
		Address: "ถนนสุขุมวิท แขวงพระโขนงเหนือ เขตวัฒนา", Active: true},
	{Key: "cnx-arcade", NameTH: "อาเขต", NameEN: "Arcade", Province: "เชียงใหม่",
		Address: "ถนนมหิดล ตำบลช้างคลาน อำเภอเมืองเชียงใหม่", Active: true, FormerTH: []string{"เชียงใหม่ (อาเขต)"}},
	{Key: "cnx-changphueak", NameTH: "ช้างเผือก", NameEN: "Chang Phueak", Province: "เชียงใหม่",
		Address: "ถนนโชตนา ตำบลช้างเผือก อำเภอเมืองเชียงใหม่", Active: true},
	{Key: "kkc-t3", NameTH: "บขส. 3", NameEN: "Terminal 3", Province: "ขอนแก่น",
		Address: "ถนนมิตรภาพ ตำบลในเมือง อำเภอเมืองขอนแก่น", Active: true, FormerTH: []string{"ขอนแก่น (บขส. 3)"}},
	{Key: "hkt-t2", NameTH: "บขส. 2", NameEN: "Terminal 2", Province: "ภูเก็ต",
		Address: "ถนนเยาวราช ตำบลตลาดใหญ่ อำเภอเมืองภูเก็ต", Active: true, FormerTH: []string{"ภูเก็ต (บขส. 2)"}},
	{Key: "pattaya", NameTH: "พัทยา", NameEN: "Pattaya", Province: "ชลบุรี",
		Address: "ถนนสุขุมวิท ตำบลหนองปรือ อำเภอบางละมุง", Active: true},
	{Key: "cei-t2", NameTH: "บขส. 2", NameEN: "Terminal 2", Province: "เชียงราย",
		Address: "ถนนพหลโยธิน ตำบลรอบเวียง อำเภอเมืองเชียงราย", Active: true, FormerTH: []string{"เชียงราย (บขส. 2)"}},
	{Key: "phayao", NameTH: "บขส. 1", NameEN: "Terminal 1", Province: "พะเยา",
		Address: "ถนนพหลโยธิน ตำบลเวียง อำเภอเมืองพะเยา", Active: true, FormerTH: []string{"พะเยา", "บขส. พะเยา"}},
	{Key: "kor-t2", NameTH: "บขส. 2", NameEN: "Terminal 2", Province: "นครราชสีมา",
		Address: "ถนนมิตรภาพ ตำบลในเมือง อำเภอเมืองนครราชสีมา", Active: false, FormerTH: []string{"นครราชสีมา (บขส. 2)"}},
}

func std(n int) string { return fmt.Sprintf("10-%d กรุงเทพมหานคร", 1000+n) }

// vip plates are in the fixed-route class 11-11NN; older databases still hold
// them under the non-fixed-route class 30-30NN (vipFormer).
func vip(n int) string { return fmt.Sprintf("11-%d กรุงเทพมหานคร", 1100+n) }
func vipFormer(n int) string {
	return fmt.Sprintf("30-%d กรุงเทพมหานคร", 3000+n)
}

func stdBus(n int, active bool) BusFixture {
	return BusFixture{Plate: std(n), Type: enums.BusTypeStandard, Layout: enums.Layout22, Rows: 10, Active: active}
}

func vipBus(n int) BusFixture {
	return BusFixture{Plate: vip(n), FormerPlates: []string{vipFormer(n)}, Type: enums.BusTypeVIP,
		Layout: enums.Layout21, Rows: 8, Active: true}
}

// 20 standard (std(15) inactive and unused) and 15 VIP buses. Buses added
// later continue the numbering, so existing plates never change meaning.
var Buses = func() []BusFixture {
	var out []BusFixture
	for n := 1; n <= 20; n++ {
		out = append(out, stdBus(n, n != 15))
	}
	for n := 1; n <= 15; n++ {
		out = append(out, vipBus(n))
	}
	return out
}()

func fare(std, vip string) Fare {
	return Fare{decimal.RequireFromString(std), decimal.RequireFromString(vip)}
}

var RoutePairs = []RoutePair{
	{"bkk-mochit2", "cnx-arcade", fare("550.00", "850.00")},
	{"bkk-mochit2", "kkc-t3", fare("380.00", "560.00")},
	{"bkk-mochit2", "hkt-t2", fare("750.00", "1050.00")},
	{"bkk-mochit2", "pattaya", fare("130.00", "180.00")},
	{"bkk-mochit2", "cei-t2", fare("620.00", "950.00")},
	{"bkk-mochit2", "phayao", fare("580.00", "880.00")},
	{"cnx-arcade", "cei-t2", fare("170.00", "250.00")},
	{"bkk-saitaimai", "hkt-t2", fare("720.00", "1000.00")},
	{"bkk-ekkamai", "pattaya", fare("120.00", "170.00")},
	{"cnx-changphueak", "cei-t2", fare("160.00", "240.00")},
}

// ClosedService indexes the service whose A→B trips the seed closes to
// booking on every date where DayNumber%7 == 0.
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
	{7, enums.BusTypeStandard, at(18, 30), at(18, 30), 12 * h, []string{std(16), std(17)}},
	{7, enums.BusTypeVIP, at(20, 0), at(20, 0), 12 * h, []string{vip(13), vip(14)}},
	{8, enums.BusTypeStandard, at(7, 0), at(11, 0), 2*h + hm, []string{std(18)}},
	{8, enums.BusTypeStandard, at(13, 0), at(17, 0), 2*h + hm, []string{std(19)}},
	{9, enums.BusTypeStandard, at(8, 0), at(12, 30), 3 * h, []string{std(20)}},
	{9, enums.BusTypeVIP, at(14, 0), at(18, 0), 3 * h, []string{vip(15)}},
}
