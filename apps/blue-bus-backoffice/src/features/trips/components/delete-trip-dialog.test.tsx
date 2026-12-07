import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { ApiError } from "@/lib/api-error";
import type { TripOpsView } from "../types";
import { tripView } from "../utils/test-trip";
import { DeleteTripView } from "./delete-trip-dialog";

function render(trip: TripOpsView, error: ApiError | null = null, deleted = false): string {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th}>
      <DeleteTripView
        trip={trip}
        busy={false}
        deleted={deleted}
        error={error}
        onConfirm={() => undefined}
        onClose={() => undefined}
      />
    </NextIntlClientProvider>,
  );
}

const oneOff = (over: Partial<TripOpsView> = {}) =>
  tripView({ scheduleId: null, deleteBlock: null, ...over });

describe("DeleteTripView", () => {
  it("lists only the assigned staff, not those covering through a home station", () => {
    const html = render(
      oneOff({
        coverage: [
          { staffId: "a", name: "วิภา สุขใจ", preset: "checker", via: "assigned" },
          { staffId: "b", name: "สมศักดิ์ ใจดี", preset: "checker", via: "home_station" },
        ],
      }),
    );
    expect(html).toContain("รวมการมอบหมาย Staff 1 คน (วิภา สุขใจ)");
    expect(html).not.toContain("สมศักดิ์");
  });

  it("omits the staff clause when nobody is assigned", () => {
    expect(render(oneOff())).not.toContain("การมอบหมาย Staff");
  });

  it("explains a 409 by its reason", () => {
    const error: ApiError = {
      status: 409,
      code: "TRIP_NOT_DELETABLE",
      fields: [
        { field: "TRIP_NOT_DELETABLE", code: "TRIP_NOT_DELETABLE", params: { reason: "held" } },
      ],
    };
    expect(render(oneOff(), error)).toContain("มีลูกค้ากำลังจองที่นั่งอยู่");
  });

  it("explains why when a refetch blocked the delete and no request failed", () => {
    const html = render(oneOff({ deleteBlock: "has_bookings" }));
    expect(html).toContain("เที่ยวนี้มีการจองแล้ว");
  });

  it("disables the confirm once the server says the trip can no longer be deleted", () => {
    const html = render(oneOff({ deleteBlock: "has_bookings" }));
    expect(/<button[^>]*delete-trip-confirm[^>]*>/.exec(html)?.[0]).toContain('disabled=""');
  });

  it("keeps the confirm disabled after a successful delete", () => {
    const html = render(oneOff(), null, true);
    expect(/<button[^>]*delete-trip-confirm[^>]*>/.exec(html)?.[0]).toContain('disabled=""');
  });
});
