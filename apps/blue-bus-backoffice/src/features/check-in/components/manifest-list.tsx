"use client";

import { useTranslations } from "next-intl";
import { Button } from "@/components/button";
import { TextField } from "@/components/text-field";
import { formatTime } from "@/lib/format-date";
import type { ManifestRow } from "../types";
import { filterManifest } from "../utils/manifest";
import { CancelledLaterChip, SeatChip, useWho } from "./check-in-parts";

export interface ManifestListProps {
  rows: ManifestRow[];
  query: string;
  onQuery: (q: string) => void;
  viewerId: string;
  /** Check-in buttons are shown: `can("manage", "CheckIn")` and the window is not closed. */
  canCheckIn: boolean;
  /** The ticket whose check-in is in flight. */
  busyTicketId: string | null;
  /** Buttons are shown but not usable (before the window opens, C9). */
  disabled?: boolean;
  onCheckIn?: (row: ManifestRow) => void;
}

interface RowProps {
  row: ManifestRow;
  viewerId: string;
  canCheckIn: boolean;
  busyTicketId: string | null;
  disabled?: boolean;
  onCheckIn?: (row: ManifestRow) => void;
}

function CheckInButton({
  row,
  canCheckIn,
  busyTicketId,
  disabled = false,
  onCheckIn,
  className,
}: RowProps & { className?: string }) {
  const t = useTranslations("checkIn");
  if (row.checkIn || !canCheckIn || !onCheckIn) return null;
  const busy = busyTicketId === row.ticketId;
  return (
    <Button
      size="sm"
      data-testid="manifest-check-in"
      disabled={busy || disabled}
      aria-busy={busy}
      className={className}
      onClick={() => {
        onCheckIn(row);
      }}
    >
      {t("checkInAction")}
    </Button>
  );
}

function CheckedInMark({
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
  return (
    <li
      data-testid="manifest-row"
      className="flex items-center gap-3 rounded-card border border-line bg-surface p-3 md:hidden"
    >
      <SeatChip seatNo={row.seatNo} checkedIn={row.checkIn !== null} />
      <div className="min-w-0 flex-1">
        <p className="truncate font-semibold">{row.passengerName}</p>
        <p className="text-caption text-muted tabular-nums">{row.bookingReference}</p>
        {row.bookingCancelled ? (
          <div className="mt-1">
            <CancelledLaterChip />
          </div>
        ) : null}
      </div>
      <div className="flex-none text-right text-sm">
        <CheckedInMark row={row} viewerId={viewerId} long={false} />
        <CheckInButton {...props} />
      </div>
    </li>
  );
}

function ManifestTableRow(props: RowProps) {
  const { row, viewerId } = props;
  return (
    <tr data-testid="manifest-row" className="border-b border-line align-middle last:border-b-0">
      <td className="px-3.5 py-3">
        <SeatChip seatNo={row.seatNo} checkedIn={row.checkIn !== null} />
      </td>
      <td className="px-3.5 py-3 font-semibold">{row.passengerName}</td>
      <td className="px-3.5 py-3 text-muted tabular-nums">{row.bookingReference}</td>
      <td className="px-3.5 py-3 text-sm">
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

/** The manifest: a search box, cards on mobile (C3), a table from md (C4). */
export function ManifestList({
  rows,
  query,
  onQuery,
  viewerId,
  canCheckIn,
  busyTicketId,
  disabled,
  onCheckIn,
}: ManifestListProps) {
  const t = useTranslations("checkIn");
  const filtered = filterManifest(rows, query);
  const rowProps = { viewerId, canCheckIn, busyTicketId, disabled, onCheckIn };

  return (
    <div className="flex flex-col gap-3">
      {rows.length > 0 ? (
        <TextField
          id="manifest-search"
          field="manifest-search"
          type="search"
          label={<span className="sr-only">{t("search")}</span>}
          placeholder={t("search")}
          autoComplete="off"
          value={query}
          onChange={(e) => {
            onQuery(e.target.value);
          }}
        />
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
          <ul className="flex flex-col gap-2 md:hidden">
            {filtered.map((row) => (
              <ManifestCard key={row.ticketId} row={row} {...rowProps} />
            ))}
          </ul>
          <div className="hidden overflow-x-auto rounded-card border border-line bg-surface md:block">
            <table className="w-full border-collapse text-left">
              <thead>
                <tr className="border-b border-line bg-surface-muted text-caption text-muted">
                  <th scope="col" className="px-3.5 py-2.5 font-semibold">
                    {t("columns.seat")}
                  </th>
                  <th scope="col" className="px-3.5 py-2.5 font-semibold">
                    {t("columns.passenger")}
                  </th>
                  <th scope="col" className="px-3.5 py-2.5 font-semibold">
                    {t("columns.booking")}
                  </th>
                  <th scope="col" className="px-3.5 py-2.5 font-semibold">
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
