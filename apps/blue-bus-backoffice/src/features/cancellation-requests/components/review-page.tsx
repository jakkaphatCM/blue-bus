"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useLocale, useTranslations } from "next-intl";
import { useRef, useState, type ReactNode, type RefObject } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { parseApiError } from "@/lib/api-error";
import { formatCurrency } from "@/lib/format-currency";
import { cn } from "@/lib/utils";
import { useCancellationReview } from "../api/use-cancellation-requests";
import type { BookingStatus, CancellationReview } from "../types";
import { staleQueueHref, type DecisionExit } from "../utils/decision";
import { formatDateTime, formatDepartureTime, formatMonthYear } from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import { decidedBy } from "../utils/queue";
import {
  canApprove,
  firstDeparture,
  isDecidable,
  legSeats,
  paidPayment,
  previousRows,
  ticketSummary,
} from "../utils/review";
import { ApproveDialog } from "./approve-dialog";
import { ResultBadge } from "./queue-badges";
import { RejectDialog } from "./reject-dialog";

type Locale = "th" | "en";
type OpenDialog = "approve" | "reject" | null;

const QUEUE_HREF = "/admin/cancellations";

const BOOKING_TONE: Record<BookingStatus, string> = {
  pending_payment: "border-warn-border bg-warn-subtle text-warn-foreground",
  confirmed: "border-success-border bg-success-subtle text-success-foreground",
  expired: "border-divider bg-page text-muted",
  cancelled: "border-divider bg-page text-muted",
  completed: "border-divider bg-page text-muted",
};

function Card({
  testId,
  className,
  children,
}: {
  testId: string;
  className?: string;
  children: ReactNode;
}) {
  return (
    <section
      data-testid={testId}
      className={cn(
        "flex flex-col gap-3 rounded-card border border-line bg-surface p-4 lg:p-5",
        className,
      )}
    >
      {children}
    </section>
  );
}

/** Label/value rows (the mockup's `.kv`). */
function Rows({ rows }: { rows: [ReactNode, ReactNode][] }) {
  return (
    <dl className="grid grid-cols-[auto_1fr] gap-x-3.5 gap-y-1.5 text-sm">
      {rows.map(([label, value], i) => (
        <div key={i} className="contents">
          <dt className="text-muted">{label}</dt>
          <dd className="min-w-0 font-medium break-words">{value}</dd>
        </div>
      ))}
    </dl>
  );
}

function BackLink() {
  const t = useTranslations("cancellations");
  return (
    <Link
      href={QUEUE_HREF}
      className="-ml-1 inline-flex min-h-touch items-center gap-1 self-start text-lead font-semibold text-brand no-underline"
    >
      <span aria-hidden="true">‹</span>
      {t("back")}
    </Link>
  );
}

function RequestCard({
  review,
  locale,
  decisionHeadingRef,
}: {
  review: CancellationReview;
  locale: Locale;
  decisionHeadingRef: RefObject<HTMLHeadingElement | null>;
}) {
  const t = useTranslations("cancellations");
  const { request } = review;
  const pending = isDecidable(request);
  const rows: [ReactNode, ReactNode][] = [[t("detail.reason"), t(`reasons.${request.reason}`)]];
  if (request.note) rows.push([t("detail.note"), request.note]);
  rows.push([t("detail.sentAt"), formatDepartureTime(request.createdAt, locale)]);
  if (pending) {
    rows.push([
      t("detail.decideUntil"),
      t("detail.decideUntilNote", {
        time: formatDepartureTime(firstDeparture(review.booking.legs), locale),
      }),
    ]);
  }
  const by = decidedBy(request.status, request.decidedByName);
  const decidedAt = [
    request.decidedAt ? formatDateTime(request.decidedAt, locale) : null,
    by === null
      ? null
      : by.kind === "customer"
        ? t("decidedBy.customer")
        : t("decidedBy.admin", { name: by.name }),
  ]
    .filter(Boolean)
    .join(" · ");
  return (
    <Card testId="review-request">
      <h2 className="text-base font-semibold">{t("detail.request")}</h2>
      <Rows rows={rows} />
      {pending ? null : (
        <>
          <div className="h-px bg-line" />
          <h3
            ref={decisionHeadingRef}
            tabIndex={-1}
            className="text-sm font-semibold focus:outline-none"
          >
            {t("detail.decision")}
          </h3>
          <Rows
            rows={[
              [t("columns.result"), <ResultBadge key="result" status={request.status} />],
              ...(decidedAt ? [[t("detail.decidedAt"), decidedAt] as [ReactNode, ReactNode]] : []),
              ...(request.decisionNote
                ? [[t("detail.decisionNote"), request.decisionNote] as [ReactNode, ReactNode]]
                : []),
            ]}
          />
        </>
      )}
    </Card>
  );
}

function BookingCard({ review, locale }: { review: CancellationReview; locale: Locale }) {
  const t = useTranslations("cancellations");
  const { booking } = review;
  const tickets = ticketSummary(booking.tickets);
  const paid = paidPayment(booking.payments);
  const payment = paid
    ? t("detail.paymentLine", {
        amount: formatCurrency(Number(paid.amount)),
        status: t(`detail.paymentStatus.${paid.status}`),
        // A refunded attempt shows the refund moment (the cancellation), not the payment time.
        time: (() => {
          const at = paid.status === "refunded" ? booking.cancelledAt : paid.resolvedAt;
          return at ? formatDateTime(at, locale) : "";
        })(),
      }).trim()
    : `${formatCurrency(Number(booking.total))} · ${t(`detail.paymentStatus.${booking.paymentStatus}`)}`;
  return (
    <Card testId="review-booking">
      <div className="flex items-center justify-between gap-2">
        <h2 className="text-base font-semibold">{t("detail.booking")}</h2>
        <span
          className={cn(
            "inline-flex items-center rounded-full border px-2.5 py-1 text-caption font-semibold whitespace-nowrap",
            BOOKING_TONE[booking.status],
          )}
        >
          {t(`detail.bookingStatus.${booking.status}`)}
        </span>
      </div>
      <ul className="flex flex-col gap-3">
        {booking.legs.map((leg, index) => (
          <li key={leg.trip.id} className="flex flex-col gap-0.5">
            {booking.legs.length > 1 ? (
              <span className="text-caption text-muted">
                {index === 0 ? t("detail.outbound") : t("detail.return")}
              </span>
            ) : null}
            <span className="text-base leading-snug font-semibold lg:text-lg">
              {routeLabel(leg.trip.origin, leg.trip.destination, locale)}
            </span>
            <span className="text-sm text-muted tabular-nums">
              {t("detail.legLine", {
                time: formatDepartureTime(leg.trip.departureAt, locale),
                seats: legSeats(leg),
              })}
            </span>
          </li>
        ))}
      </ul>
      <div className="h-px bg-line" />
      <Rows
        rows={[
          [t("detail.passengers"), booking.passengers.map((p) => p.fullName).join(", ")],
          [t("detail.tickets"), t(`detail.ticketState.${tickets.state}`, { ...tickets })],
          [
            t("detail.payment"),
            <span key="payment" className="tabular-nums">
              {payment}
            </span>,
          ],
        ]}
      />
    </Card>
  );
}

function CustomerCard({ review, locale }: { review: CancellationReview; locale: Locale }) {
  const t = useTranslations("cancellations.detail");
  const { customer } = review;
  const label = {
    pending: t("previousPending"),
    approved: t("previousApproved"),
    rejected: t("previousRejected"),
    withdrawn: t("previousWithdrawn"),
    lapsed: t("previousLapsed"),
  };
  return (
    <Card testId="review-customer">
      <h2 className="text-base font-semibold">{t("customer")}</h2>
      <Rows
        rows={[
          [t("name"), customer.name],
          [
            t("email"),
            <span key="email" className="break-all">
              {customer.email}
            </span>,
          ],
          [t("memberSince"), formatMonthYear(customer.memberSince, locale)],
          [
            t("paidBookings"),
            <span key="paid" className="tabular-nums">
              {customer.paidBookings}
            </span>,
          ],
        ]}
      />
      <div className="h-px bg-line" />
      <h3 className="text-sm font-semibold">{t("previous")}</h3>
      <Rows
        rows={previousRows(customer.previous).map(({ status, count }) => [
          label[status],
          <span key={status} className="tabular-nums">
            {count}
          </span>,
        ])}
      />
    </Card>
  );
}

function Skeleton() {
  return (
    <div aria-hidden="true" className="flex flex-col gap-4" data-testid="review-loading">
      <div className="h-8 w-64 animate-pulse rounded-field bg-divider/60" />
      {[0, 1].map((i) => (
        <div key={i} className="h-40 animate-pulse rounded-card border border-line bg-surface" />
      ))}
    </div>
  );
}

function NotFound() {
  const t = useTranslations();
  return (
    <div data-testid="review-not-found" className="flex flex-col gap-4">
      <BackLink />
      <div className="flex flex-col gap-2 rounded-card border-2 border-dashed border-divider p-6 text-center">
        <h1 className="text-heading font-bold">{t("errors.CANCELLATION_REQUEST_NOT_FOUND")}</h1>
        <p className="text-lead text-muted">{t("cancellations.detail.notFoundBody")}</p>
      </div>
    </div>
  );
}

/** A2 (desktop) and A7 (mobile, sticky decision bar) for one cancellation request. */
export function ReviewPage({ requestId }: { requestId: string }) {
  const t = useTranslations("cancellations");
  const locale = useLocale() as Locale;
  const router = useRouter();
  const query = useCancellationReview(requestId);
  const [open, setOpen] = useState<OpenDialog>(null);
  const decisionHeadingRef = useRef<HTMLHeadingElement>(null);

  const error = query.error ? parseApiError(query.error) : null;
  if (error?.status === 404) return <NotFound />;
  if (query.isPending) return <Skeleton />;
  if (!query.data) {
    return (
      <div className="flex flex-col gap-4">
        <BackLink />
        <Alert tone="error">
          <div className="flex flex-wrap items-center gap-3">
            <span>{t("detail.loadError")}</span>
            <Button intent="outline" size="sm" onClick={() => void query.refetch()}>
              {t("retry")}
            </Button>
          </div>
        </Alert>
      </div>
    );
  }

  const review = query.data;
  const decidable = isDecidable(review.request);
  const approvable = canApprove(review.booking.tickets);
  const close = () => {
    setOpen(null);
  };
  const onExit = (exit: DecisionExit) => {
    setOpen(null);
    if (exit.kind === "stale") {
      // The hooks already invalidated the queue, the count and this review.
      router.push(staleQueueHref(review.booking.reference, exit.reason));
    } else if (exit.kind === "gone") {
      void query.refetch();
    } else {
      // The buttons that opened the dialog are gone: hand focus to the outcome.
      requestAnimationFrame(() => decisionHeadingRef.current?.focus());
    }
  };

  return (
    <div
      data-testid="cancellation-review"
      className={cn("flex flex-col gap-4", decidable && "max-lg:pb-20")}
    >
      <BackLink />
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1.5">
        <h1 className="text-heading leading-tight font-bold lg:text-title">
          {t("detail.title", { reference: review.booking.reference })}
        </h1>
        <ResultBadge status={review.request.status} />
      </div>
      <div className="flex flex-col gap-4 lg:grid lg:grid-cols-[minmax(0,1fr)_340px] lg:grid-rows-[auto_1fr] lg:items-start lg:gap-x-6">
        <div className="lg:col-start-1 lg:row-start-1">
          <RequestCard review={review} locale={locale} decisionHeadingRef={decisionHeadingRef} />
        </div>
        {/* Below lg the customer comes before the booking (A7). */}
        <div className="flex flex-col gap-3.5 lg:col-start-2 lg:row-span-2 lg:row-start-1">
          <CustomerCard review={review} locale={locale} />
          {decidable ? (
            <Card className="max-lg:hidden" testId="review-actions">
              <Button
                block
                size="lg"
                data-testid="review-approve"
                disabled={!approvable}
                onClick={() => {
                  setOpen("approve");
                }}
              >
                {t("approve.action")}
              </Button>
              {approvable ? null : (
                <p className="text-sm text-warn-foreground" data-testid="review-approve-blocked">
                  {t("blocked.checked_in")}
                </p>
              )}
              <Button
                block
                size="lg"
                intent="danger-outline"
                data-testid="review-reject"
                onClick={() => {
                  setOpen("reject");
                }}
              >
                {t("reject.action")}
              </Button>
            </Card>
          ) : null}
        </div>
        <div className="lg:col-start-1 lg:row-start-2">
          <BookingCard review={review} locale={locale} />
        </div>
      </div>

      {decidable ? (
        <div
          role="group"
          aria-label={t("detail.actions")}
          data-testid="review-sticky-actions"
          className="fixed inset-x-0 bottom-0 z-20 flex flex-wrap gap-x-2.5 gap-y-2 border-t border-line bg-surface px-4 pt-3 pb-[max(1.25rem,env(safe-area-inset-bottom))] lg:hidden"
        >
          {approvable ? null : (
            <p className="w-full text-sm text-warn-foreground">{t("blocked.checked_in")}</p>
          )}
          <Button
            size="lg"
            intent="danger-outline"
            className="flex-1"
            onClick={() => {
              setOpen("reject");
            }}
          >
            {t("detail.rejectShort")}
          </Button>
          <Button
            size="lg"
            className="flex-1"
            disabled={!approvable}
            onClick={() => {
              setOpen("approve");
            }}
          >
            {t("detail.approveShort")}
          </Button>
        </div>
      ) : null}

      {open === "approve" ? (
        <ApproveDialog review={review} onClose={close} onExit={onExit} />
      ) : null}
      {open === "reject" ? <RejectDialog review={review} onClose={close} onExit={onExit} /> : null}
    </div>
  );
}
