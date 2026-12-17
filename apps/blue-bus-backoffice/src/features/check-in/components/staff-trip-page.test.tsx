import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { beforeEach, describe, expect, it, vi } from "vitest";
import th from "../../../../messages/th.json";
import { AbilityProvider, defineRulesFor } from "@/lib/casl";
import { manifest, verdict } from "../utils/test-check-in";
import type { CheckInHistoryItem } from "../types";

const hooks = vi.hoisted(() => ({
  manifest: vi.fn(),
  history: vi.fn(),
  checkIn: vi.fn(),
}));

vi.mock("../api/use-check-in", () => ({
  MANIFEST_REFETCH_MS: 10_000,
  useManifest: hooks.manifest,
  useCheckInHistory: hooks.history,
  useCheckIn: hooks.checkIn,
  useLookup: () => ({ mutate: vi.fn() }),
}));

import { StaffTripBody, StaffTripPage, type StaffTripBodyProps } from "./staff-trip-page";

const idle = { isPending: false, variables: undefined, mutate: vi.fn() };
const historyItem: CheckInHistoryItem = {
  ticketId: "01TICKET1A",
  passengerName: "สมชาย ใจดี",
  seatNo: "1A",
  bookingReference: "K7M2QX",
  staffId: "01STAFF",
  staffName: "สมพร",
  method: "qr",
  at: "2026-12-06T23:42:00Z",
  bookingCancelled: false,
};

beforeEach(() => {
  hooks.checkIn.mockReturnValue(idle);
  hooks.history.mockReturnValue({ isPending: false, data: [historyItem], refetch: vi.fn() });
});

function wrap(node: React.ReactNode, role: "staff" | "admin" = "staff"): string {
  return renderToStaticMarkup(
    <QueryClientProvider client={new QueryClient()}>
      <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
        <AbilityProvider rules={defineRulesFor({ role })}>{node}</AbilityProvider>
      </NextIntlClientProvider>
    </QueryClientProvider>,
  );
}

function bodyProps(over: Partial<StaffTripBodyProps> = {}): StaffTripBodyProps {
  return {
    tripId: "01TRIP0000000000000000000A",
    viewerId: "01STAFF",
    manifest: manifest(),
    canManage: true,
    tab: "manifest",
    onTab: () => undefined,
    query: "",
    onQuery: () => undefined,
    verdict: null,
    onDismissVerdict: () => undefined,
    errorText: null,
    busyTicketId: null,
    checkInPending: false,
    onCheckIn: () => undefined,
    focusLookup: false,
    ...over,
  };
}

const body = (over: Partial<StaffTripBodyProps> = {}) =>
  wrap(<StaffTripBody {...bodyProps(over)} />);
const tags = (html: string, testId: string) =>
  html.match(new RegExp(`<button[^>]*data-testid="${testId}"[^>]*>`, "g")) ?? [];

describe("StaffTripBody", () => {
  it("open: shows the header, the open chip, the lookup card and usable check-in buttons", () => {
    const html = body();
    expect(html).toContain("08:00 → 20:00");
    expect(html).toContain("กรุงเทพมหานคร (หมอชิต 2) → ภูเก็ต (บขส. 2)");
    expect(html).toContain("เปิดเช็กอินแล้ว (ตั้งแต่ 06:00)");
    expect(html).toContain('href="/staff"');
    expect(html).toContain("รายชื่อ 6");
    expect(html).toContain("ประวัติ 4");
    expect(html).toContain('data-testid="lookup-card"');
    const buttons = tags(html, "manifest-check-in");
    expect(buttons.length).toBeGreaterThan(0);
    expect(buttons.some((b) => b.includes('disabled=""'))).toBe(false);
    expect(tags(html, "lookup-submit")[0]).not.toContain('disabled=""');
  });

  it("puts the route on the desktop title line and keeps it stacked on mobile", () => {
    const html = body();
    expect(html).toMatch(
      /<h1[^>]*>08:00 → 20:00<span class="hidden lg:inline"> · กรุงเทพมหานคร \(หมอชิต 2\) → ภูเก็ต \(บขส. 2\)<\/span><\/h1>/,
    );
    expect(html).toMatch(/<p class="[^"]*lg:hidden">กรุงเทพมหานคร \(หมอชิต 2\)/);
  });

  it("titles the desktop lookup card and keeps the submit button small", () => {
    const html = body();
    expect(html).toContain("ค้นด้วยเลขการจอง</h2>");
    expect(tags(html, "lookup-submit")[0]).toContain("min-h-8");
  });

  it("notYet: renders no lookup, disables every check-in button and names the opening time", () => {
    const html = body({ manifest: manifest({ serverTime: "2026-12-06T20:00:00Z" }) });
    expect(html).toContain("เปิดเช็กอิน 06:00");
    const buttons = tags(html, "manifest-check-in");
    expect(buttons.length).toBeGreaterThan(0);
    expect(buttons.every((b) => b.includes('disabled=""'))).toBe(true);
    expect(html).not.toContain('data-testid="lookup-card"');
    expect(html).not.toContain('data-testid="lookup-submit"');
    expect(html).not.toContain('id="lookup-reference"');
    expect(html).toContain("สมชาย ใจดี");
  });

  it("closed: a muted note and no check-in controls", () => {
    const html = body({ manifest: manifest({ trip: { ...manifest().trip, status: "departed" } }) });
    expect(html).toContain("รถออกแล้ว ปิดเช็กอิน");
    expect(html).not.toContain('data-testid="manifest-check-in"');
    expect(html).not.toContain('data-testid="lookup-card"');
  });

  it("cancelled: a danger banner, no controls, the manifest still readable", () => {
    const html = body({
      manifest: manifest({ trip: { ...manifest().trip, status: "cancelled" } }),
    });
    expect(html).toContain('data-testid="staff-trip-cancelled"');
    expect(html).toContain("ผู้ให้บริการยกเลิกเที่ยวนี้แล้ว");
    expect(html).not.toContain('data-testid="manifest-check-in"');
    expect(html).not.toContain('data-testid="lookup-card"');
    expect(html).toContain("สมชาย ใจดี");
  });

  it("waits every row button while a check-in is in flight", () => {
    const buttons = tags(body({ checkInPending: true }), "manifest-check-in");
    expect(buttons.length).toBeGreaterThan(0);
    expect(buttons.every((b) => b.includes('disabled=""'))).toBe(true);
  });

  it("keeps the summary notes to the mockup: no remaining count before opening or after departing", () => {
    const early = body({ manifest: manifest({ serverTime: "2026-12-06T20:00:00Z" }) });
    expect(early).not.toContain("เหลือ");
    const closed = body({
      manifest: manifest({ trip: { ...manifest().trip, status: "departed" } }),
    });
    expect(closed).not.toContain("ปิดเมื่อกด");
    expect(body()).toContain("เปิดเช็กอินตั้งแต่ 06:00");
  });

  it("gives an Admin the read-only list without controls", () => {
    const html = body({ canManage: false });
    expect(html).not.toContain('data-testid="manifest-check-in"');
    expect(html).not.toContain('data-testid="lookup-card"');
  });

  it("shows the verdict of a row check-in above the list", () => {
    const html = body({
      verdict: verdict({
        outcome: "already_checked_in",
        checkIn: {
          at: "2026-12-06T23:50:00Z",
          staffId: "01OTHER",
          staffName: "วิภา",
          method: "qr",
        },
      }),
    });
    expect(html).toContain('data-testid="row-verdict"');
    expect(html).toContain("เช็กอินไปแล้ว");
    expect(html.indexOf('data-testid="row-verdict"')).toBeLessThan(
      html.indexOf('data-testid="manifest-search"'),
    );
  });

  it("history tab lists the check-ins instead of the manifest", () => {
    const html = body({ tab: "history" });
    expect(html).toContain('aria-selected="true"');
    expect(html).toContain('data-testid="history-row"');
    expect(html).not.toContain('data-testid="manifest-search"');
  });

  it("offers the seat tab to Staff and renders the seat view on it", () => {
    expect(body()).toContain('data-testid="staff-trip-tab-seats"');
    const html = body({ tab: "seats" });
    expect(html).toContain('data-testid="seat-view"');
    expect(html).not.toContain('data-testid="manifest-row"');
  });

  it("links to the scanner while check-in is open", () => {
    const html = body();
    expect(html).toContain('href="/staff/trips/01TRIP0000000000000000000A/scan"');
    expect(html).toContain('data-testid="scan-button"');
    expect(html).toContain("สแกน QR");
    expect(html).toMatch(/data-testid="scan-button"[^>]*>(<svg[^>]*data-testid="qr-code-icon")/);
    expect(html).not.toContain("▣");
  });

  it("shows a disabled scan button with the opening time before the window", () => {
    const html = body({
      manifest: manifest({ serverTime: "2026-12-06T20:00:00Z", opensAt: "2026-12-07T04:00:00Z" }),
    });
    expect(html).toContain("สแกน QR · เปิด 11:00");
    expect(html).toMatch(
      /<button[^>]*disabled=""[^>]*data-testid="scan-button"[^>]*><svg[^>]*data-testid="qr-code-icon"/,
    );
    expect(html).not.toContain("▣");
    expect(html).not.toContain("/scan");
  });

  it("hides the scan button when closed, cancelled, or for Admin", () => {
    const base = manifest();
    const closed = body({ manifest: manifest({ trip: { ...base.trip, status: "departed" } }) });
    const cancelled = body({ manifest: manifest({ trip: { ...base.trip, status: "cancelled" } }) });
    const admin = body({ canManage: false });
    for (const html of [closed, cancelled, admin]) {
      expect(html).not.toContain("scan-button");
      expect(html).not.toContain("สแกน QR");
    }
  });

  it("orders summary, scan, lookup in the right column", () => {
    const html = body();
    const scan = html.indexOf('data-testid="scan-button"');
    expect(scan).toBeGreaterThan(html.indexOf("เช็กอินแล้ว"));
    expect(scan).toBeLessThan(html.indexOf('data-testid="lookup-card"'));
  });

  it("offers the status step from the server's allowedSteps", () => {
    const html = body({ manifest: manifest({ allowedSteps: ["departed"] }) });
    expect(html).toContain('data-testid="staff-trip-step"');
    expect(html).toContain(">ออกแล้ว</button>");
    // Before the depart window the step is shown disabled with the time it opens.
    const waiting = tags(body(), "staff-trip-step")[0] ?? "";
    expect(waiting).toContain('disabled=""');
    expect(body()).toContain("ออกแล้ว · กดได้ตั้งแต่ 07:55");
  });
});

/** What `isAxiosError` and `parseApiError` read; no real network error is needed. */
function notFound(status: number): Error {
  return Object.assign(new Error("request failed"), {
    isAxiosError: true,
    response: {
      status,
      data: { error: { code: status === 404 ? "TRIP_NOT_FOUND" : "INTERNAL_SERVER_ERROR" } },
    },
  });
}

describe("StaffTripPage", () => {
  const page = () => wrap(<StaffTripPage tripId="01TRIP" viewerId="01STAFF" />);

  it("shows a skeleton while loading", () => {
    hooks.manifest.mockReturnValue({ isPending: true, data: undefined });
    expect(page()).toContain('data-testid="staff-trip-loading"');
  });

  it("404 shows the not-found state with a link back", () => {
    hooks.manifest.mockReturnValue({ isPending: false, data: undefined, error: notFound(404) });
    const html = page();
    expect(html).toContain('data-testid="staff-trip-not-found"');
    expect(html).toContain("ไม่พบเที่ยวนี้");
    expect(html).toContain('href="/staff"');
  });

  it("another error shows the load error with a retry", () => {
    hooks.manifest.mockReturnValue({
      isPending: false,
      data: undefined,
      error: notFound(500),
      refetch: vi.fn(),
    });
    const html = page();
    expect(html).toContain('data-testid="staff-trip-load-error"');
    expect(html).toContain("ลองอีกครั้ง");
  });

  it("renders the loaded manifest", () => {
    hooks.manifest.mockReturnValue({ isPending: false, data: manifest() });
    expect(page()).toContain('data-testid="staff-trip-page"');
  });
});
