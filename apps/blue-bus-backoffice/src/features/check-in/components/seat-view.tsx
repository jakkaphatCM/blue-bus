"use client";

import { useTranslations } from "next-intl";
import { useState } from "react";
import { SeatGrid } from "@/components/seat-grid";
import { formatTime } from "@/lib/format-date";
import { cn } from "@/lib/utils";
import type { Manifest, ManifestRow, ManifestSeat } from "../types";
import { seatCounts, seatInfos, type SeatInfo, type SeatLook } from "../utils/seats";
import { CancelledLaterChip } from "./check-in-parts";
import { CheckInButton, CheckedInMark } from "./manifest-list";

/** Seat and swatch colours per look (mockup M1): not arrived is the loudest. */
const LOOK_CLASS: Record<SeatLook, string> = {
  notArrived: "border-pending bg-pending font-bold text-ink",
  checkedIn: "border-success-border bg-success-subtle font-semibold text-success-foreground",
  empty: "border-line bg-surface font-medium text-disabled",
};

/** The corner mark that keeps the look readable without colour. */
const MARK: Partial<Record<SeatLook, { text: string; className: string }>> = {
  notArrived: { text: "!", className: "bg-ink text-surface" },
  checkedIn: { text: "✓", className: "bg-success text-surface" },
};

const LOOKS: SeatLook[] = ["checkedIn", "notArrived", "empty"];

export interface SeatViewProps {
  manifest: Manifest;
  viewerId: string;
  /** Check-in buttons are shown (the list's `controls.show`). */
  canCheckIn: boolean;
  /** Shown but not usable: before the window opens. */
  disabled: boolean;
  /** A check-in is in flight. */
  waiting: boolean;
  busyTicketId: string | null;
  onCheckIn: (row: ManifestRow) => void;
}

function Mark({ look }: { look: SeatLook }) {
  const mark = MARK[look];
  if (!mark) return null;
  return (
    <span
      aria-hidden="true"
      className={cn(
        "absolute -top-1.5 -right-1.5 flex size-4 items-center justify-center rounded-full border-[1.5px] border-surface text-[10px] leading-none font-extrabold",
        mark.className,
      )}
    >
      {mark.text}
    </span>
  );
}

function Counts({ infos }: { infos: Map<string, SeatInfo> }) {
  const t = useTranslations("checkIn.seats");
  const counts = seatCounts(infos);
  const chip = "inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-caption";
  return (
    <p data-testid="seat-counts" aria-label={t("countsLabel")} className="flex flex-wrap gap-1.5">
      <span className={cn(chip, "border-success-border bg-success-subtle text-success-foreground")}>
        <span aria-hidden="true">✓</span>
        {t("counts.checkedIn", { count: counts.arrived })}
      </span>
      <span className={cn(chip, "border-pending bg-pending font-semibold text-ink")}>
        <span aria-hidden="true">!</span>
        {t("counts.notArrived", { count: counts.notArrived })}
      </span>
      <span className={cn(chip, "border-line bg-surface text-muted")}>
        {t("counts.empty", { count: counts.empty })}
      </span>
    </p>
  );
}

function Legend() {
  const t = useTranslations("checkIn.seats");
  return (
    <ul
      aria-label={t("legendLabel")}
      data-testid="seat-legend-view"
      className="flex flex-wrap gap-x-3.5 gap-y-2 text-xs text-muted"
    >
      {LOOKS.map((look) => (
        <li key={look} className="inline-flex items-center gap-1.5">
          <span
            aria-hidden="true"
            className={cn("h-3.5 w-4 flex-none rounded border", LOOK_CLASS[look])}
          />
          {t(`look.${look}`)}
        </li>
      ))}
    </ul>
  );
}

function SeatCard({
  info,
  opensAt,
  ...p
}: Omit<SeatViewProps, "manifest"> & { info: SeatInfo; opensAt: string }) {
  const t = useTranslations("checkIn");
  return (
    <section
      data-testid="seat-card"
      aria-label={t("seats.cardLabel", { seatNo: info.seatNo })}
      className="flex flex-col divide-y divide-line rounded-card border border-line bg-surface px-3.5"
    >
      {info.rows.map((row) => (
        <div key={row.ticketId} className="flex flex-col gap-2.5 py-3">
          <div className="flex items-center gap-2.5">
            <span
              className={cn(
                "flex h-9 min-w-10 items-center justify-center rounded-field border px-1.5 text-sm tabular-nums",
                LOOK_CLASS[row.checkIn ? "checkedIn" : "notArrived"],
              )}
            >
              {row.seatNo}
            </span>
            <div className="min-w-0">
              <p className="truncate font-semibold">{row.passengerName}</p>
              <p className="text-caption text-muted tabular-nums">
                {t("seats.booking", { reference: row.bookingReference })}
              </p>
            </div>
          </div>
          <div className="flex flex-wrap items-center justify-between gap-2 text-sm">
            <div className="flex flex-wrap items-center gap-2">
              {row.checkIn ? (
                <CheckedInMark row={row} viewerId={p.viewerId} long />
              ) : (
                <span className="inline-flex items-center rounded-full border border-pending bg-pending-subtle px-2.5 py-0.5 text-caption font-semibold text-pending-foreground">
                  <span aria-hidden="true">!&nbsp;</span>
                  {t("seats.notCheckedIn")}
                </span>
              )}
              {row.bookingCancelled ? <CancelledLaterChip /> : null}
            </div>
            <div className="flex flex-col items-end gap-1">
              <CheckInButton
                row={row}
                viewerId={p.viewerId}
                canCheckIn={p.canCheckIn}
                busyTicketId={p.busyTicketId}
                disabled={p.disabled}
                waiting={p.waiting}
                onCheckIn={p.onCheckIn}
              />
              {p.canCheckIn && p.disabled && !row.checkIn ? (
                <span className="text-caption text-muted">
                  {t("window.notYet", { time: formatTime(opensAt) })}
                </span>
              ) : null}
            </div>
          </div>
        </div>
      ))}
    </section>
  );
}

/**
 * The "ผังที่นั่ง" tab (MAN-02): the bus with each seat empty, not arrived or
 * checked in, the counts above it, and a card with the check-in button for
 * the tapped seat. Built from the manifest alone, so it shows the same moment
 * as the list.
 */
export function SeatView({ manifest, ...p }: SeatViewProps) {
  const t = useTranslations("checkIn.seats");
  const [selected, setSelected] = useState<string | null>(null);
  const infos = seatInfos(manifest);
  const open = selected ? infos.get(selected) : undefined;
  // The seat's passenger left (an unpaid order expired): drop the selection,
  // so a later passenger on that seat does not open the card by itself.
  if (selected && !open?.rows.length) setSelected(null);

  const renderSeat = (seat: ManifestSeat, cellClass: string) => {
    const info = infos.get(seat.seatNo);
    const look = info?.look ?? "empty";
    const base = cn(
      cellClass,
      "relative flex items-center justify-center rounded-field border text-caption tabular-nums",
      LOOK_CLASS[look],
    );
    if (look === "empty") {
      return (
        <span
          role="img"
          data-testid={`seat-view-${seat.seatNo}`}
          data-look={look}
          aria-label={t("seatLabel", { seatNo: seat.seatNo, look: t(`look.${look}`) })}
          className={base}
        >
          {seat.seatNo}
        </span>
      );
    }
    const isOpen = selected === seat.seatNo;
    return (
      <button
        type="button"
        data-testid={`seat-view-${seat.seatNo}`}
        data-look={look}
        aria-label={t("seatLabel", { seatNo: seat.seatNo, look: t(`look.${look}`) })}
        aria-expanded={isOpen}
        onClick={() => {
          setSelected(isOpen ? null : seat.seatNo);
        }}
        className={cn(
          base,
          "focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand",
          isOpen && "outline-3 outline-offset-1 outline-ink",
        )}
      >
        {seat.seatNo}
        <Mark look={look} />
      </button>
    );
  };

  return (
    <div data-testid="seat-view" className="flex flex-col gap-3">
      <Counts infos={infos} />
      <div className="flex flex-col gap-4 lg:flex-row lg:items-start">
        <div className="flex justify-center">
          <SeatGrid
            layout={manifest.layout}
            renderSeat={renderSeat}
            frontLabel={t("front")}
            label={t("mapLabel")}
            size="compact"
            testId="seat-view-map"
          />
        </div>
        <div className="flex min-w-0 flex-1 flex-col gap-3">
          <Legend />
          <div aria-live="polite">
            {open && open.rows.length > 0 ? (
              <SeatCard info={open} opensAt={manifest.opensAt} {...p} />
            ) : null}
          </div>
        </div>
      </div>
    </div>
  );
}
