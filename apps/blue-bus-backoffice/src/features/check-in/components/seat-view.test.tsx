// @vitest-environment jsdom
import { cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { NextIntlClientProvider } from "next-intl";
import { afterEach, describe, expect, it, vi } from "vitest";
import th from "../../../../messages/th.json";
import type { Manifest, ManifestRow } from "../types";
import { manifest, manifestRow, manifestRows } from "../utils/test-check-in";
import { SeatView, type SeatViewProps } from "./seat-view";

afterEach(cleanup);

function props(over: Partial<SeatViewProps> = {}): SeatViewProps {
  return {
    manifest: manifest(),
    viewerId: "01STAFF",
    canCheckIn: true,
    disabled: false,
    waiting: false,
    busyTicketId: null,
    onCheckIn: vi.fn(),
    ...over,
  };
}

function view(p: SeatViewProps) {
  return (
    <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
      <SeatView {...p} />
    </NextIntlClientProvider>
  );
}

describe("SeatView", () => {
  it("shows the counts by seat", () => {
    render(view(props()));
    const counts = screen.getByTestId("seat-counts");
    expect(counts.textContent).toContain("มาแล้ว 4");
    expect(counts.textContent).toContain("ยังไม่มา 2");
    expect(counts.textContent).toContain("ว่าง 34");
  });

  it("marks looks on seats", () => {
    render(view(props()));
    expect(screen.getByTestId("seat-view-1A").dataset.look).toBe("checkedIn");
    expect(screen.getByTestId("seat-view-1C").dataset.look).toBe("notArrived");
    expect(screen.getByTestId("seat-view-3A").dataset.look).toBe("empty");
    expect(screen.getByTestId("seat-view-1C").getAttribute("aria-label")).toBe("ที่นั่ง 1C ยังไม่มา");
  });

  it("empty seats are not buttons", () => {
    render(view(props()));
    expect(screen.getByTestId("seat-view-3A").tagName).toBe("SPAN");
    expect(screen.getByTestId("seat-view-1C").tagName).toBe("BUTTON");
  });

  it("opens and closes the card", async () => {
    render(view(props()));
    expect(screen.queryByTestId("seat-card")).toBeNull();
    await userEvent.click(screen.getByTestId("seat-view-1C"));
    const card = screen.getByTestId("seat-card");
    expect(card.textContent).toContain("John Carter");
    expect(card.textContent).toContain("P4D9TA");
    expect(screen.getByTestId("seat-view-1C").getAttribute("aria-expanded")).toBe("true");
    await userEvent.click(screen.getByTestId("seat-view-1C"));
    expect(screen.queryByTestId("seat-card")).toBeNull();
  });

  it("card button follows controls", async () => {
    const onCheckIn = vi.fn();
    const { rerender } = render(view(props({ onCheckIn })));
    await userEvent.click(screen.getByTestId("seat-view-1C"));
    const button = within(screen.getByTestId("seat-card")).getByRole("button", { name: "เช็กอิน" });
    expect(button).toHaveProperty("disabled", false);
    await userEvent.click(button);
    expect(onCheckIn).toHaveBeenCalledWith(expect.objectContaining({ ticketId: "01TICKET1C" }));

    rerender(view(props({ onCheckIn, disabled: true })));
    const card = screen.getByTestId("seat-card");
    expect(within(card).getByRole("button", { name: "เช็กอิน" })).toHaveProperty("disabled", true);
    expect(card.textContent).toContain("เปิดเช็กอิน 06:00");

    rerender(view(props({ onCheckIn, canCheckIn: false })));
    expect(
      within(screen.getByTestId("seat-card")).queryByRole("button", { name: "เช็กอิน" }),
    ).toBeNull();
  });

  it("a checked-in seat shows who checked them in, no button", async () => {
    render(view(props({ viewerId: "01OTHER" })));
    await userEvent.click(screen.getByTestId("seat-view-1A"));
    const card = screen.getByTestId("seat-card");
    expect(card.textContent).toContain("สมพร");
    expect(within(card).queryByRole("button", { name: "เช็กอิน" })).toBeNull();
  });

  it("selection survives a refetch", async () => {
    const { rerender } = render(view(props()));
    await userEvent.click(screen.getByTestId("seat-view-1C"));
    const rows: ManifestRow[] = manifestRows().map((r) =>
      r.seatNo === "1C" ? { ...r, checkIn: manifestRow().checkIn } : r,
    );
    const next: Manifest = manifest({ rows, checkedIn: 5 });
    rerender(view(props({ manifest: next })));
    expect(screen.getByTestId("seat-view-1C").dataset.look).toBe("checkedIn");
    const card = screen.getByTestId("seat-card");
    expect(card.textContent).toContain("John Carter");
    expect(within(card).queryByRole("button", { name: "เช็กอิน" })).toBeNull();
  });

  it("a seat with a cancelled-later passenger shows the marker", async () => {
    render(view(props()));
    await userEvent.click(screen.getByTestId("seat-view-10A"));
    expect(
      within(screen.getByTestId("seat-card")).getByTestId("booking-cancelled-later"),
    ).toBeTruthy();
  });

  it("names an empty seat as empty for screen readers", () => {
    render(view(props()));
    expect(screen.getByRole("img", { name: "ที่นั่ง 3A ว่าง" })).toBe(
      screen.getByTestId("seat-view-3A"),
    );
  });

  it("drops the selection when the seat's passenger leaves", async () => {
    const { rerender } = render(view(props()));
    await userEvent.click(screen.getByTestId("seat-view-1C"));
    const without = manifestRows().filter((r) => r.seatNo !== "1C");
    rerender(view(props({ manifest: manifest({ rows: without, total: 5 }) })));
    expect(screen.queryByTestId("seat-card")).toBeNull();
    // A new passenger on 1C later must not pop the card open by itself.
    rerender(view(props()));
    expect(screen.queryByTestId("seat-card")).toBeNull();
    expect(screen.getByTestId("seat-view-1C").getAttribute("aria-expanded")).toBe("false");
  });
});
