"use client";

import { useTranslations } from "next-intl";
import { Button } from "@/components/button";
import { TextField } from "@/components/text-field";
import { formatTime } from "@/lib/format-date";
import { cn } from "@/lib/utils";
import type { ManifestRow } from "../types";
import { filterManifest } from "../utils/manifest";
import { CancelledLaterChip, SMALL_BUTTON, SeatChip, useWho } from "./check-in-parts";

export interface ManifestListProps {
  rows: ManifestRow[];
  query: string;
  onQuery: (q: string) => void;
  viewerId: string;
  /** Check-in buttons are shown: `can("manage", "CheckIn")` and the window is not closed. */
  canCheckIn: boolean;
  /** The ticket whose check-in is in flight. */
  busyTicketId: string | null;
  /** Buttons are shown but not usable (before the window opens, C9): grey outline. */
  disabled?: boolean;
  /** A check-in is in flight: every button waits, still primary. */
  waiting?: boolean;
  onCheckIn?: (row: ManifestRow) => void;
}

export interface RowProps {
  row: ManifestRow;
  viewerId: string;
  canCheckIn: boolean;
  busyTicketId: string | null;
  disabled?: boolean;
  waiting?: boolean;
  onCheckIn?: (row: ManifestRow) => void;
}

/** A row's check-in button: hidden once checked in or without the right; shared with the seat card. */
export function CheckInButton({
  row,
  canCheckIn,
  busyTicketId,
  disabled = false,
  waiting = false,
  onCheckIn,
}: RowProps) {
  const t = useTranslations("checkIn");
  if (row.checkIn || !canCheckIn || !onCheckIn) return null;
  const busy = busyTicketId === row.ticketId;
  return (
    <Button
      intent={disabled ? "outline" : "primary"}
      data-testid="manifest-check-in"
      disabled={busy || disabled || waiting}
      aria-busy={busy}
      className={cn(SMALL_BUTTON, disabled && "text-faint")}
      onClick={() => {
        onCheckIn(row);
      }}
    >
      {t("checkInAction")}
    </Button>
  );
}

export function CheckedInMark({
  row,
  viewerId,
  long,
}: {
  row: ManifestRow;
  viewerId: string;
  long: boolean;
}) {
  const t = useTranslations("checkIn");
  const who = useWho();
  if (!row.checkIn) return null;
  const time = formatTime(row.checkIn.at);
  return (
    <span className="font-semibold text-success-foreground tabular-nums">
      {long
        ? t("checkedInBy", {
            time,
            staff: who.staff(row.checkIn, viewerId),
            method: who.method(row.checkIn.method),
          })
        : t("checkedInAt", { time })}
    </span>
  );
}

function ManifestCard(props: RowProps) {
  const { row, viewerId } = props;
  const t = useTranslations("checkIn");
  return (
    <li data-testid="manifest-row" className="flex items-center gap-3 py-2.5">
      <SeatChip seatNo={row.seatNo} checkedIn={row.checkIn !== null} />
      <div className="min-w-0 flex-1">
        <p className="truncate font-semibold">{row.passengerName}</p>
        <p className="text-caption text-muted tabular-nums">
          {row.bookingReference}
          {row.bookingCancelled ? (
            <span data-testid="booking-cancelled-later"> · {t("bookingCancelledLater")}</span>
          ) : null}
        </p>
      </div>
      <div className="flex-none text-right text-sm">
        <CheckedInMark row={row} viewerId={viewerId} long={false} />
        <CheckInButton {...props} />
      </div>
    </li>
  );
}

const CELL = "py-2.5 pr-3.5 last:pr-0";

function ManifestTableRow(props: RowProps) {
  const { row, viewerId } = props;
  return (
    <tr data-testid="manifest-row" className="border-b border-line align-middle last:border-b-0">
      <td className={CELL}>
        <SeatChip seatNo={row.seatNo} checkedIn={row.checkIn !== null} />
      </td>
      <td className={cn(CELL, "font-semibold")}>{row.passengerName}</td>
      <td className={cn(CELL, "text-muted tabular-nums")}>{row.bookingReference}</td>
      <td className={cn(CELL, "text-sm")}>
        <CheckedInMark row={row} viewerId={viewerId} long />
        {row.bookingCancelled ? (
          <span className="ml-2">
            <CancelledLaterChip />
          </span>
        ) : null}
        <CheckInButton {...props} />
      </td>
    </tr>
  );
}

/** The manifest: a search box, one divided card on mobile (C3), a table from md (C4). */
export function ManifestList({
  rows,
  query,
  onQuery,
  viewerId,
  canCheckIn,
  busyTicketId,
  disabled,
  waiting,
  onCheckIn,
}: ManifestListProps) {
  const t = useTranslations("checkIn");
  const filtered = filterManifest(rows, query);
  const rowProps = { viewerId, canCheckIn, busyTicketId, disabled, waiting, onCheckIn };

  return (
    <div className="flex flex-col gap-3">
      {rows.length > 0 ? (
        <div className="relative md:w-80">
          <span
            aria-hidden="true"
            className="pointer-events-none absolute top-1/2 left-3.5 -translate-y-1/2 text-lg leading-none text-faint"
          >
            ⌕
          </span>
          <TextField
            id="manifest-search"
            field="manifest-search"
            type="search"
            label={t("search")}
            hideLabel
            placeholder={t("search")}
            autoComplete="off"
            value={query}
            className="h-11 pl-9 md:h-10"
            onChange={(e) => {
              onQuery(e.target.value);
            }}
          />
        </div>
      ) : null}
      {rows.length === 0 ? (
        <p data-testid="manifest-empty" className="py-6 text-center text-muted">
          {t("empty")}
        </p>
      ) : filtered.length === 0 ? (
        <p data-testid="manifest-no-match" className="py-6 text-center text-muted">
          {t("noMatch")}
        </p>
      ) : (
        <>
          <ul className="flex flex-col divide-y divide-line rounded-card border border-line bg-surface px-3 md:hidden">
            {filtered.map((row) => (
              <ManifestCard key={row.ticketId} row={row} {...rowProps} />
            ))}
          </ul>
          <div className="hidden overflow-x-auto md:block">
            <table className="w-full border-collapse text-left">
              <thead>
                <tr className="border-b border-line text-caption text-muted">
                  <th scope="col" className={cn(CELL, "w-16 font-semibold")}>
                    {t("columns.seat")}
                  </th>
                  <th scope="col" className={cn(CELL, "font-semibold")}>
                    {t("columns.passenger")}
                  </th>
                  <th scope="col" className={cn(CELL, "w-28 font-semibold")}>
                    {t("columns.booking")}
                  </th>
                  <th scope="col" className={cn(CELL, "w-56 font-semibold")}>
                    {t("columns.checkIn")}
                  </th>
                </tr>
              </thead>
              <tbody>
                {filtered.map((row) => (
                  <ManifestTableRow key={row.ticketId} row={row} {...rowProps} />
                ))}
              </tbody>
            </table>
          </div>
        </>
      )}
    </div>
  );
}
