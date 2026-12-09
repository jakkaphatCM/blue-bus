"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { useEffect, useId, useRef, useState, type ReactNode } from "react";
import { useForm } from "react-hook-form";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { LegChip } from "@/components/leg-chip";
import { PageMain } from "@/components/page-main";
import { useCountdown } from "@/hooks/use-countdown";
import { useErrorText } from "@/hooks/use-error-text";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { parseApiError, type ApiError } from "@/lib/api-error";
import { formatClock, formatTripDate } from "@/lib/bangkok-time";
import { bookingsByDeparture } from "@/lib/order-bookings";
import { latestPayment } from "@/lib/order-payment";
import { orderHref } from "@/lib/order-urls";
import { stationLabel } from "@/lib/station-name";
import { cn } from "@/lib/utils";
import type { Order, OrderBooking } from "@/types/order";
import { useCreatePayment, useOrder } from "../api/use-orders";
import {
  keepSubmitError,
  keyForSubmit,
  submitErrorAction,
  type AttemptKey,
} from "../utils/pay-flow";
import {
  paymentFormSchema,
  type CreatePaymentBody,
  type PaymentFormValues,
} from "../utils/payment-form";
import { serverNowMs, showsPayWarning } from "../utils/cancellation";
import { payStage, type PayStage } from "../utils/payment-state";
import { BookingLoadError, BookingLoading } from "./booking-states";
import { CancellationPayWarning } from "./cancellation-pay-warning";
import { DeadlineStrip, EXPIRED_FACE } from "./deadline-strip";
import { OrderCancel } from "./order-cancel";
import { PaymentAttempts } from "./payment-attempts";
import { PaymentWaiting } from "./payment-waiting";
import { money, PriceLines } from "./price-lines";
import { SimulatorForm } from "./simulator-form";

const CARD = "flex flex-col rounded-card border border-line bg-surface p-4 lg:p-5";

const DEFAULT_VALUES: PaymentFormValues = {
  outcome: "success",
  failureReason: undefined,
  duplicateCallback: false,
  lateCallback: false,
};

const newKey = () => crypto.randomUUID();

/** "โหมดจำลองการชำระเงิน …": always on top of the page (P2). */
function SimulationBanner() {
  const t = useTranslations("payment");
  return (
    <div
      data-testid="pay-sim-banner"
      className="flex items-start gap-2.5 rounded-field border border-dashed border-sim-border bg-sim-subtle px-3.5 py-2.5 text-sm leading-normal text-sim-foreground"
    >
      <svg
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinecap="round"
        strokeLinejoin="round"
        aria-hidden="true"
        className="mt-px size-5 flex-none"
      >
        <path d="M9 3h6M10 3v6l-5 9a2 2 0 0 0 1.7 3h10.6a2 2 0 0 0 1.7-3l-5-9V3" />
      </svg>
      <p>
        <b className="font-bold">{t("simBanner")}</b> {t("simBannerBody")}
      </p>
    </div>
  );
}

function SummaryRow({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="flex items-baseline justify-between gap-3">
      <dt className="flex-none text-caption text-muted">{label}</dt>
      <dd className="min-w-0 text-right text-sm">{children}</dd>
    </div>
  );
}

/** O2: today's one-booking layout, label by label. */
function OneWayRows({ booking }: { booking: OrderBooking }) {
  const t = useTranslations("payment");
  const tb = useTranslations("booking");
  const locale = useTimeLocale();
  const { trip } = booking;
  return (
    <dl data-testid="pay-booking" className="flex flex-col gap-2.5">
      <SummaryRow label={tb("reference")}>
        <span data-testid="pay-reference" className="font-bold tracking-[0.08em] tabular-nums">
          {booking.reference}
        </span>
      </SummaryRow>
      <SummaryRow label={tb("outbound")}>
        {stationLabel(trip.origin, locale)} → {stationLabel(trip.destination, locale)}
      </SummaryRow>
      <SummaryRow label={tb("departs")}>
        <span className="tabular-nums">
          {formatTripDate(trip.departureAt, locale)} · {formatClock(trip.departureAt, locale)}
        </span>
      </SummaryRow>
      <SummaryRow label={tb("seat")}>
        {t("seatsLine", {
          seats: booking.seats.map((s) => s.seatNo).join(", "),
          count: booking.passengers.length,
        })}
      </SummaryRow>
    </dl>
  );
}

/**
 * O1: one row per booking in departure order, each with its leg, reference,
 * own amount, route, departure and seats. Before payment the legs may be named.
 */
function RoundTripRows({ bookings }: { bookings: OrderBooking[] }) {
  const t = useTranslations("payment");
  const tLeg = useTranslations("ticket.leg");
  const locale = useTimeLocale();
  return (
    <>
      <p className="text-caption text-muted">
        {t("roundCaption", {
          count: bookings.length,
          passengers: bookings[0]?.passengers.length ?? 0,
        })}
      </p>
      <ul className="flex flex-col">
        {bookings.map((b, i) => (
          <li
            key={b.id}
            data-testid="pay-booking"
            className={cn(
              "flex flex-col gap-1.5",
              i > 0 && "mt-3 border-t border-dashed border-divider pt-3",
            )}
          >
            <div className="flex items-center gap-3">
              <LegChip tone={i === 0 ? "outbound" : "return"}>
                {tLeg(i === 0 ? "outbound" : "return")}
              </LegChip>
              <span data-testid="pay-reference" className="font-bold tracking-[0.1em] tabular-nums">
                {b.reference}
              </span>
              <span className="ml-auto font-bold tabular-nums">{money(b.total)}</span>
            </div>
            <span className="text-sm">
              {stationLabel(b.trip.origin, locale)} → {stationLabel(b.trip.destination, locale)}
            </span>
            <span className="text-caption text-muted tabular-nums">
              {t("bookingLine", {
                date: formatTripDate(b.trip.departureAt, locale),
                time: formatClock(b.trip.departureAt, locale),
                seats: b.seats.map((s) => s.seatNo).join(", "),
              })}
            </span>
          </li>
        ))}
      </ul>
    </>
  );
}

/**
 * What the one payment covers (M1, D1; O1, O2): every booking of the order,
 * then the order's amount due.
 */
export function PaySummary({ order, className }: { order: Order; className?: string }) {
  const t = useTranslations("payment");
  const tb = useTranslations("booking");
  const bookings = bookingsByDeparture(order);
  const [only] = bookings;
  return (
    <section aria-label={t("summary")} className={cn(CARD, "gap-2.5", className)}>
      {bookings.length === 1 && only ? (
        <OneWayRows booking={only} />
      ) : (
        <RoundTripRows bookings={bookings} />
      )}
      <div className="h-px bg-line" />
      <PriceLines
        lines={[]}
        total={order.total}
        totalLabel={tb("amountDue")}
        rule={false}
        totalClassName="text-2xl"
      />
    </section>
  );
}

interface PayContentProps {
  order: Order;
  receivedAt: number;
  onRefetch: () => void;
}

/**
 * The stage decides the page (`payStage`): the form (M1/D1, M1b after a
 * failure), the wait for the callback (M2/D2, M2b), or a redirect to the
 * order page once the order is no longer payable (paid, expired, cancelled,
 * at zero). The order page owns the late-result wait.
 */
function PayContent({ order, receivedAt, onRefetch }: PayContentProps) {
  const t = useTranslations("payment");
  const tb = useTranslations("booking");
  const { formError } = useErrorText();
  const locale = useTimeLocale();
  const router = useRouter();
  const formId = useId();
  const pendingStored = order.status === "pending_payment";
  const countdown = useCountdown(
    pendingStored ? { expiresAt: order.expiresAt, serverTime: order.serverTime, receivedAt } : null,
  );
  // Null until the client clock runs: nothing time-dependent renders before.
  const stage: PayStage | null =
    countdown || !pendingStored ? payStage(order, countdown?.ms ?? 0) : null;
  const createPayment = useCreatePayment(order.id);
  const form = useForm<PaymentFormValues, unknown, CreatePaymentBody>({
    resolver: zodResolver(paymentFormSchema),
    defaultValues: DEFAULT_VALUES,
  });
  // One key per attempt, made at its first submit and tied to the latest
  // attempt the order showed then (`keyForSubmit`).
  const keyRef = useRef<AttemptKey | null>(null);
  const [submitError, setSubmitError] = useState<ApiError | null>(null);
  // M2b copy: only this tab knows the attempt it just sent asked to be late.
  const [lateChosen, setLateChosen] = useState(false);
  const [prevStage, setPrevStage] = useState(stage);
  if (stage !== prevStage) {
    setPrevStage(stage);
    if (submitError && !keepSubmitError(submitError.code, prevStage, stage)) {
      setSubmitError(null);
    }
    if (prevStage === "waiting") setLateChosen(false);
  }

  const receiptHref = orderHref(order.id);
  // A submit in flight may still turn into an attempt to wait for.
  const leaving = stage === "closed" && !createPayment.isPending;
  useEffect(() => {
    if (leaving) router.replace(receiptHref);
  }, [leaving, router, receiptHref]);

  if (stage === null || stage === "closed") return <BookingLoading />;

  const face = countdown ?? EXPIRED_FACE;
  const waiting = stage === "waiting";
  const latest = latestPayment(order);
  const blocked = submitError !== null && submitErrorAction(submitError).blocksSubmit;
  const canSubmit = !waiting && face.tone !== "expired" && !createPayment.isPending && !blocked;

  const onSubmit = (body: CreatePaymentBody) => {
    if (!canSubmit) return;
    keyRef.current = keyForSubmit(keyRef.current, latest?.id ?? null, newKey);
    const idempotencyKey = keyRef.current.key;
    setSubmitError(null);
    setLateChosen(body.lateCallback);
    createPayment.mutate(
      { body, idempotencyKey },
      {
        onSuccess: () => {
          // The API holds an attempt for this key: the next attempt needs another.
          keyRef.current = null;
        },
        onError: (raw) => {
          const error = parseApiError(raw);
          setSubmitError(error);
          setLateChosen(false);
          if (submitErrorAction(error).refetch) onRefetch();
        },
      },
    );
  };

  return (
    <>
      {!waiting && latest?.status === "failed" ? (
        <Alert tone="error" data-testid="pay-failed-alert">
          {t.rich("failedAlert", {
            reason: latest.failureReason ? t(`reason.${latest.failureReason}`) : t("status.failed"),
            b: (chunks) => <b className="font-bold">{chunks}</b>,
          })}
        </Alert>
      ) : null}
      {submitError ? (
        <Alert
          tone={submitError.code === "PAYMENT_IN_PROGRESS" ? "info" : "error"}
          data-testid="pay-error"
          data-code={submitError.code}
        >
          {formError(submitError.code)}
        </Alert>
      ) : null}
      {/* Present from the start so the change to waiting is announced. */}
      <p role="status" className="sr-only">
        {waiting ? t("waitingTitle") : ""}
      </p>
      {!waiting && showsPayWarning(order, serverNowMs(order, receivedAt)) ? (
        <CancellationPayWarning />
      ) : null}
      <div className="flex flex-col gap-4 lg:flex-row lg:items-start lg:gap-6">
        {/* Below lg both columns are `display: contents`: one flat column
            ordered timer, summary, form, pay, attempts, back (M1, M1b). */}
        <div className="contents lg:flex lg:min-w-0 lg:flex-1 lg:flex-col lg:gap-4">
          {waiting ? (
            <PaymentWaiting
              amount={money(latest?.amount ?? order.total)}
              lateAt={lateChosen ? formatClock(order.expiresAt, locale) : undefined}
              className="max-lg:order-3"
            />
          ) : (
            <>
              <SimulatorForm
                id={formId}
                form={form}
                onSubmit={onSubmit}
                disabled={createPayment.isPending}
                className="max-lg:order-3"
              />
              <PaymentAttempts payments={order.payments} className="max-lg:order-6" />
            </>
          )}
        </div>
        <div className="contents lg:flex lg:w-85 lg:flex-none lg:flex-col lg:gap-3.5">
          <DeadlineStrip
            face={face}
            activeLabel={tb("payWithin")}
            note={tb("payDeadlineNote", { time: formatClock(order.expiresAt, locale) })}
            noteClassName="max-lg:hidden"
            timerTestId="pay-timer"
            large
            className="max-lg:order-1"
          />
          {/* M2 drops the summary on mobile; D2 keeps it in the side column. */}
          <PaySummary order={order} className={cn("max-lg:order-2", waiting && "max-lg:hidden")} />
          {waiting ? null : (
            <Button
              type="submit"
              form={formId}
              size="lg"
              block
              disabled={!canSubmit}
              aria-busy={createPayment.isPending || undefined}
              data-testid="pay-submit"
              className="font-semibold disabled:bg-divider disabled:text-neutral-foreground disabled:opacity-100 max-lg:order-4"
            >
              {t("submit", { amount: money(order.total) })}
            </Button>
          )}
          {order.cancellation.allowed || order.cancellation.reason === "payment_in_progress" ? (
            <div className="flex flex-col max-lg:order-5">
              <OrderCancel
                order={order}
                awaiting={waiting || order.cancellation.reason === "payment_in_progress"}
                onRefetch={onRefetch}
              />
            </div>
          ) : null}
          <Link
            href="/bookings"
            data-testid="pay-back"
            className="flex min-h-touch items-center justify-center text-lead font-semibold text-ink hover:text-ink max-lg:order-7"
          >
            {t("toMyBookings")}
          </Link>
        </div>
      </div>
    </>
  );
}

/** `/orders/[orderId]/pay`: the simulated payment for an order awaiting payment. */
export function PayPage({ orderId }: { orderId: string }) {
  const t = useTranslations("payment");
  const query = useOrder(orderId, { pollWhileAwaiting: true });

  let body;
  if (query.data) {
    body = (
      <PayContent
        order={query.data}
        receivedAt={query.dataUpdatedAt}
        onRefetch={() => void query.refetch()}
      />
    );
  } else if (query.isError) {
    body = <BookingLoadError error={query.error} onRetry={() => void query.refetch()} />;
  } else {
    body = <BookingLoading />;
  }

  return (
    <PageMain data-testid="pay-page" className="gap-4 pt-5 pb-8 lg:max-w-240 lg:gap-5 lg:py-8">
      <h1 className="text-title font-bold">{t("title")}</h1>
      <SimulationBanner />
      {body}
    </PageMain>
  );
}
