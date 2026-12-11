import { describe, expect, it } from "vitest";
import { bookingListLink, dashboardHref } from "./links";

describe("bookingListLink", () => {
  it("puts status, from, to in that order", () => {
    expect(bookingListLink({ from: "2026-12-11", to: "2026-12-17" }, "confirmed")).toBe(
      "/admin/bookings?status=confirmed&from=2026-12-11&to=2026-12-17",
    );
  });

  it("leaves status out for the total", () => {
    expect(bookingListLink({ from: "2026-12-11", to: "2026-12-17" })).toBe(
      "/admin/bookings?from=2026-12-11&to=2026-12-17",
    );
  });
});

describe("dashboardHref", () => {
  it("is /admin for today", () => {
    expect(dashboardHref({ from: "2026-12-11", to: "2026-12-11" }, "2026-12-11")).toBe("/admin");
  });

  it("keeps the range otherwise", () => {
    expect(dashboardHref({ from: "2026-12-11", to: "2026-12-17" }, "2026-12-11")).toBe(
      "/admin?from=2026-12-11&to=2026-12-17",
    );
  });
});
