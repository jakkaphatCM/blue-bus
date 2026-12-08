"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { useEffect, type ReactNode } from "react";
import { Alert } from "@/components/alert";
import { Button, buttonVariants } from "@/components/button";
import { PageMain } from "@/components/page-main";
import { useCountdown } from "@/hooks/use-countdown";
import { bookingDeadline, useCurrentBooking } from "@/hooks/use-current-booking";
import { holdDeadline, useCurrentHold } from "@/hooks/use-current-hold";
import { useErrorText } from "@/hooks/use-error-text";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { parseApiError } from "@/lib/api-error";
import { bangkokDateKey, dayOffset, formatClock, formatTripDate } from "@/lib/bangkok-time";
import { formatCurrency } from "@/lib/format-currency";
import { stationLabel } from "@/lib/station-name";
import { seatsHrefForLegs } from "@/lib/trip-urls";
import { cn } from "@/lib/utils";
import type { Hold, HoldLeg } from "@/types/hold";
import { useReleaseHold } from "../api/use-holds";
import { useSignedIn } from "../hooks/use-signed-in";
import { bookingHref } from "../utils/booking-href";
import { homeHref } from "../utils/home-href";
import { HoldTimer } from "./hold-timer";

function money(amount: string): string {
  return formatCurrency(Number(amount));
}

function allSeats(hold: Hold): string[] {
  return hold.legs.flatMap((leg) => leg.seatNos);
}

function useLegName() {
  const t = useTranslations("hold.leg");
  return (index: number) => (index === 0 ? t("outbound") : t("return"));
}

function SeatChips({ seatNos, large = false }: { seatNos: string[]; large?: boolean }) {
  const t = useTranslations("hold");
  return (
    <div className="flex flex-wrap items-center gap-2">
      <span className="text-sm text-muted">{t("seats")}</span>
      {seatNos.map((n) => (
        <span
          key={n}
          className={cn(
            "rounded-lg bg-brand-subtle py-1 font-semibold text-brand-subtle-foreground",
            large ? "px-3 text-lead" : "px-2.5 text-sm",
          )}
        >
          {n}
        </span>
      ))}
    </div>
  );
}

/** Each leg's "2 ที่ × ฿550.00" (led by its leg when there are two), then the total. */
export function HoldPriceLines({ hold, totalClass }: { hold: Hold; totalClass: string }) {
  const t = useTranslations("hold");
  const legName = useLegName();
  const two = hold.legs.length > 1;
  return (
    <>
      {hold.legs.map((leg, i) => (
        <div
          key={leg.trip.id}
          data-testid="price-line"
          className="flex justify-between text-sm text-muted"
        >
          <span>
            {two
              ? t("legLineItem", {
                  leg: legName(i),
                  count: leg.seatNos.length,
                  price: money(leg.price),
                })
              : t("lineItem", { count: leg.seatNos.length, price: money(leg.price) })}
          </span>
          <span className="tabular-nums">{money(leg.subtotal)}</span>
        </div>
      ))}
      <div className="h-px bg-line" />
      <div className="flex items-baseline justify-between">
        <span className="text-lead font-semibold">{t("total")}</span>
        <span className={cn("font-bold tabular-nums", totalClass)}>{money(hold.total)}</span>
      </div>
    </>
  );
}

/** Mobile: one card with each leg's trip, the seats and the price. */
function MobileSummary({ hold }: { hold: Hold }) {
  const t = useTranslations("hold");
  const tType = useTranslations("common.busType");
  const locale = useTimeLocale();
  const legName = useLegName();
  return (
    <section
      aria-label={t("summaryLabel")}
      className="flex flex-col gap-3 rounded-card border border-line bg-surface p-4 lg:hidden"
    >
      {hold.legs.map((leg, i) => {
        const days = dayOffset(leg.trip.departureAt, leg.trip.arrivalAt);
        return (
          <div key={leg.trip.id} className="flex flex-col gap-3">
            <div className="flex flex-col gap-1">
              <span className="text-caption text-muted">
                {t("legDate", {
                  leg: legName(i),
                  date: formatTripDate(leg.trip.departureAt, locale),
                })}
              </span>
              <span className="text-[1.0625rem] font-bold tabular-nums">
                {formatClock(leg.trip.departureAt, locale)} →{" "}
                {formatClock(leg.trip.arrivalAt, locale)}
                {days > 0 ? (
                  <span className="ml-1 text-xs font-medium text-muted">
                    {t("nextDay", { days })}
                  </span>
                ) : null}
              </span>
              <span className="text-sm">
                {stationLabel(leg.trip.origin, locale)} →{" "}
                {stationLabel(leg.trip.destination, locale)}
              </span>
              <span className="text-caption text-muted">{tType(leg.trip.busType)}</span>
            </div>
            <SeatChips seatNos={leg.seatNos} />
          </div>
        );
      })}
      <div className="h-px bg-line" />
      <HoldPriceLines hold={hold} totalClass="text-xl" />
    </section>
  );
}

/** Desktop: the trip card of one leg (route, times, bus and layout, seats). */
function DesktopLeg({ leg, index }: { leg: HoldLeg; index: number }) {
  const t = useTranslations("hold");
  const tType = useTranslations("common.busType");
  const locale = useTimeLocale();
  const legName = useLegName();
  const when = (iso: string) => `${formatTripDate(iso, locale)} · ${formatClock(iso, locale)}`;
  return (
    <section
      aria-label={t("tripLabel")}
      className="hidden flex-col gap-3.5 rounded-card border border-line bg-surface p-5 lg:flex"
    >
      <div className="flex items-start gap-2.5">
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          strokeWidth="2"
          strokeLinecap="round"
          strokeLinejoin="round"
          aria-hidden="true"
          className="size-5.5 mt-0.5 flex-none text-brand"
        >
          <rect x="4" y="3" width="16" height="14" rx="3" />
          <path d="M4 11h16" />
          <circle cx="8" cy="20" r="1.5" />
          <circle cx="16" cy="20" r="1.5" />
        </svg>
        <div className="flex flex-col gap-0.5">
          <span className="text-caption text-muted">{legName(index)}</span>
          <span className="text-lg leading-snug font-semibold">
            {stationLabel(leg.trip.origin, locale)} → {stationLabel(leg.trip.destination, locale)}
          </span>
        </div>
      </div>
      <dl className="grid grid-cols-3 gap-3 text-sm">
        <div className="flex flex-col gap-0.5">
          <dt className="text-muted">{t("depart")}</dt>
          <dd className="font-semibold tabular-nums">{when(leg.trip.departureAt)}</dd>
        </div>
        <div className="flex flex-col gap-0.5">
          <dt className="text-muted">{t("arrive")}</dt>
          <dd className="font-semibold tabular-nums">{when(leg.trip.arrivalAt)}</dd>
        </div>
        <div className="flex flex-col gap-0.5">
          <dt className="text-muted">{t("bus")}</dt>
          <dd className="font-semibold">
            {t("busLayout", { type: tType(leg.trip.busType), layout: leg.trip.layout })}
          </dd>
        </div>
      </dl>
      <div className="h-px bg-line" />
      <SeatChips seatNos={leg.seatNos} large />
    </section>
  );
}

interface HoldActionsProps {
  hold: Hold;
  expired: boolean;
  releasing: boolean;
  releaseError: string | null;
  onCancel: () => void;
}

function HoldActions({ hold, expired, releasing, releaseError, onCancel }: HoldActionsProps) {
  const t = useTranslations("hold");
  const first = hold.legs[0];
  const seatsLink = first ? seatsHrefForLegs(hold.legs.map((l) => l.trip.id)) : "/";

  if (expired) {
    return (
      <Link
        href={seatsLink}
        data-testid="hold-reselect"
        className={buttonVariants({ intent: "primary", size: "lg", block: true })}
      >
        {t("reselect")}
      </Link>
    );
  }
  return (
    <div className="flex flex-col gap-2.5">
      {releaseError ? (
        <Alert tone="error" data-testid="hold-cancel-error">
          {releaseError}
        </Alert>
      ) : null}
      <Link
        href="/booking"
        data-testid="hold-continue"
        className={cn(
          buttonVariants({ intent: "primary", size: "lg", block: true }),
          "font-semibold",
        )}
      >
        {t("continue")}
      </Link>
      <Link
        href={seatsLink}
        data-testid="hold-change-seats"
        className={cn(
          buttonVariants({ intent: "outline", size: "lg", block: true }),
          "font-semibold",
        )}
      >
        {t("changeSeats")}
      </Link>
      <Button
        intent="danger"
        block
        data-testid="hold-cancel"
        disabled={releasing}
        aria-busy={releasing}
        onClick={onCancel}
        className="text-lead font-semibold"
      >
        {t("cancel")}
      </Button>
    </div>
  );
}

function LoadingState() {
  const t = useTranslations("hold");
  return (
    <div role="status" aria-busy="true" data-testid="hold-loading" className="flex flex-col gap-4">
      <span className="sr-only">{t("loading")}</span>
      <div className="h-28 animate-pulse rounded-card border border-line bg-surface" />
      <div className="h-56 animate-pulse rounded-card border border-line bg-surface" />
    </div>
  );
}

function EmptyState() {
  const t = useTranslations("hold");
  return (
    <div
      data-testid="hold-empty"
      className="flex flex-col items-center gap-1.5 rounded-card border border-line bg-surface px-4 py-8 text-center lg:max-w-auth lg:self-center"
    >
      <p className="text-base font-semibold">{t("emptyTitle")}</p>
      <p className="text-sm leading-relaxed text-muted">{t("emptyHint")}</p>
      <Link href="/" className={cn(buttonVariants({ intent: "primary" }), "mt-2.5")}>
        {t("emptyCta")}
      </Link>
    </div>
  );
}

/**
 * `/hold`: the user's held seats with the countdown (HOLD-03/04/05).
 * States: loading (session or hold on its way), error (retry), empty (no
 * live hold), default (timer, summary, actions), expired (the alert and a
 * way back to the seat map instead of the actions). Success of the one
 * mutation, cancel, leaves the page for `/`. Continue goes to `/booking`.
 * Without a live hold, a live pending booking replaces this page (the hold
 * became that booking).
 */
export function HoldPage() {
  const t = useTranslations("hold");
  const router = useRouter();
  const { formError } = useErrorText();
  const { known, signedIn } = useSignedIn();
  const query = useCurrentHold({ enabled: signedIn });
  const bookingQuery = useCurrentBooking({ enabled: signedIn });
  const countdown = useCountdown(holdDeadline(query.data));
  const bookingCountdown = useCountdown(bookingDeadline(bookingQuery.data));
  const release = useReleaseHold();
  const hold = query.data?.hold;
  const booking = bookingQuery.data?.booking;
  const holdOver = !hold || countdown?.tone === "expired";
  const pendingBookingId =
    holdOver && booking && bookingCountdown && bookingCountdown.tone !== "expired"
      ? booking.id
      : null;
  // No hold yet the booking has not answered: wait rather than flash empty.
  const bookingUnknown = signedIn && !hold && bookingQuery.isPending;

  useEffect(() => {
    if (pendingBookingId) router.replace(bookingHref(pendingBookingId));
  }, [pendingBookingId, router]);

  let body: ReactNode;
  if (
    !known ||
    (signedIn && query.isPending) ||
    release.isSuccess ||
    bookingUnknown ||
    pendingBookingId
  ) {
    body = <LoadingState />;
  } else if (query.isError && !query.data) {
    body = (
      <Alert tone="error" data-testid="hold-error" className="items-center">
        <span className="flex flex-wrap items-center justify-between gap-3">
          <span>{t("error")}</span>
          <Button intent="outline" size="sm" onClick={() => void query.refetch()}>
            {t("retry")}
          </Button>
        </span>
      </Alert>
    );
  } else if (!hold) {
    body = <EmptyState />;
  } else if (!countdown) {
    body = <LoadingState />;
  } else {
    const expired = countdown.tone === "expired";
    body = (
      <div className="flex flex-col gap-4 lg:flex-row lg:items-start lg:gap-6">
        <div className="flex min-w-0 flex-1 flex-col gap-4">
          <HoldTimer countdown={countdown} expiresAt={hold.expiresAt} />
          {expired ? (
            <Alert tone="error" data-testid="hold-expired-alert">
              {t("expired", { seats: allSeats(hold).join(", ") })}
            </Alert>
          ) : null}
          <MobileSummary hold={hold} />
          {hold.legs.map((leg, i) => (
            <DesktopLeg key={leg.trip.id} leg={leg} index={i} />
          ))}
        </div>
        <div className="flex flex-col gap-3.5 lg:w-85 lg:flex-none">
          <section
            aria-label={t("priceLabel")}
            className="hidden flex-col gap-3 rounded-card border border-line bg-surface p-5 lg:flex"
          >
            <h2 className="text-base font-semibold">{t("priceLabel")}</h2>
            <HoldPriceLines hold={hold} totalClass="text-2xl" />
          </section>
          <HoldActions
            hold={hold}
            expired={expired}
            releasing={release.isPending}
            releaseError={release.error ? formError(parseApiError(release.error).code) : null}
            onCancel={() => {
              release.mutate(hold.id, {
                onSuccess: () => {
                  router.push(
                    homeHref(hold.legs[0]?.trip, bangkokDateKey(new Date()), hold.legs[1]?.trip),
                  );
                },
              });
            }}
          />
        </div>
      </div>
    );
  }

  return (
    <PageMain data-testid="hold-page" className="gap-4 pt-5 pb-8 lg:max-w-240 lg:gap-5 lg:py-8">
      <h1 className="text-title font-bold">{t("title")}</h1>
      {body}
    </PageMain>
  );
}
