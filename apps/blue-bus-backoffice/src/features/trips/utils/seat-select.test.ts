import { describe, expect, it } from "vitest";
import {
  blockFailureSeats,
  pruneSelection,
  selectionActions,
  seatCounts,
  seatWriteFailureText,
  sortSeatNos,
  toggleSeat,
} from "./seat-select";
import { seat, seatMap } from "./test-seat-map";
import { tTh } from "./test-translate";

// Shaped like an AxiosError: axios' own guard checks `isAxiosError === true`.
function apiError(status: number, error: unknown) {
  return {
    isAxiosError: true,
    name: "AxiosError",
    message: "Request failed",
    response: { status, data: { apiVersion: "1.0.0", error } },
  };
}

describe("toggleSeat", () => {
  it("toggles an available seat in and out", () => {
    const on = toggleSeat(new Set(), seat("7A"), true);
    expect([...on]).toEqual(["7A"]);
    expect([...toggleSeat(on, seat("7A"), true)]).toEqual([]);
  });

  it("toggles a blocked seat", () => {
    expect([...toggleSeat(new Set(), seat("8A", { state: "blocked" }), true)]).toEqual(["8A"]);
  });

  it("ignores a booked seat and a held seat", () => {
    const none = new Set<string>();
    expect(toggleSeat(none, seat("8B", { state: "booked" }), true)).toBe(none);
    expect(toggleSeat(none, seat("7C", { state: "held" }), true)).toBe(none);
  });

  it("is a no-op when the map is not editable", () => {
    const none = new Set<string>();
    expect(toggleSeat(none, seat("7A"), false)).toBe(none);
  });
});

describe("selectionActions", () => {
  it("splits the selection into seats to block and seats to unblock", () => {
    expect(selectionActions(new Set(["8A", "7A"]), seatMap())).toEqual({
      block: ["7A"],
      unblock: ["8A"],
    });
  });

  it("drops a seat whose state changed after a refetch", () => {
    const after = seatMap({ "7A": { state: "held" } });
    expect(selectionActions(new Set(["7A", "8A"]), after)).toEqual({
      block: [],
      unblock: ["8A"],
    });
  });

  it("drops a seat that is no longer on the map", () => {
    expect(selectionActions(new Set(["9A"]), seatMap())).toEqual({ block: [], unblock: [] });
  });

  it("lists seats in seat order, not string order", () => {
    const map = seatMap();
    map.seats.push(seat("10A"), seat("2A"));
    expect(selectionActions(new Set(["10A", "7B", "2A", "7A"]), map).block).toEqual([
      "2A",
      "7A",
      "7B",
      "10A",
    ]);
  });
});

describe("sortSeatNos", () => {
  it("orders by row number, then letter", () => {
    expect(sortSeatNos(["10A", "2B", "2A", "1D"])).toEqual(["1D", "2A", "2B", "10A"]);
  });
});

describe("seatCounts", () => {
  it("counts sold, awaiting payment, customer holds, blocked and free like the API", () => {
    expect(seatCounts(seatMap())).toEqual({ sold: 1, pending: 1, held: 1, blocked: 1, free: 2 });
  });
});

describe("blockFailureSeats", () => {
  it("reads the seats of a SEATS_UNAVAILABLE refusal, in seat order", () => {
    const error = apiError(409, {
      code: "SEATS_UNAVAILABLE",
      message: "seats unavailable",
      fields: [
        {
          field: "seatNos",
          code: "SEATS_UNAVAILABLE",
          params: { tripId: "T1", seatNos: ["10A", "7A"] },
        },
      ],
    });
    expect(blockFailureSeats(error)).toEqual(["7A", "10A"]);
  });

  it("gives the single seat of the mockup's refusal", () => {
    const error = apiError(409, {
      code: "SEATS_UNAVAILABLE",
      fields: [{ field: "seatNos", code: "SEATS_UNAVAILABLE", params: { seatNos: ["7A"] } }],
    });
    expect(blockFailureSeats(error)).toEqual(["7A"]);
  });

  it("is null for another code", () => {
    expect(blockFailureSeats(apiError(409, { code: "TRIP_NOT_EDITABLE" }))).toBeNull();
  });

  it("is null when the refusal names no seats", () => {
    expect(blockFailureSeats(apiError(409, { code: "SEATS_UNAVAILABLE" }))).toBeNull();
  });

  it("is null for a network error", () => {
    expect(blockFailureSeats(new Error("Network Error"))).toBeNull();
  });
});

describe("seatWriteFailureText", () => {
  it("names the refused seats (S3)", () => {
    const error = apiError(409, {
      code: "SEATS_UNAVAILABLE",
      fields: [{ field: "seatNos", code: "SEATS_UNAVAILABLE", params: { seatNos: ["7A"] } }],
    });
    expect(seatWriteFailureText(error, tTh)).toBe(
      "บล็อกไม่ได้: ที่นั่ง 7A มีลูกค้ากำลังเลือกหรือจองแล้ว ยังไม่ได้บล็อกที่ใดเลย ลองเลือกใหม่",
    );
  });

  it("translates another code", () => {
    expect(seatWriteFailureText(apiError(409, { code: "TRIP_NOT_EDITABLE" }), tTh)).toBe(
      tTh("errors.TRIP_NOT_EDITABLE"),
    );
  });

  it("translates the field code of a validation failure", () => {
    const error = apiError(422, {
      code: "VALIDATION_FAILED",
      fields: [{ field: "seatNos", code: "UNKNOWN_SEAT", params: { seatNos: ["9Z"] } }],
    });
    expect(seatWriteFailureText(error, tTh)).toBe(tTh("fieldErrors.UNKNOWN_SEAT"));
  });
});

describe("pruneSelection", () => {
  it("keeps free and blocked seats and drops seats a customer took or that vanished", () => {
    const map = seatMap({ "7A": { state: "booked" } });
    const next = pruneSelection(new Set(["7A", "7B", "7C", "8A", "9Z"]), map);
    expect([...next].sort()).toEqual(["7B", "8A"]);
  });

  it("returns the same set when nothing drops, so state does not churn", () => {
    const selected = new Set(["7A", "8A"]);
    expect(pruneSelection(selected, seatMap())).toBe(selected);
  });
});
