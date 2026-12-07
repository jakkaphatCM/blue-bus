"use client";

import { useTranslations } from "next-intl";
import { formatTime } from "@/lib/format-date";
import type { CheckInHistoryItem } from "../types";
import { CancelledLaterChip, SeatChip, useWho } from "./check-in-parts";

/** Check-ins of one trip, newest first as received: cards on mobile, a table from md (C10). */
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
      <ul className="flex flex-col gap-2 md:hidden">
        {items.map((i) => (
          <li
            key={i.ticketId}
            data-testid="history-row"
            className="flex items-center gap-3 rounded-card border border-line bg-surface p-3"
          >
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
      <div className="hidden overflow-x-auto rounded-card border border-line bg-surface md:block">
        <table className="w-full border-collapse text-left">
          <thead>
            <tr className="border-b border-line bg-surface-muted text-caption text-muted">
              <th scope="col" className="px-3.5 py-2.5 font-semibold">
                {t("columns.time")}
              </th>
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
                {t("columns.staff")}
              </th>
              <th scope="col" className="px-3.5 py-2.5 font-semibold">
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
                <td className="px-3.5 py-3 font-semibold tabular-nums">{formatTime(i.at)}</td>
                <td className="px-3.5 py-3">
                  <SeatChip seatNo={i.seatNo} checkedIn />
                </td>
                <td className="px-3.5 py-3">
                  {i.passengerName}
                  {i.bookingCancelled ? (
                    <span className="ml-2">
                      <CancelledLaterChip short />
                    </span>
                  ) : null}
                </td>
                <td className="px-3.5 py-3 text-muted tabular-nums">{i.bookingReference}</td>
                <td className="px-3.5 py-3">{who.staff(i, viewerId)}</td>
                <td className="px-3.5 py-3 text-muted">{who.method(i.method)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </>
  );
}
