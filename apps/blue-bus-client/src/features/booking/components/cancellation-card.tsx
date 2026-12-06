"use client";

import { useTranslations } from "next-intl";
import { useState, type ReactNode } from "react";
import { Alert } from "@/components/alert";
import { buttonVariants } from "@/components/button";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { parseApiError } from "@/lib/api-error";
import { cn } from "@/lib/utils";
import type { Booking } from "@/types/booking";
import { useWithdrawCancellationRequest } from "../api/use-bookings";
import {
  cancellationErrorAction,
  firstDepartureOf,
  formatDeadline,
  formatDeparture,
  formatStamp,
  type CancellationCard as CardModel,
  type CancellationErrorAction,
} from "../utils/cancellation";
import { CancelBookingDialog } from "./cancel-booking-dialog";
import { CancellationRequestDialog } from "./cancellation-request-dialog";
import { WithdrawRequestDialog } from "./withdraw-request-dialog";

const CARD = "flex flex-col gap-2.5 rounded-card border border-line bg-surface p-4 lg:p-5";
const WHY =
  "flex items-start gap-2.5 rounded-field border border-line bg-subtle px-3 py-2.5 text-sm leading-normal text-neutral-foreground";

function Icon({ d, className }: { d: ReactNode; className?: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2.2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className={cn("mt-0.5 size-4 flex-none", className)}
    >
      {d}
    </svg>
  );
}

const CLOCK = (
  <>
    <circle cx="12" cy="13" r="8" />
    <path d="M12 9v4l2.5 2" />
  </>
);
const SHIELD = (
  <>
    <path d="M9 12l2 2 4-4" />
    <path d="M12 3l7 3v5c0 4.5-3 8-7 10-4-2-7-5.5-7-10V6z" />
  </>
);
const LINES = <path d="M4 7h16M4 12h16M4 17h10" />;

function RuleLine({ icon, children }: { icon: ReactNode; children: ReactNode }) {
  return (
    <p className="flex items-start gap-2 text-sm leading-normal text-neutral-foreground">
      <Icon d={icon} className="text-faint" />
      <span>{children}</span>
    </p>
  );
}

function Why({ title, body, clock }: { title?: string; body: string; clock?: boolean }) {
  return (
    <div className={WHY}>
      {clock ? <Icon d={CLOCK} className="size-4.5" /> : null}
      <span>
        {title ? <b className="font-semibold text-ink">{title}</b> : null}
        {title ? " " : null}
        {body}
      </span>
    </div>
  );
}

function Heading({ children }: { children: ReactNode }) {
  return <h2 className="text-base font-semibold">{children}</h2>;
}

export interface CancellationCardProps {
  booking: Booking;
  /** `cancellationCard(booking, serverNow)` for a confirmed booking. */
  card: CardModel;
  onRefetch: () => void;
}

/**
 * The cancellation card of a confirmed booking (after the tickets card):
 * C1 "request cancellation", C3/CD1 the pending request, C5 rejected, C6 the
 * reasons it cannot be requested. It stays mounted while the booking is
 * confirmed so an open dialog survives the card switching view at the
 * deadline; the dialog then shows the server's answer.
 */
export function CancellationCard({ booking, card, onRefetch }: CancellationCardProps) {
  const t = useTranslations("cancellation");
  const tRoot = useTranslations();
  const locale = useTimeLocale();
  const [dialog, setDialog] = useState<"request" | "withdraw" | null>(null);
  const withdraw = useWithdrawCancellationRequest(booking.id);
  const [withdrawFailure, setWithdrawFailure] = useState<CancellationErrorAction | null>(null);
  // A failure belongs to one view of one request: drop it when either changes.
  const failureKey = `${card.view}:${booking.cancellation.request?.id ?? ""}`;
  const [prevFailureKey, setPrevFailureKey] = useState(failureKey);
  if (failureKey !== prevFailureKey) {
    setPrevFailureKey(failureKey);
    setWithdrawFailure(null);
  }
  const closeDialog = () => {
    setDialog(null);
  };

  const withdrawNow = () => {
    if (withdraw.isPending) return;
    setWithdrawFailure(null);
    withdraw.mutate(undefined, {
      onError: (raw) => {
        const action = cancellationErrorAction(parseApiError(raw));
        setWithdrawFailure(action);
        if (action.refetch) onRefetch();
      },
    });
  };

  let body: ReactNode = null;
  switch (card.view) {
    case "request":
      body = (
        <section data-testid="cancellation-card" data-view="request" className={CARD}>
          <Heading>{t("card.title")}</Heading>
          <RuleLine icon={CLOCK}>
            {t("card.deadlineLabel")}{" "}
            <b className="font-semibold text-ink tabular-nums" data-testid="cancellation-deadline">
              {formatDeadline(card.deadline, locale)}
            </b>{" "}
            {t("card.deadlineNote")}
          </RuleLine>
          <RuleLine icon={SHIELD}>{t("card.review")}</RuleLine>
          {booking.legs.length > 1 ? (
            <RuleLine icon={LINES}>{t("card.wholeBooking")}</RuleLine>
          ) : null}
          <button
            type="button"
            data-testid="cancellation-open"
            onClick={() => {
              setDialog("request");
            }}
            className={cn(
              buttonVariants({ intent: "danger", size: "lg", block: true }),
              "mt-0.5 border border-danger-border bg-surface font-semibold",
            )}
          >
            {t("card.open")}
          </button>
        </section>
      );
      break;
    case "pending": {
      const { request } = card;
      body = (
        <section data-testid="cancellation-card" data-view="pending" className={CARD}>
          <Heading>{t("pending.cardTitle")}</Heading>
          <dl className="grid grid-cols-[auto_1fr] gap-x-3.5 gap-y-1.5 text-sm">
            <dt className="text-muted">{t("pending.reason")}</dt>
            <dd className="font-medium">{t(`reasons.${request.reason}`)}</dd>
            {request.note ? (
              <>
                <dt className="text-muted">{t("pending.note")}</dt>
                <dd className="font-medium wrap-break-word whitespace-pre-line">{request.note}</dd>
              </>
            ) : null}
          </dl>
          <p className="text-caption leading-normal text-muted">
            {t("pending.lapseNote", {
              departure: formatDeparture(firstDepartureOf(booking), locale),
            })}
          </p>
          {withdrawFailure?.messageKey ? (
            <Alert tone="error" data-testid="cancellation-error">
              {tRoot(withdrawFailure.messageKey)}
            </Alert>
          ) : null}
          <button
            type="button"
            data-testid="cancellation-withdraw"
            disabled={withdraw.isPending}
            aria-busy={withdraw.isPending}
            onClick={() => {
              // One tap before the deadline; after it, withdrawing is final, so ask.
              if (card.withdrawNeedsConfirm) setDialog("withdraw");
              else withdrawNow();
            }}
            className={cn(
              buttonVariants({ intent: "outline", size: "lg", block: true }),
              "mt-0.5 font-semibold",
            )}
          >
            {t("pending.withdraw")}
          </button>
        </section>
      );
      break;
    }
    case "rejected": {
      const { request } = card;
      body = (
        <section data-testid="cancellation-card" data-view="rejected" className={CARD}>
          <Heading>{t("rejected.title")}</Heading>
          {request.decidedAt ? (
            <span className="-mt-1 text-sm text-muted tabular-nums">
              {t("rejected.decidedAt", { time: formatStamp(request.decidedAt, locale) })}
            </span>
          ) : null}
          {request.decisionNote ? (
            <>
              <span className="text-sm font-semibold">{t("rejected.noteLabel")}</span>
              <blockquote className="-mt-1 border-l-3 border-divider py-0.5 pl-2.5 text-sm leading-relaxed wrap-break-word whitespace-pre-line text-neutral-foreground">
                {request.decisionNote}
              </blockquote>
            </>
          ) : null}
          <Why body={t("rejected.body")} />
        </section>
      );
      break;
    }
    case "blocked": {
      let why: ReactNode;
      if (card.reason === "past_cutoff") {
        why = (
          <Why
            clock
            title={t("blocked.pastCutoffTitle")}
            body={t("blocked.past_cutoffUntil", {
              deadline: formatDeadline(booking.cancellation.requestDeadline, locale),
            })}
          />
        );
      } else if (card.reason === "past_cutoff_at_booking") {
        why = (
          <Why title={t("blocked.pastCutoffTitle")} body={t("blocked.past_cutoff_at_booking")} />
        );
      } else if (card.reason === "lapsed") {
        why = <Why body={t("blocked.lapsed")} />;
      } else {
        why = <Why title={t("blocked.cannotTitle")} body={t(`blocked.${card.reason}`)} />;
      }
      body = (
        <section data-testid="cancellation-card" data-view={card.reason} className={CARD}>
          <Heading>
            {card.reason === "lapsed" ? t("blocked.lapsedTitle") : t("blocked.title")}
          </Heading>
          {why}
        </section>
      );
      break;
    }
    default:
      body = null;
  }

  return (
    <>
      {body}
      {dialog === "request" ? (
        <CancellationRequestDialog booking={booking} onClose={closeDialog} onRefetch={onRefetch} />
      ) : null}
      {dialog === "withdraw" ? (
        <WithdrawRequestDialog booking={booking} onClose={closeDialog} onRefetch={onRefetch} />
      ) : null}
    </>
  );
}

export interface UnpaidCancelProps {
  booking: Booking;
  /** The payment's result is not known yet: cancelling waits for it (P4). */
  awaiting: boolean;
  onRefetch: () => void;
}

/** C7: under the pay button, the red "cancel this booking" link, or why it waits. */
export function UnpaidCancel({ booking, awaiting, onRefetch }: UnpaidCancelProps) {
  const t = useTranslations("cancellation.unpaid");
  const [open, setOpen] = useState(false);
  if (awaiting && !open) {
    return (
      <p data-testid="cancel-booking-awaiting" className="text-center text-caption text-muted">
        {t("awaiting")}
      </p>
    );
  }
  return (
    <>
      {awaiting ? null : (
        <button
          type="button"
          data-testid="cancel-booking-open"
          onClick={() => {
            setOpen(true);
          }}
          className="-my-1 flex min-h-touch items-center justify-center rounded-field text-lead font-semibold text-danger hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand"
        >
          {t("link")}
        </button>
      )}
      {open ? (
        <CancelBookingDialog
          booking={booking}
          onClose={() => {
            setOpen(false);
          }}
          onRefetch={onRefetch}
        />
      ) : null}
    </>
  );
}
