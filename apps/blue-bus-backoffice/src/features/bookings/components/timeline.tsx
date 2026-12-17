"use client";

import { useLocale, useTranslations } from "next-intl";
import { formatCurrency } from "@/lib/format-currency";
import { formatDateTimeWithYear, type Locale } from "@/lib/format-date";
import { cn } from "@/lib/utils";
import { useActorLabel } from "../hooks/use-actor-label";
import {
  PAYMENT_STATUSES,
  type CancellationReason,
  type CancellationRequestView,
  type FailureReason,
  type TimelineEvent,
} from "../types";
import { CANCELLATION_REASON_KEY, cancellationReasonKey, TIMELINE_KIND_KEY } from "../utils/labels";
import { bool, num, oneOf, str, strList } from "../utils/timeline-data";
import { CardHead, DetailCard } from "./detail-parts";

type Dot = "brand" | "ok" | "danger" | "warn";

const DOT: Record<Dot, string> = {
  brand: "bg-brand",
  ok: "bg-success",
  danger: "bg-danger",
  warn: "bg-pending",
};

const FAILURES: readonly FailureReason[] = [
  "card_declined",
  "insufficient_funds",
  "bank_unavailable",
  "expired_card",
  "payment_cancelled",
];
const CANCEL_REASONS = Object.keys(CANCELLATION_REASON_KEY) as CancellationReason[];
const REQUEST_REASONS: readonly CancellationRequestView["reason"][] = [
  "change_of_plans",
  "illness_emergency",
  "wrong_booking",
  "other",
];
const METHODS = ["qr", "manual"] as const;

const money = (amount: string | null) =>
  amount !== null && Number.isFinite(Number(amount)) ? formatCurrency(Number(amount)) : null;

interface Line {
  title: string;
  detail: string[];
  dot: Dot;
}

/** What the lines need from the booking itself. */
interface Own {
  /** The booking's own total (decimal string): its share of a succeeded payment. */
  total: string;
  /** The booking's own trip is cancelled. */
  tripCancelled: boolean;
}

function useEventLine({ total: ownTotal, tripCancelled }: Own): (e: TimelineEvent) => Line {
  const t = useTranslations("bookings");
  const d = useTranslations("bookings.detail");
  const base = (e: TimelineEvent) =>
    Object.hasOwn(TIMELINE_KIND_KEY, e.kind) ? t(TIMELINE_KIND_KEY[e.kind]) : e.kind;
  const quoted = (text: string | null) => (text ? [d("timeline.quoted", { text })] : []);

  return (e) => {
    const data = e.data;
    switch (e.kind) {
      case "payment_result": {
        const status = oneOf(str(data, "status"), PAYMENT_STATUSES);
        const failure = oneOf(str(data, "failureReason"), FAILURES);
        const total = money(str(data, "orderTotal"));
        const others = strList(data, "others");
        const detail: string[] = [];
        if (failure) detail.push(d(`payment.failure.${failure}`));
        if (bool(data, "late")) detail.push(d("timeline.late"));
        if (others.length > 0 && total) {
          detail.push(d("timeline.paidWith", { refs: others.join(", "), total }));
        }
        const own = status === "succeeded" ? money(ownTotal) : null;
        return {
          title: own
            ? d("timeline.paymentResult.succeededAmount", { amount: own })
            : status
              ? d(`timeline.paymentResult.${status}`)
              : base(e),
          detail,
          dot:
            status === "succeeded"
              ? "ok"
              : status === "failed" || status === "expired"
                ? "danger"
                : status === "refund_required"
                  ? "warn"
                  : "brand",
        };
      }
      case "confirmed": {
        const count = num(data, "tickets");
        return {
          title: count === null ? base(e) : d("timeline.confirmed", { count }),
          detail: [],
          dot: "ok",
        };
      }
      case "request_created": {
        const reason = oneOf(str(data, "reason"), REQUEST_REASONS);
        const note = str(data, "note");
        const label = reason ? d(`cancellation.requestReason.${reason}`) : null;
        return {
          title: base(e),
          detail:
            label && note
              ? [d("timeline.requestDetail", { reason: label, note })]
              : label
                ? [label]
                : quoted(note),
          dot: "warn",
        };
      }
      case "request_approved":
      case "request_rejected":
        return {
          title: base(e),
          detail: quoted(str(data, "decisionNote")),
          dot: e.kind === "request_approved" ? "ok" : "danger",
        };
      case "checked_in": {
        const name = str(data, "passengerName");
        const seat = str(data, "seatNo");
        const method = oneOf(str(data, "method"), METHODS);
        return {
          title: name && seat ? d("timeline.checkedIn", { name, seat }) : base(e),
          detail: method ? [d(`timeline.method.${method}`)] : [],
          dot: "ok",
        };
      }
      case "cancelled": {
        const reason = oneOf(str(data, "reason"), CANCEL_REASONS);
        if (reason === "admin") {
          return {
            title: d("timeline.adminCancelled"),
            detail: quoted(str(data, "note")),
            dot: "danger",
          };
        }
        return {
          title: base(e),
          detail: reason ? [t(cancellationReasonKey(reason, tripCancelled))] : [],
          dot: "danger",
        };
      }
      case "refunded": {
        const amount = money(str(data, "amount"));
        return {
          title: amount ? d("timeline.refunded", { amount }) : base(e),
          detail: [],
          dot: "brand",
        };
      }
      case "expired":
      case "request_lapsed":
        return { title: base(e), detail: [], dot: "danger" };
      default:
        return { title: base(e), detail: [], dot: "brand" };
    }
  };
}

/**
 * The booking's timeline (ABK-05), in the API's order (oldest first). A
 * succeeded payment carries the booking's own amount (`total`); a trip
 * cancel names the operator only when `tripCancelled`.
 */
export function Timeline({ events, total, tripCancelled }: { events: TimelineEvent[] } & Own) {
  const t = useTranslations("bookings.detail.timeline");
  const locale = useLocale() as Locale;
  const lineOf = useEventLine({ total, tripCancelled });
  const actorOf = useActorLabel();
  return (
    <DetailCard testId="booking-timeline">
      <CardHead title={t("title")} />
      {events.length === 0 ? (
        <p className="text-sm text-muted">{t("empty")}</p>
      ) : (
        <ol className="flex flex-col">
          {events.map((e, i) => {
            const line = lineOf(e);
            return (
              <li
                // The API's order is the identity: events have no id and may share a time.
                key={`${String(i)}-${e.kind}`}
                className="relative flex gap-3 pb-4 last:pb-0"
              >
                {i < events.length - 1 ? (
                  <span
                    aria-hidden="true"
                    className="absolute top-4 bottom-0 left-[5px] w-px bg-line"
                  />
                ) : null}
                <span
                  aria-hidden="true"
                  className={cn("mt-1.5 size-[11px] flex-none rounded-full", DOT[line.dot])}
                />
                <div className="flex min-w-0 flex-col gap-0.5">
                  <span className="text-sm font-semibold">{line.title}</span>
                  {line.detail.map((text) => (
                    <span key={text} className="text-sm break-words text-muted">
                      {text}
                    </span>
                  ))}
                  <span className="text-caption text-faint tabular-nums">
                    {`${formatDateTimeWithYear(e.at, locale)} · ${actorOf(e.actor)}`}
                  </span>
                </div>
              </li>
            );
          })}
        </ol>
      )}
    </DetailCard>
  );
}
