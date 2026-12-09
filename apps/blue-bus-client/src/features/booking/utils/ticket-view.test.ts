import { describe, expect, it } from "vitest";
import { checkedInClock, pdfErrorFrom, pdfFilename, ticketCards, ticketTone } from "./ticket-view";
import { paidBookingFixture } from "./test-fixtures";

// Shaped like an AxiosError: axios' own guard checks `isAxiosError === true`.
function axiosError(response?: { status: number; data: unknown }) {
  return { isAxiosError: true, name: "AxiosError", message: "Request failed", response };
}

describe("ticketCards", () => {
  it("lists the booking's one trip by passenger position, with no leg", () => {
    const booking = paidBookingFixture();
    const cards = ticketCards({ ...booking, tickets: [...booking.tickets].reverse() });
    expect(cards.map((c) => c.ticket.id)).toEqual(["K1", "K2"]);
    expect(cards.map((c) => c.index)).toEqual([1, 2]);
    expect(cards.map((c) => c.count)).toEqual([2, 2]);
    expect(cards.map((c) => c.passengerName)).toEqual(["สมชาย ใจดี", "Jane Doe"]);
    expect(cards.every((c) => c.leg.trip.id === "T1")).toBe(true);
    expect(cards[0]).not.toHaveProperty("legIndex");
  });

  it("is empty without tickets", () => {
    expect(ticketCards({ ...paidBookingFixture(), tickets: [] })).toEqual([]);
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
  const [valid, used] = paidBookingFixture().tickets;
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
