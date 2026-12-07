"use client";

import { useTranslations } from "next-intl";
import { formatTime } from "@/lib/format-date";
import { cn } from "@/lib/utils";
import type { CheckInHistoryItem } from "../types";
import { CancelledLaterChip, SeatChip, useWho } from "./check-in-parts";

const CELL = "py-2.5 pr-3.5 last:pr-0";

/** Check-ins of one trip, newest first as received: one divided card on mobile, a table from md (C10). */
export function HistoryList({
  items,
  viewerId,
}: {
  items: CheckInHistoryItem[];
  viewerId: string;
}) {
  const t = useTranslations("checkIn");
  const who = useWho();
  if (items.length === 0) {
    return (
      <p data-testid="history-empty" className="py-6 text-center text-muted">
        {t("emptyHistory")}
      </p>
    );
  }
  return (
    <>
      <ul className="flex flex-col divide-y divide-line rounded-card border border-line bg-surface px-3 md:hidden">
        {items.map((i) => (
          <li key={i.ticketId} data-testid="history-row" className="flex items-center gap-3 py-2.5">
            <SeatChip seatNo={i.seatNo} checkedIn />
            <div className="min-w-0 flex-1">
              <p className="truncate font-semibold">{i.passengerName}</p>
              <p className="text-caption text-muted tabular-nums">
                {i.bookingReference} · {who.staff(i, viewerId)} ({who.method(i.method)})
              </p>
              {i.bookingCancelled ? (
                <div className="mt-1">
                  <CancelledLaterChip short />
                </div>
              ) : null}
            </div>
            <b className="flex-none text-sm tabular-nums">{formatTime(i.at)}</b>
          </li>
        ))}
      </ul>
      <div className="hidden overflow-x-auto md:block">
        <table className="w-full border-collapse text-left">
          <thead>
            <tr className="border-b border-line text-caption text-muted">
              <th scope="col" className={cn(CELL, "font-semibold")}>
                {t("columns.time")}
              </th>
              <th scope="col" className={cn(CELL, "font-semibold")}>
                {t("columns.seat")}
              </th>
              <th scope="col" className={cn(CELL, "font-semibold")}>
                {t("columns.passenger")}
              </th>
              <th scope="col" className={cn(CELL, "font-semibold")}>
                {t("columns.booking")}
              </th>
              <th scope="col" className={cn(CELL, "font-semibold")}>
                {t("columns.staff")}
              </th>
              <th scope="col" className={cn(CELL, "font-semibold")}>
                {t("columns.method")}
              </th>
            </tr>
          </thead>
          <tbody>
            {items.map((i) => (
              <tr
                key={i.ticketId}
                data-testid="history-row"
                className="border-b border-line last:border-b-0"
              >
                <td className={cn(CELL, "tabular-nums")}>{formatTime(i.at)}</td>
                <td className={cn(CELL, "tabular-nums")}>{i.seatNo}</td>
                <td className={CELL}>
                  {i.passengerName}
                  {i.bookingCancelled ? (
                    <span className="ml-2">
                      <CancelledLaterChip short />
                    </span>
                  ) : null}
                </td>
                <td className={cn(CELL, "text-muted tabular-nums")}>{i.bookingReference}</td>
                <td className={CELL}>{who.staff(i, viewerId)}</td>
                <td className={cn(CELL, "text-muted")}>{who.method(i.method)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </>
  );
}
