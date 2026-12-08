"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { useId, type ReactNode } from "react";
import { Alert } from "@/components/alert";
import { Button, buttonVariants } from "@/components/button";
import { useErrorText } from "@/hooks/use-error-text";
import { formatPhone } from "@/lib/format-phone";
import { seatsHrefForLegs } from "@/lib/trip-urls";
import { cn } from "@/lib/utils";
import type { CheckoutDraft } from "../utils/draft-storage";
import { reviewPassengers } from "../utils/checkout-state";
import { joinFilled } from "../utils/booking-display";
import { DeadlineStrip, EXPIRED_FACE } from "./deadline-strip";
import { PassengerList } from "./passenger-list";
import { PriceLines } from "./price-lines";
import { SeatChip } from "./seat-chip";
import { TripBrief } from "./trip-card";

/** How the last "จองที่นั่งเดิมต่อ" failed. */
export type ReholdFailure =
  { kind: "taken"; seatNos: string[] } | { kind: "closed" } | { kind: "code"; code: string };

export interface CheckoutExpiredProps {
  draft: CheckoutDraft | null;
  reholding: boolean;
  failure: ReholdFailure | null;
  onRehold: () => void;
}

function NoDraft() {
  const t = useTranslations("booking");
  return (
    <div
      data-testid="checkout-expired"
      className="flex flex-col items-center gap-1.5 rounded-card border border-line bg-surface px-4 py-8 text-center lg:max-w-auth lg:self-center"
    >
      <p className="text-base font-semibold">{t("noHoldTitle")}</p>
      <p className="text-sm leading-relaxed text-muted">{t("noHoldHint")}</p>
      <Link
        href="/"
        data-testid="checkout-reselect"
        className={cn(buttonVariants({ intent: "primary" }), "mt-2.5")}
      >
        {t("pickNewSeats")}
      </Link>
    </div>
  );
}

/**
 * B9: the hold ran out while filling (M1c/D1c) or holding the same seats
 * again failed (M1d/D1d). The entered values stay in the draft and show
 * faded and read-only, document numbers masked. Without a draft only the way
 * back to search is left.
 */
export function CheckoutExpired({ draft, reholding, failure, onRehold }: CheckoutExpiredProps) {
  const t = useTranslations("booking");
  const { formError } = useErrorText();
  const paxHeadingId = useId();
  if (!draft) return <NoDraft />;

  const { hold, values } = draft;
  const seatNos = hold.legs.flatMap((leg) => leg.seatNos);
  const firstTrip = hold.legs[0]?.trip;
  const canRehold = failure === null || failure.kind === "code";
  const docName = (type: string) => (type === "passport" ? t("passport") : t("nationalId"));
  const passengers = reviewPassengers(hold, values).map((p, i) => ({
    key: String(i),
    seatNos: p.seatNos,
    name: p.fullName,
    // No number typed: no mask, rather than "บัตรประชาชน ••••" with nothing after it.
    masked: p.last4 ? t("idMasked", { type: docName(p.idType), last4: p.last4 }) : "",
  }));
  const contactLine = joinFilled([
    formatPhone(values.contact.phone.trim()),
    values.contact.email.trim().toLowerCase(),
  ]);
  const notFilled = <span className="text-muted">{t("notFilled")}</span>;

  let alert: ReactNode;
  if (failure?.kind === "taken") {
    alert = (
      <Alert tone="error" className="max-lg:-order-4">
        {t.rich("reholdFailed", {
          b: (chunks: ReactNode) => <strong>{chunks}</strong>,
          seats: (failure.seatNos.length > 0 ? failure.seatNos : seatNos).join(", "),
          count: seatNos.length,
        })}
      </Alert>
    );
  } else if (failure?.kind === "closed") {
    alert = (
      <Alert tone="error" className="max-lg:-order-4">
        {formError("TRIP_NOT_BOOKABLE")}
      </Alert>
    );
  } else {
    alert = (
      <>
        <Alert tone="warn" className="max-lg:-order-4">
          {t("expiredBody", { seats: seatNos.join(", ") })}
        </Alert>
        {failure ? (
          <Alert tone="error" className="max-lg:-order-4">
            {formError(failure.code)}
          </Alert>
        ) : null}
      </>
    );
  }

  return (
    <div
      data-testid="checkout-expired"
      className="flex flex-col gap-4 lg:flex-row lg:items-start lg:gap-6"
    >
      <div className="contents lg:flex lg:min-w-0 lg:flex-1 lg:flex-col lg:gap-4">
        {alert}
        {/* D1c: one faded card with the list. */}
        <section
          aria-labelledby={paxHeadingId}
          className="hidden flex-col gap-3 rounded-card border border-line bg-surface p-5 opacity-75 lg:flex"
        >
          <h2 id={paxHeadingId} className="text-base font-semibold">
            {t("passengers")}
          </h2>
          <PassengerList
            items={passengers.map((p) => ({
              key: p.key,
              seatNos: p.seatNos,
              name: p.name || notFilled,
              detail: p.masked || undefined,
            }))}
          />
          <div className="h-px bg-line" />
          <h2 className="text-base font-semibold">{t("contact")}</h2>
          <span className="text-sm tabular-nums">{contactLine || notFilled}</span>
        </section>
        {/* M1c: one faded card per passenger, then the contact. */}
        {passengers.map((p, i) => (
          <section
            key={p.key}
            className="flex flex-col gap-3 rounded-card border border-line bg-surface p-4 opacity-75 lg:hidden"
          >
            <div className="flex items-center justify-between gap-3">
              <h2 className="text-base font-semibold">{t("passengerN", { n: i + 1 })}</h2>
              <SeatChip seatNo={p.seatNos.join(", ")} />
            </div>
            <span className="text-sm">{joinFilled([p.name, p.masked]) || notFilled}</span>
          </section>
        ))}
        <section className="flex flex-col gap-3 rounded-card border border-line bg-surface p-4 opacity-75 lg:hidden">
          <h2 className="text-base font-semibold">{t("contact")}</h2>
          <span className="text-sm tabular-nums">{contactLine || notFilled}</span>
        </section>
        {failure === null ? (
          <p className="text-center text-caption text-muted lg:text-left">{t("editAfterRehold")}</p>
        ) : null}
      </div>
      <div className="contents lg:flex lg:w-85 lg:flex-none lg:flex-col lg:gap-3.5">
        <DeadlineStrip
          face={EXPIRED_FACE}
          activeLabel={t("holdTimer")}
          className="max-lg:-order-5"
        />
        <TripBrief
          className="max-lg:-order-1"
          trips={hold.legs.map((leg) => leg.trip)}
          price={
            <PriceLines
              rule={false}
              lines={hold.legs.map((leg) => ({
                key: leg.trip.id,
                count: leg.seatNos.length,
                price: leg.price,
                subtotal: leg.subtotal,
              }))}
              total={hold.total}
              totalLabel={t("total")}
              totalClassName="text-2xl"
            />
          }
        />
        {canRehold ? (
          <Button
            size="lg"
            block
            data-testid="checkout-rehold"
            className="max-lg:-order-3"
            disabled={reholding}
            aria-busy={reholding}
            onClick={onRehold}
          >
            {t("rehold")}
          </Button>
        ) : null}
        <Link
          href={firstTrip ? seatsHrefForLegs(hold.legs.map((l) => l.trip.id)) : "/"}
          data-testid="checkout-reselect"
          className={cn(
            buttonVariants({ intent: canRehold ? "outline" : "primary", size: "lg", block: true }),
            "font-semibold max-lg:-order-2",
          )}
        >
          {t("pickNewSeats")}
        </Link>
      </div>
    </div>
  );
}
