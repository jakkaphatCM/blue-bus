import { describe, expect, it } from "vitest";
import {
  activeFilterCount,
  bookingFiltersToQuery,
  bookingListHref,
  FILTERS_OFF,
  isFiltered,
  parseBookingFilters,
  withFilters,
} from "./filters";

const EMPTY = {
  q: "",
  status: null,
  paymentStatus: null,
  tripId: null,
  from: null,
  to: null,
  page: 1,
};

describe("parseBookingFilters", () => {
  it("round-trips a full query", () => {
    const query =
      "q=%E0%B8%AA%E0%B8%A1%E0%B8%8A%E0%B8%B2%E0%B8%A2&status=confirmed&from=2026-12-12&to=2026-12-18&page=2";
    const params = Object.fromEntries(new URLSearchParams(query));
    const filters = parseBookingFilters(params);
    expect(filters).toEqual({
      ...EMPTY,
      q: "สมชาย",
      status: "confirmed",
      from: "2026-12-12",
      to: "2026-12-18",
      page: 2,
    });
    expect(bookingFiltersToQuery(filters).toString()).toBe(query);
  });

  it("turns bad values into null and page 1", () => {
    const f = parseBookingFilters({
      status: "x",
      paymentStatus: "nope",
      from: "2026-13-40",
      to: "tomorrow",
      page: "0",
    });
    expect(f).toEqual(EMPTY);
    expect(parseBookingFilters({ page: "abc" }).page).toBe(1);
    expect(parseBookingFilters({ page: "1.5" }).page).toBe(1);
  });

  it("keeps from after to and lets the API refuse it", () => {
    const f = parseBookingFilters({ from: "2026-12-18", to: "2026-12-12" });
    expect(f.from).toBe("2026-12-18");
    expect(f.to).toBe("2026-12-12");
  });

  it("takes the first of a repeated parameter and trims the search", () => {
    const f = parseBookingFilters({ status: ["cancelled", "expired"], q: ["  K7M2QX  "] });
    expect(f.status).toBe("cancelled");
    expect(f.q).toBe("K7M2QX");
  });

  it("cuts the search at 100 characters", () => {
    expect(Array.from(parseBookingFilters({ q: "ก".repeat(150) }).q)).toHaveLength(100);
  });
});

describe("bookingFiltersToQuery", () => {
  it("omits empty values and page 1", () => {
    expect(bookingFiltersToQuery(EMPTY).toString()).toBe("");
    expect(bookingFiltersToQuery({ ...EMPTY, q: "  ", tripId: "T1" }).toString()).toBe("tripId=T1");
  });
});

describe("activeFilterCount", () => {
  it("counts the panel filters, not the search or the page", () => {
    expect(activeFilterCount({ ...EMPTY, q: "x", page: 3 })).toBe(0);
    expect(
      activeFilterCount({
        ...EMPTY,
        status: "expired",
        paymentStatus: "failed",
        from: "2026-12-12",
      }),
    ).toBe(3);
  });
});

describe("bookingListHref", () => {
  it("is the bare list path with no filters", () => {
    expect(bookingListHref(EMPTY)).toBe("/admin/bookings");
  });
  it("carries the filters and the page in the query", () => {
    expect(bookingListHref({ ...EMPTY, status: "expired", page: 3 })).toBe(
      "/admin/bookings?status=expired&page=3",
    );
  });
});

describe("withFilters", () => {
  it("applies the change and goes back to page 1", () => {
    expect(withFilters({ ...EMPTY, q: "a", page: 4 }, { paymentStatus: "refunded" })).toEqual({
      ...EMPTY,
      q: "a",
      paymentStatus: "refunded",
    });
  });
});

describe("FILTERS_OFF", () => {
  it("drops every filter and the page but keeps the search", () => {
    const all = {
      q: "สมชาย",
      status: "confirmed" as const,
      paymentStatus: "succeeded" as const,
      tripId: "t1",
      from: "2026-12-12",
      to: "2026-12-18",
      page: 2,
    };
    expect(withFilters(all, FILTERS_OFF)).toEqual({ ...EMPTY, q: "สมชาย" });
  });
});

describe("isFiltered", () => {
  it("is false with nothing set", () => {
    expect(isFiltered(EMPTY)).toBe(false);
  });
  it("counts the search as well as the filters, never the page", () => {
    expect(isFiltered({ ...EMPTY, q: "BX7K2M" })).toBe(true);
    expect(isFiltered({ ...EMPTY, to: "2026-12-18" })).toBe(true);
    expect(isFiltered({ ...EMPTY, page: 3 })).toBe(false);
  });
});
