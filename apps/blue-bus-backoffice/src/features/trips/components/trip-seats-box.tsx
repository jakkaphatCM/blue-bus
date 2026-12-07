import Link from "next/link";
import { useTranslations } from "next-intl";
import type { SeatCounts } from "../types";
import { BoxLabel, PageBox } from "./trip-parts";

const pct = (n: number, of: number) => `${String(of > 0 ? (n / of) * 100 : 0)}%`;

/** P1 seats box: sold of capacity, a bar of sold / awaiting payment / held / blocked, and the counts. */
export function TripSeatsBox({ tripId, seats }: { tripId: string; seats: SeatCounts }) {
  const t = useTranslations("trips.page.seats");
  return (
    <PageBox testId="trip-seats-box">
      <BoxLabel>{t("label")}</BoxLabel>
      <p className="mt-1 font-bold tabular-nums">
        {t("sold", { sold: seats.sold, capacity: seats.capacity })}
      </p>
      {/* The counts below carry the same facts in text. */}
      <div aria-hidden="true" className="my-2 flex h-2.5 overflow-hidden rounded-full bg-line">
        <span className="bg-brand" style={{ width: pct(seats.sold, seats.capacity) }} />
        <span className="bg-pending" style={{ width: pct(seats.pendingPayment, seats.capacity) }} />
        <span className="bg-held" style={{ width: pct(seats.held, seats.capacity) }} />
        <span className="seat-stripes" style={{ width: pct(seats.blocked, seats.capacity) }} />
      </div>
      <p className="text-caption text-faint tabular-nums">
        {t("breakdown", {
          pending: seats.pendingPayment,
          held: seats.held,
          blocked: seats.blocked,
          free: seats.free,
        })}
      </p>
      <Link
        href={`/admin/trips/${encodeURIComponent(tripId)}/seats`}
        data-testid="trip-seats-link"
        className="mt-2 inline-flex min-h-touch items-center text-sm font-semibold text-brand hover:underline focus-visible:outline-2 focus-visible:outline-brand md:min-h-0"
      >
        {t("manage")}
      </Link>
    </PageBox>
  );
}
