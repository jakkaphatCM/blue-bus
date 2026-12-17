import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { beforeEach, describe, expect, it, vi } from "vitest";
import th from "../../../../messages/th.json";
import { manifest } from "../utils/test-check-in";

const hooks = vi.hoisted(() => ({ manifest: vi.fn(), history: vi.fn() }));
vi.mock("../api/use-check-in", () => ({
  useManifest: hooks.manifest,
  useCheckInHistory: hooks.history,
}));

import { AdminPassengersPage } from "./admin-passengers-page";

const render = () =>
  renderToStaticMarkup(
    <QueryClientProvider client={new QueryClient()}>
      <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
        <AdminPassengersPage tripId="01TRIP0000000000000000000A" viewerId="01ADMIN" />
      </NextIntlClientProvider>
    </QueryClientProvider>,
  );

beforeEach(() => {
  hooks.manifest.mockReset();
  hooks.history.mockReturnValue({ isPending: false, data: [], refetch: vi.fn() });
});

describe("AdminPassengersPage", () => {
  it("renders both tabs, polls, links back and has no check-in button", () => {
    const m = manifest();
    expect(m.rows.some((r) => r.checkIn === null)).toBe(true);
    hooks.manifest.mockReturnValue({ isPending: false, data: m });
    const html = render();
    expect(hooks.manifest).toHaveBeenCalledWith("01TRIP0000000000000000000A", { poll: true });
    expect(html).toContain(`รายชื่อ ${String(m.total)}`);
    expect(html).toContain(`ประวัติ ${String(m.checkedIn)}`);
    expect(html).toContain('href="/admin/trips/01TRIP0000000000000000000A"');
    expect(html).not.toContain("manifest-check-in");
    expect(html).not.toContain("admin-passengers-tab-seats"); // MAN-02 is Staff only
  });

  it("shows a not-found state with a link to the trip list on 404", () => {
    hooks.manifest.mockReturnValue({
      isPending: false,
      data: undefined,
      error: {
        isAxiosError: true,
        response: { status: 404, data: { error: { code: "TRIP_NOT_FOUND" } } },
      },
    });
    const html = render();
    expect(html).toContain("admin-passengers-not-found");
    expect(html).toContain('href="/admin/trips"');
  });
});
