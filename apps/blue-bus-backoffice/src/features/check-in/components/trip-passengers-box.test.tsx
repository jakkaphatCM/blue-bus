import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { beforeEach, describe, expect, it, vi } from "vitest";
import th from "../../../../messages/th.json";
import { manifest, trip } from "../utils/test-check-in";

const hooks = vi.hoisted(() => ({ manifest: vi.fn() }));
vi.mock("../api/use-check-in", () => ({ useManifest: hooks.manifest }));

import { TripPassengersBox } from "./trip-passengers-box";

const render = () =>
  renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
      <TripPassengersBox tripId="01TRIP0000000000000000000A" />
    </NextIntlClientProvider>,
  );

beforeEach(() => {
  hooks.manifest.mockReset();
});

describe("TripPassengersBox", () => {
  it("shows the count, the bar, the window and the link, without polling", () => {
    hooks.manifest.mockReturnValue({
      isPending: false,
      data: manifest({ checkedIn: 12, total: 18 }),
    });
    const html = render();
    expect(hooks.manifest).toHaveBeenCalledWith("01TRIP0000000000000000000A", { poll: false });
    expect(html).toContain("เช็กอิน 12/18");
    expect(html).toContain('aria-valuenow="12"');
    expect(html).toContain("เปิดเช็กอินตั้งแต่");
    expect(html).toContain('href="/admin/trips/01TRIP0000000000000000000A/passengers"');
    expect(html).toContain("รายชื่อและประวัติ");
  });

  it("says cancelled for a cancelled trip", () => {
    hooks.manifest.mockReturnValue({
      isPending: false,
      data: manifest({ trip: { ...trip, status: "cancelled" } }),
    });
    const html = render();
    expect(html).toContain("ยกเลิกแล้ว");
    expect(html).not.toContain("เปิดเช็กอินตั้งแต่");
  });

  it("shows a skeleton while loading and a muted error on failure, keeping the link", () => {
    hooks.manifest.mockReturnValue({ isPending: true, data: undefined });
    expect(render()).toContain("trip-passengers-loading");
    hooks.manifest.mockReturnValue({ isPending: false, data: undefined, error: new Error("x") });
    const html = render();
    expect(html).toContain("โหลดไม่สำเร็จ");
    expect(html).toContain("trip-passengers-link");
  });
});
