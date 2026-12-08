import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Hold } from "@/types/hold";
import type { TripSummary } from "@/types/trip";
import { createHold, fetchCurrentHold } from "./reservations";

const { get, post } = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn() }));
vi.mock("@/service/api", () => ({ api: { get, post } }));

const TRIP: TripSummary = {
  id: "T1",
  departureAt: "2026-12-02T13:00:00Z",
  arrivalAt: "2026-12-02T23:00:00Z",
  price: "550.00",
  busType: "standard",
  layout: "2-2",
  origin: { id: "S1", nameTh: "หมอชิต 2", nameEn: null, province: "กรุงเทพมหานคร" },
  destination: { id: "S2", nameTh: "อาเขต", nameEn: null, province: "เชียงใหม่" },
  seatsLeft: 4,
  capacity: 4,
};

const HOLD: Hold = {
  id: "H1",
  expiresAt: "2026-12-02T10:10:00Z",
  serverTime: "2026-12-02T10:00:00Z",
  legs: [{ trip: TRIP, seatNos: ["6A", "6B"], price: "550.00", subtotal: "1100.00" }],
  total: "1100.00",
};

function envelope<T>(kind: string, item: T) {
  return { data: { apiVersion: "1.0.0", data: { kind, item } } };
}

beforeEach(() => {
  get.mockReset();
  post.mockReset();
});

describe("reservations api", () => {
  it("creates a one-leg hold", async () => {
    post.mockResolvedValue(envelope("hold", HOLD));
    await expect(createHold([{ tripId: "T1", seatNos: ["6A", "6B"] }])).resolves.toEqual(HOLD);
    expect(post).toHaveBeenCalledWith("/api/v1/holds", {
      legs: [{ tripId: "T1", seatNos: ["6A", "6B"] }],
    });
  });

  it("names the pending booking to replace when asked", async () => {
    post.mockResolvedValue(envelope("hold", HOLD));
    await createHold([{ tripId: "T1", seatNos: ["6A"] }], "B1");
    expect(post).toHaveBeenCalledWith("/api/v1/holds", {
      legs: [{ tripId: "T1", seatNos: ["6A"] }],
      replaceBookingId: "B1",
    });
  });

  it("returns the current hold", async () => {
    get.mockResolvedValue(envelope("hold.current", { hold: HOLD }));
    await expect(fetchCurrentHold()).resolves.toEqual(HOLD);
    expect(get).toHaveBeenCalledWith("/api/v1/holds/current");
  });

  it("returns null when there is no current hold", async () => {
    get.mockResolvedValue(envelope("hold.current", { hold: null }));
    await expect(fetchCurrentHold()).resolves.toBeNull();
  });

  it("propagates an API error", async () => {
    post.mockRejectedValue(new Error("409"));
    await expect(createHold([{ tripId: "T1", seatNos: ["6A"] }])).rejects.toThrow("409");
  });
});
