import { describe, expect, it } from "vitest";
import type { AdminRoute, AdminTrip } from "../types";
import {
  arrivesNextDay,
  changeFilters,
  changeProvince,
  msUntilBangkokMidnight,
  originProvinces,
  parseListQuery,
  routeOptions,
  routesOfProvince,
  shiftDate,
  statusChipOf,
  todayInBangkok,
  tripListHref,
} from "./trip-list";

const st = (province: string) => ({
  id: province,
  nameTh: "x",
  nameEn: null,
  province,
  provinceEn: null,
  address: "ถนนทดสอบ",
});
const route = (id: string, from: string, status: "active" | "inactive" = "active"): AdminRoute => ({
  id,
  origin: st(from),
  destination: st("ชลบุรี"),
  status,
  usable: status === "active",
});

describe("todayInBangkok", () => {
  it("uses the Bangkok date, not the UTC one", () => {
    expect(todayInBangkok(new Date("2026-12-05T18:30:00Z"))).toBe("2026-12-06");
    expect(todayInBangkok(new Date("2026-12-06T16:59:00Z"))).toBe("2026-12-06");
  });
});

describe("shiftDate", () => {
  it("steps across month and year ends", () => {
    expect(shiftDate("2026-12-31", 1)).toBe("2027-01-01");
    expect(shiftDate("2026-03-01", -1)).toBe("2026-02-28");
  });
});

describe("parseListQuery", () => {
  const today = "2026-12-06";
  it("defaults the date to today and drops blanks", () => {
    expect(parseListQuery({ province: " ", routeId: "" }, today)).toEqual({ date: today });
  });
  it("keeps a real date and refuses a malformed or impossible one", () => {
    expect(parseListQuery({ date: "2026-12-08" }, today).date).toBe("2026-12-08");
    expect(parseListQuery({ date: "2026-13-40" }, today).date).toBe(today);
    expect(parseListQuery({ date: "tomorrow" }, today).date).toBe(today);
  });
  it("accepts only known statuses", () => {
    expect(parseListQuery({ status: "cancelled" }, today).status).toBe("cancelled");
    expect(parseListQuery({ status: "open" }, today).status).toBeUndefined();
  });
});

describe("page in the URL", () => {
  const today = "2026-12-06";
  it("parses a positive integer page and drops everything else", () => {
    expect(parseListQuery({ page: "3" }, today).page).toBe(3);
    for (const bad of ["0", "-1", "x", "1.5", "", " ", "1e3", "9999999999"]) {
      expect(parseListQuery({ page: bad }, today).page).toBeUndefined();
    }
  });
  it("treats page 1 as no page", () => {
    expect(parseListQuery({ page: "1" }, today).page).toBeUndefined();
  });
  it("writes page only from the second page", () => {
    expect(tripListHref({ date: "2026-12-08", page: 2 })).toBe(
      "/admin/trips?date=2026-12-08&page=2",
    );
    expect(tripListHref({ date: "2026-12-08", page: 1 })).toBe("/admin/trips?date=2026-12-08");
    expect(tripListHref({ date: "2026-12-08", status: "cancelled", page: 3 })).toBe(
      "/admin/trips?date=2026-12-08&status=cancelled&page=3",
    );
  });
  it("goes back to page 1 when the date, province, route or status changes", () => {
    const q = { date: "2026-12-06", routeId: "a", page: 4 };
    expect(changeFilters(q, { date: "2026-12-07" })).toEqual({ date: "2026-12-07", routeId: "a" });
    expect(changeFilters(q, { status: "cancelled" })).toEqual({
      date: "2026-12-06",
      routeId: "a",
      status: "cancelled",
    });
    expect(changeFilters(q, { routeId: undefined })).toEqual({ date: "2026-12-06" });
  });
  it("goes back to page 1 when the province changes", () => {
    const routes = [route("a", "เชียงใหม่")];
    expect(
      changeProvince({ date: "2026-12-06", routeId: "a", page: 4 }, "เชียงใหม่", routes),
    ).toEqual({
      date: "2026-12-06",
      province: "เชียงใหม่",
      routeId: "a",
    });
  });
});

describe("perPage in the URL", () => {
  const today = "2026-12-06";
  it("accepts the offered sizes and omits the default", () => {
    for (const n of [10, 50, 100])
      expect(parseListQuery({ perPage: String(n) }, today).perPage).toBe(n);
    for (const bad of ["20", "0", "25", "x", "", "1000", "-10"]) {
      expect(parseListQuery({ perPage: bad }, today).perPage).toBeUndefined();
    }
  });
  it("writes perPage only when it is not 20", () => {
    expect(tripListHref({ date: "2026-12-08", perPage: 50, page: 2 })).toBe(
      "/admin/trips?date=2026-12-08&page=2&perPage=50",
    );
    expect(tripListHref({ date: "2026-12-08", perPage: 20 })).toBe("/admin/trips?date=2026-12-08");
  });
  it("resets to page 1 on a new size, and a filter change keeps the size", () => {
    const q = { date: "2026-12-06", perPage: 50, page: 3 };
    expect(changeFilters(q, { perPage: 10 })).toEqual({ date: "2026-12-06", perPage: 10 });
    expect(changeFilters(q, { status: "cancelled" })).toEqual({
      date: "2026-12-06",
      perPage: 50,
      status: "cancelled",
    });
    expect(changeProvince(q, "เชียงใหม่", [])).toEqual({
      date: "2026-12-06",
      province: "เชียงใหม่",
      perPage: 50,
    });
  });
});

describe("tripListHref", () => {
  it("lists only the filters that are set", () => {
    expect(tripListHref({ date: "2026-12-08", routeId: "r1" })).toBe(
      "/admin/trips?date=2026-12-08&routeId=r1",
    );
    expect(tripListHref({ date: "2026-12-08", province: "ชลบุรี", status: "scheduled" })).toBe(
      `/admin/trips?date=2026-12-08&province=${encodeURIComponent("ชลบุรี")}&status=scheduled`,
    );
  });
});

describe("provinces and routes", () => {
  const routes = [route("a", "เชียงใหม่"), route("b", "กรุงเทพมหานคร"), route("c", "เชียงใหม่")];
  it("lists origin provinces once, in Thai order", () => {
    expect(originProvinces(routes)).toEqual(["กรุงเทพมหานคร", "เชียงใหม่"]);
  });
  it("narrows routes to the province, or keeps all without one", () => {
    expect(routesOfProvince(routes, "เชียงใหม่").map((r) => r.id)).toEqual(["a", "c"]);
    expect(routesOfProvince(routes, undefined)).toHaveLength(3);
  });
  it("clears a route that does not start in the new province", () => {
    const q = { date: "2026-12-06", routeId: "a" };
    expect(changeProvince(q, "กรุงเทพมหานคร", routes)).toEqual({
      date: "2026-12-06",
      province: "กรุงเทพมหานคร",
    });
    expect(changeProvince(q, "เชียงใหม่", routes).routeId).toBe("a");
    expect(changeProvince(q, undefined, routes)).toEqual(q);
  });
});

const trip = (over: Partial<AdminTrip>): AdminTrip => ({
  id: "t",
  departureAt: "2026-12-06T13:00:00Z",
  arrivalAt: "2026-12-06T15:00:00Z",
  status: "scheduled",
  origin: st("a"),
  destination: st("b"),
  busPlate: "10-1 x",
  assignable: true,
  notAssignableReason: null,
  assigned: false,
  coveredByHomeStation: false,
  routeId: "r",
  price: "1.00",
  bookingOpen: true,
  seatsSold: 0,
  capacity: 40,
  scheduleId: null,
  scheduleOverride: false,
  overdue: false,
  ...over,
});

describe("statusChipOf", () => {
  it("reads a scheduled trip with booking closed as closed", () => {
    expect(statusChipOf(trip({}))).toBe("scheduled");
    expect(statusChipOf(trip({ bookingOpen: false }))).toBe("closed");
  });
  it("keeps the other statuses, whatever bookingOpen says", () => {
    expect(statusChipOf(trip({ status: "departed", bookingOpen: false }))).toBe("departed");
    expect(statusChipOf(trip({ status: "cancelled", bookingOpen: false }))).toBe("cancelled");
    expect(statusChipOf(trip({ status: "completed" }))).toBe("completed");
  });
});

describe("arrivesNextDay", () => {
  it("compares Bangkok dates", () => {
    expect(arrivesNextDay(trip({}))).toBe(false);
    // 20:00 Bangkok → 05:30 next day Bangkok
    expect(
      arrivesNextDay(
        trip({ departureAt: "2026-12-06T13:00:00Z", arrivalAt: "2026-12-06T22:30:00Z" }),
      ),
    ).toBe(true);
    // Same UTC day, but across Bangkok midnight
    expect(
      arrivesNextDay(
        trip({ departureAt: "2026-12-06T16:00:00Z", arrivalAt: "2026-12-06T18:00:00Z" }),
      ),
    ).toBe(true);
  });
});

describe("routeOptions", () => {
  const routes = [
    route("a", "เชียงใหม่"),
    route("b", "กรุงเทพมหานคร", "inactive"),
    route("c", "เชียงใหม่"),
    route("d", "กรุงเทพมหานคร"),
  ];

  it("groups by origin province, keeping the order inside a province", () => {
    const out = routeOptions(routes, "th");
    expect(out.map((o) => [o.group, o.value])).toEqual([
      ["กรุงเทพมหานคร", "b"],
      ["กรุงเทพมหานคร", "d"],
      ["เชียงใหม่", "a"],
      ["เชียงใหม่", "c"],
    ]);
  });
  it("shows the full route on the trigger and the origin's own name under its province", () => {
    const [first] = routeOptions([route("a", "เชียงใหม่")], "th");
    expect(first?.label).toBe("เชียงใหม่ (x) → ชลบุรี (x)");
    expect(first?.content).toBe("x → ชลบุรี (x)");
  });
  it("marks a route that cannot take a trip, only when asked", () => {
    const mark = (text: string) => `${text} (off)`;
    const marked = routeOptions(routes, "th", mark).find((o) => o.value === "b");
    expect(marked?.label).toBe("กรุงเทพมหานคร (x) → ชลบุรี (x) (off)");
    expect(marked?.content).toBe("x → ชลบุรี (x) (off)");
    expect(routeOptions(routes, "th").find((o) => o.value === "b")?.label).not.toContain("(off)");
  });
});

describe("msUntilBangkokMidnight", () => {
  it("counts to the next Bangkok midnight, 17:00 UTC", () => {
    expect(msUntilBangkokMidnight(new Date("2026-12-06T16:00:00Z"))).toBe(3_600_000);
    expect(msUntilBangkokMidnight(new Date("2026-12-06T10:00:00Z"))).toBe(7 * 3_600_000);
  });
  it("is a full day exactly at midnight, never zero", () => {
    expect(msUntilBangkokMidnight(new Date("2026-12-06T17:00:00Z"))).toBe(24 * 3_600_000);
  });
  it("steps the Bangkok calendar across a month and year end", () => {
    expect(msUntilBangkokMidnight(new Date("2026-12-31T16:59:30Z"))).toBe(30_000);
    expect(msUntilBangkokMidnight(new Date("2026-12-31T17:00:30Z"))).toBe(24 * 3_600_000 - 30_000);
  });
});
