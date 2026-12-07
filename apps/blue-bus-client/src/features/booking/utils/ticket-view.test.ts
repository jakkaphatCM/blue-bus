import { describe, expect, it } from "vitest";
import {
  checkedInClock,
  initialTicketIndex,
  pdfErrorFrom,
  pdfFilename,
  ticketCards,
  ticketTone,
} from "./ticket-view";
import { roundTripTicketsFixture } from "./test-fixtures";

// Shaped like an AxiosError: axios' own guard checks `isAxiosError === true`.
function axiosError(response?: { status: number; data: unknown }) {
  return { isAxiosError: true, name: "AxiosError", message: "Request failed", response };
}

describe("ticketCards", () => {
  it("flattens a round trip by leg, then passenger position", () => {
    const cards = ticketCards(roundTripTicketsFixture());
    expect(cards).toHaveLength(4);
    expect(cards.map((c) => c.count)).toEqual([4, 4, 4, 4]);
    expect(cards.map((c) => c.index)).toEqual([1, 2, 3, 4]);
    expect(cards.map((c) => c.legIndex)).toEqual([0, 0, 1, 1]);
    expect(cards.map((c) => c.passengerName)).toEqual([
      "สมชาย ใจดี",
      "Jane Doe",
      "สมชาย ใจดี",
      "Jane Doe",
    ]);
    expect(cards[2]?.leg.trip.id).toBe("T2");
  });
});

describe("initialTicketIndex", () => {
  const cards = ticketCards(roundTripTicketsFixture());
  it("is 0 before the outbound departure", () => {
    expect(initialTicketIndex(cards, new Date("2026-12-02T00:00:00Z"))).toBe(0);
  });
  it("points at the return leg between the departures", () => {
    expect(initialTicketIndex(cards, new Date("2026-12-04T00:00:00Z"))).toBe(2);
  });
  it("is 0 after both departures", () => {
    expect(initialTicketIndex(cards, new Date("2026-12-06T00:00:00Z"))).toBe(0);
  });
  it("is 0 for no cards", () => {
    expect(initialTicketIndex([], new Date())).toBe(0);
  });
  it("ignores ticket statuses (outbound cancelled still opens at 0)", () => {
    const booking = roundTripTicketsFixture();
    booking.tickets = booking.tickets.map((t) =>
      t.legIndex === 0 && t.passengerPosition === 1
        ? { ...t, status: "cancelled", qrToken: null }
        : t,
    );
    const mixed = ticketCards(booking);
    expect(mixed).toHaveLength(4);
    expect(mixed.map((c) => c.index)).toEqual([1, 2, 3, 4]);
    expect(mixed.map((c) => c.count)).toEqual([4, 4, 4, 4]);
    expect(mixed.map((c) => c.ticket.id)).toEqual(
      ticketCards(roundTripTicketsFixture()).map((c) => c.ticket.id),
    );
    expect(initialTicketIndex(mixed, new Date("2026-12-02T00:00:00Z"))).toBe(0);
  });
});

describe("ticketTone", () => {
  it("maps every status", () => {
    expect(ticketTone("valid")).toBe("live");
    expect(ticketTone("used")).toBe("used");
    expect(ticketTone("cancelled")).toBe("off");
    expect(ticketTone("expired")).toBe("off");
  });
});

describe("pdfFilename", () => {
  it("prefixes the reference", () => {
    expect(pdfFilename("BX7K2M")).toBe("bluebus-BX7K2M.pdf");
  });
});

describe("pdfErrorFrom", () => {
  it("reads the code out of a blob body", async () => {
    const data = new Blob([
      JSON.stringify({ apiVersion: "1", error: { code: "TICKETS_NOT_AVAILABLE" } }),
    ]);
    const err = await pdfErrorFrom(axiosError({ status: 409, data }));
    expect(err).toEqual({ status: 409, code: "TICKETS_NOT_AVAILABLE", fields: [] });
  });
  it("falls back when the blob is not JSON", async () => {
    const err = await pdfErrorFrom(axiosError({ status: 502, data: new Blob(["<html>"]) }));
    expect(err).toEqual({ status: 0, code: "INTERNAL_SERVER_ERROR", fields: [] });
  });
  it("passes a network error through", async () => {
    expect(await pdfErrorFrom(axiosError())).toEqual({
      status: 0,
      code: "INTERNAL_SERVER_ERROR",
      fields: [],
    });
  });
  it("parses a non-blob body as usual", async () => {
    const err = await pdfErrorFrom(
      axiosError({ status: 404, data: { error: { code: "BOOKING_NOT_FOUND" } } }),
    );
    expect(err.code).toBe("BOOKING_NOT_FOUND");
  });
});

describe("checkedInClock", () => {
  const [valid, used] = roundTripTicketsFixture().tickets;
  if (!valid || used?.status !== "used") throw new Error("fixture shape changed");
  const at = "2026-12-06T23:42:00Z";

  it("shows the Bangkok clock of a used ticket's check-in", () => {
    expect(checkedInClock({ ...used, checkedInAt: at }, "th")).toBe("06:42");
    expect(checkedInClock({ ...used, checkedInAt: at }, "en")).toBe("06:42");
  });

  it("is null without a check-in time or for a ticket that is not used", () => {
    expect(checkedInClock({ ...used, checkedInAt: null }, "th")).toBeNull();
    expect(checkedInClock({ ...valid, checkedInAt: at }, "th")).toBeNull();
  });
});
