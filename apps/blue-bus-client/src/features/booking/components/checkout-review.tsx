"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { useId, type ReactNode } from "react";
import { Alert } from "@/components/alert";
import { Button, buttonVariants } from "@/components/button";
import { formatPhone } from "@/lib/format-phone";
import { seatsHrefForLegs } from "@/lib/trip-urls";
import { cn } from "@/lib/utils";
import type { Hold } from "@/types/hold";
import { reviewPassengers } from "../utils/checkout-state";
import type { CheckoutValues } from "../utils/passenger-schema";
import { DeadlineStrip, type DeadlineFace } from "./deadline-strip";
import { PassengerList } from "./passenger-list";
import { PriceLines } from "./price-lines";
import { TripCard } from "./trip-card";

/** Why confirming failed, as the review shows it. */
export type ConfirmError = { kind: "closed" } | { kind: "code"; code: string };

export interface CheckoutReviewProps {
  hold: Hold;
  values: CheckoutValues;
  face: DeadlineFace;
  confirming: boolean;
  /** Confirm stays off once the countdown is up or the booking exists. */
  confirmDisabled: boolean;
  error: ConfirmError | null;
  errorText: (code: string) => string;
  onConfirm: () => void;
  onEdit: () => void;
}

function EditLink({ label, onEdit }: { label: string; onEdit: () => void }) {
  const t = useTranslations("booking");
  return (
    <button
      type="button"
      aria-label={label}
      onClick={onEdit}
      className="hidden text-sm font-semibold text-brand hover:text-brand-hover hover:underline lg:inline"
    >
      {t("editShort")}
    </button>
  );
}

/**
 * Step 2 (M2/D2). Mobile: the timer, then one card with the trip, the
 * passengers and the contact, the price card and the buttons. From lg the
 * trip and the passengers are two cards on the left and the timer, price and
 * buttons sit in the side column. Below lg both column wrappers are
 * `display: contents`, so every element exists once (one node per test ID)
 * and only the timer is moved up with `order`.
 */
export function CheckoutReview({
  hold,
  values,
  face,
  confirming,
  confirmDisabled,
  error,
  errorText,
  onConfirm,
  onEdit,
}: CheckoutReviewProps) {
  const t = useTranslations("booking");
  const paxHeadingId = useId();
  const contactHeadingId = useId();
  const priceHeadingId = useId();
  const docName = (type: string) => (type === "passport" ? t("passport") : t("nationalId"));
  const passengers = reviewPassengers(hold, values).map((p, i) => ({
    key: String(i),
    seatNos: p.seatNos,
    name: p.fullName,
    detail: t("idMasked", { type: docName(p.idType), last4: p.last4 }),
  }));
  const phone = formatPhone(values.contact.phone.trim());
  const email = values.contact.email.trim().toLowerCase();
  const firstTrip = hold.legs[0]?.trip;

  let alert: ReactNode = null;
  if (error?.kind === "closed") {
    alert = (
      <Alert tone="error" data-testid="checkout-confirm-error">
        {errorText("TRIP_NOT_BOOKABLE")}{" "}
        <Link
          href={firstTrip ? seatsHrefForLegs(hold.legs.map((l) => l.trip.id)) : "/"}
          className="text-danger-foreground underline hover:text-danger-foreground"
        >
          {t("pickNewSeats")}
        </Link>
      </Alert>
    );
  } else if (error?.kind === "code") {
    alert = (
      <Alert tone="error" data-testid="checkout-confirm-error">
        {errorText(error.code)}
      </Alert>
    );
  }

  return (
    <div
      data-testid="checkout-review-step"
      className="flex flex-col gap-4 lg:flex-row lg:items-start lg:gap-6"
    >
      <div className="contents lg:flex lg:min-w-0 lg:flex-1 lg:flex-col lg:gap-4">
        {/* Mobile: one card; from lg its two sections are cards of their own. */}
        <div className="flex flex-col gap-3 rounded-card border border-line bg-surface p-4 lg:contents">
          <section className="flex flex-col gap-3 lg:rounded-card lg:border lg:border-line lg:bg-surface lg:p-5">
            {hold.legs.map((leg, i) => (
              <TripCard
                key={leg.trip.id}
                trip={leg.trip}
                legLabel={i === 0 ? t("outbound") : t("return")}
                showBusOnMobile
              />
            ))}
          </section>
          <div className="h-px bg-line lg:hidden" />
          <section className="flex flex-col gap-3 lg:rounded-card lg:border lg:border-line lg:bg-surface lg:p-5">
            <div className="flex items-center justify-between gap-3">
              <h2 id={paxHeadingId} className="text-lead font-semibold lg:text-base">
                {t("passengers")}
              </h2>
              <EditLink label={t("editPassengers")} onEdit={onEdit} />
            </div>
            <PassengerList items={passengers} />
            <div className="h-px bg-line" />
            <div className="flex items-center justify-between gap-3">
              <h2 id={contactHeadingId} className="text-lead font-semibold lg:text-base">
                {t("contact")}
              </h2>
              <EditLink label={t("editContact")} onEdit={onEdit} />
            </div>
            <p className="flex flex-col text-sm tabular-nums lg:flex-row lg:gap-1">
              <span>{phone}</span>
              <span aria-hidden="true" className="hidden lg:inline">
                ·
              </span>
              <span>{email}</span>
            </p>
          </section>
        </div>
      </div>
      <div className="contents lg:flex lg:w-85 lg:flex-none lg:flex-col lg:gap-3.5">
        <DeadlineStrip face={face} activeLabel={t("holdTimer")} className="max-lg:-order-1" />
        <section
          aria-labelledby={priceHeadingId}
          className="flex flex-col gap-3 rounded-card border border-line bg-surface p-4 lg:p-5"
        >
          <h2 id={priceHeadingId} className="text-base font-semibold max-lg:sr-only">
            {t("priceSummary")}
          </h2>
          <PriceLines
            lines={hold.legs.map((leg) => ({
              key: leg.trip.id,
              count: leg.seatNos.length,
              price: leg.price,
              subtotal: leg.subtotal,
            }))}
            total={hold.total}
            totalLabel={t("total")}
            totalClassName="text-xl lg:text-2xl"
          />
        </section>
        {alert}
        <p className="text-center text-caption text-muted">{t("confirmNote")}</p>
        <Button
          size="lg"
          block
          data-testid="checkout-confirm"
          disabled={confirmDisabled || confirming}
          aria-busy={confirming}
          onClick={onConfirm}
        >
          {t("confirm")}
        </Button>
        <button
          type="button"
          data-testid="checkout-edit"
          onClick={onEdit}
          className={cn(
            buttonVariants({ intent: "outline", size: "lg", block: true }),
            "font-semibold",
          )}
        >
          {t("edit")}
        </button>
      </div>
    </div>
  );
}
