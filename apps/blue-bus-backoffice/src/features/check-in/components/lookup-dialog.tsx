"use client";

import { useTranslations } from "next-intl";
import { useEffect, useId, useRef, useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { ModalDialog } from "@/components/modal-dialog";
import { TextField } from "@/components/text-field";
import { errorMessageKey } from "@/features/auth";
import { parseApiError } from "@/lib/api-error";
import { formatTime } from "@/lib/format-date";
import { cn } from "@/lib/utils";
import { useCheckIn, useLookup } from "../api/use-check-in";
import type { CheckInVerdict, LookupResult } from "../types";
import { checkInSummary } from "../utils/verdict";
import { SMALL_BUTTON, SeatChip, useWho } from "./check-in-parts";
import { VerdictCard } from "./verdict-card";

/** Every ticket of the booking on this trip; the server skips the ones already checked in. */
export function bookingTicketIds(result: LookupResult): string[] {
  return result.tickets.map((v) => v.ticketId);
}

/** The tickets a "เช็กอินทั้งหมด" would newly check in. */
export function validCount(result: LookupResult): number {
  return result.tickets.filter((v) => v.outcome === "valid").length;
}

const PAYMENT_STATUSES = new Set([
  "succeeded",
  "paid",
  "pending",
  "failed",
  "expired",
  "refund_required",
  "refunded",
]);

const seatList = (vs: CheckInVerdict[]): string => vs.map((v) => v.seatNo).join(", ");

export interface LookupViewProps {
  reference: string;
  /** Null until the first lookup lands. */
  result: LookupResult | null;
  loading: boolean;
  /** The lookup's or the check-in's API error code. */
  errorCode: string | null;
  /** The last check-in call's per-ticket results. */
  checkInResults: CheckInVerdict[] | null;
  busy: boolean;
  canCheckIn: boolean;
  viewerId: string;
  onCheckIn: (ticketIds: string[]) => void;
  onClose: () => void;
}

/** C5: the booking's tickets with a per-ticket and a whole-booking check-in. */
export function LookupView({
  reference,
  result,
  loading,
  errorCode,
  checkInResults,
  busy,
  canCheckIn,
  viewerId,
  onCheckIn,
  onClose,
}: LookupViewProps) {
  const t = useTranslations("checkIn");
  const tRoot = useTranslations();
  const who = useWho();
  const titleId = useId();
  const doneRef = useRef<HTMLButtonElement | null>(null);

  const summary = checkInResults ? checkInSummary(checkInResults) : null;
  const refusedOutcomes = summary ? [...new Set(summary.refused.map((v) => v.outcome))] : [];
  const valid = result ? validCount(result) : 0;
  const notFound = errorCode === "BOOKING_NOT_FOUND";

  return (
    <ModalDialog
      busy={busy}
      onClose={onClose}
      initialFocusRef={doneRef}
      labelledBy={titleId}
      testId="lookup-dialog"
      className="lg:w-130"
    >
      <div className="flex flex-col gap-1">
        <h2 id={titleId} className="text-lg font-bold tabular-nums">
          {result
            ? t("lookup.heading", { reference: result.bookingReference })
            : notFound
              ? t("lookup.title")
              : t("lookup.titleFor", { reference })}
        </h2>
        {result && !result.outcome ? (
          <p className="text-sm text-muted" data-testid="lookup-sub">
            {t("lookup.seatsInTrip", {
              count: result.tickets.length,
              payment: PAYMENT_STATUSES.has(result.paymentStatus)
                ? t(`lookup.paymentStatus.${result.paymentStatus}`)
                : t("lookup.paymentStatus.pending"),
            })}
          </p>
        ) : null}
      </div>

      {loading && !result ? (
        <p className="py-3 text-sm text-muted" role="status" data-testid="lookup-loading">
          …
        </p>
      ) : null}

      {notFound ? (
        <div className="flex flex-col gap-2.5" data-testid="lookup-not-found">
          <TextField
            id="lookup-not-found-reference"
            field="lookup-not-found-reference"
            label={<span className="sr-only">{t("lookup.referenceLabel")}</span>}
            value={reference}
            readOnly
          />
          <Alert tone="warn">{t("lookup.bookingNotFound")}</Alert>
          <p className="text-sm text-muted">{t("lookup.wrongTripHint")}</p>
        </div>
      ) : errorCode ? (
        <Alert tone="error" data-testid="lookup-error">
          {tRoot(errorMessageKey(errorCode))}
        </Alert>
      ) : null}

      {summary && (summary.done.length > 0 || summary.skipped.length > 0) ? (
        <Alert tone="success" data-testid="lookup-summary-note">
          {summary.done.length > 0 && summary.skipped.length > 0
            ? t("resultSummary", {
                done: summary.done.length,
                seats: seatList(summary.done),
                skipped: summary.skipped.length,
                skippedSeats: seatList(summary.skipped),
              })
            : summary.done.length > 0
              ? t("resultDone", { count: summary.done.length, seats: seatList(summary.done) })
              : t("resultSkipped", {
                  count: summary.skipped.length,
                  seats: seatList(summary.skipped),
                })}
        </Alert>
      ) : null}
      {summary && summary.refused.length > 0 ? (
        <Alert tone="warn" data-testid="lookup-refused-note">
          <span>
            <b>{refusedOutcomes.map((o) => t(`outcome.${o}.title`)).join(" · ")}</b>
            {" · "}
            {t("resultRefused", {
              count: summary.refused.length,
              seats: seatList(summary.refused),
            })}
          </span>
        </Alert>
      ) : null}

      {result?.outcome ? (
        <VerdictCard
          verdict={{
            outcome: result.outcome,
            ticketId: "",
            passengerName: "",
            seatNo: "",
            bookingId: result.bookingId,
            bookingReference: result.bookingReference,
            bookingStatus: result.bookingStatus,
            paymentStatus: result.paymentStatus,
            checkIn: null,
            realTrip: null,
            opensAt: null,
          }}
          viewerId={viewerId}
          testId="lookup-booking-verdict"
        />
      ) : result ? (
        <ul className="flex flex-col divide-y divide-line" data-testid="lookup-tickets">
          {result.tickets.map((v) =>
            v.outcome === "valid" || (v.outcome === "already_checked_in" && v.checkIn) ? (
              <li
                key={v.ticketId}
                data-testid="lookup-ticket"
                data-outcome={v.outcome}
                className="flex items-center gap-3 py-2.5"
              >
                <SeatChip seatNo={v.seatNo} checkedIn={v.outcome !== "valid"} />
                <div className="min-w-0 flex-1">
                  <p className="truncate font-semibold">{v.passengerName}</p>
                  <p
                    className={cn(
                      "text-caption",
                      v.checkIn ? "font-semibold text-success-foreground" : "text-muted",
                    )}
                  >
                    {v.checkIn
                      ? t("lookup.checkedInLine", {
                          time: formatTime(v.checkIn.at),
                          staff: who.staff(v.checkIn, viewerId),
                        })
                      : t("lookup.usable")}
                  </p>
                </div>
                {v.outcome === "valid" && canCheckIn ? (
                  <Button
                    intent="outline"
                    className={SMALL_BUTTON}
                    data-testid="lookup-check-in"
                    disabled={busy}
                    onClick={() => {
                      onCheckIn([v.ticketId]);
                    }}
                  >
                    {t("checkInAction")}
                  </Button>
                ) : null}
              </li>
            ) : (
              <li
                key={v.ticketId}
                data-testid="lookup-ticket"
                data-outcome={v.outcome}
                className="py-2.5"
              >
                <VerdictCard verdict={v} viewerId={viewerId} testId="lookup-ticket-verdict" />
              </li>
            ),
          )}
        </ul>
      ) : null}

      {/* C5: inline and right-aligned on every width, the action last. */}
      <div className="mt-1 flex flex-wrap justify-end gap-2.5">
        <Button
          ref={doneRef}
          intent={summary ? "primary" : "outline"}
          size="sm"
          data-testid="lookup-done"
          disabled={busy}
          onClick={onClose}
        >
          {summary ? t("lookup.done") : t("lookup.close")}
        </Button>
        {!summary && canCheckIn && result && !result.outcome && valid >= 2 ? (
          <Button
            size="sm"
            data-testid="lookup-check-in-all"
            disabled={busy}
            onClick={() => {
              onCheckIn(bookingTicketIds(result));
            }}
          >
            {t("checkInAll", { count: valid })}
          </Button>
        ) : null}
      </div>
    </ModalDialog>
  );
}

export interface LookupDialogProps {
  tripId: string;
  reference: string;
  viewerId: string;
  canCheckIn: boolean;
  onClose: () => void;
}

/** Looks the reference up on mount; a check-in is followed by a second lookup. */
export function LookupDialog({
  tripId,
  reference,
  viewerId,
  canCheckIn,
  onClose,
}: LookupDialogProps) {
  const lookup = useLookup(tripId);
  const checkIn = useCheckIn(tripId);
  const [result, setResult] = useState<LookupResult | null>(null);
  const [checkInResults, setCheckInResults] = useState<CheckInVerdict[] | null>(null);
  const { mutate: runLookup } = lookup;

  useEffect(() => {
    runLookup(reference, { onSuccess: setResult });
  }, [reference, runLookup]);

  const errorCode = checkIn.error
    ? parseApiError(checkIn.error).code
    : lookup.error
      ? parseApiError(lookup.error).code
      : null;

  return (
    <LookupView
      reference={reference}
      result={result}
      loading={lookup.isPending}
      errorCode={errorCode}
      checkInResults={checkInResults}
      busy={checkIn.isPending || (lookup.isPending && result !== null)}
      canCheckIn={canCheckIn}
      viewerId={viewerId}
      onCheckIn={(ticketIds) => {
        setCheckInResults(null);
        checkIn.mutate(
          { ticketIds, method: "manual" },
          {
            onSuccess: (items) => {
              setCheckInResults(items);
              runLookup(reference, { onSuccess: setResult });
            },
          },
        );
      }}
      onClose={onClose}
    />
  );
}
