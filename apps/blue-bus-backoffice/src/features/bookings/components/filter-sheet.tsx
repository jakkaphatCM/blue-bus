"use client";

import { useTranslations } from "next-intl";
import { useId, useRef, useState } from "react";
import { Button, buttonVariants } from "@/components/button";
import { Dropdown } from "@/components/dropdown";
import { DIALOG_ACTIONS, ModalDialog } from "@/components/modal-dialog";
import { cn } from "@/lib/utils";
import { BOOKING_STATUSES, PAYMENT_STATUSES, type TripRef } from "../types";
import { FILTERS_OFF, type BookingFilters } from "../utils/filters";
import { DateRangeField } from "./date-range-field";
import { useFilterOptions } from "./filter-options";
import { TripFilterPicker } from "./trip-filter-picker";

export interface FilterSheetProps {
  filters: BookingFilters;
  today: string;
  selectedTrip: TripRef | null;
  /**
   * The filters to change (never the search: one typed just before may still
   * be on its way), and the trip picked here so the list can name it.
   */
  onApply: (change: Partial<BookingFilters>, trip: TripRef | null) => void;
  onClose: () => void;
}

/**
 * LF: the filters below lg as a bottom sheet. Changes are a draft until
 * "ดูผลลัพธ์"; "ล้างตัวกรอง" turns every filter off at once (the search stays).
 */
export function FilterSheet({ filters, today, selectedTrip, onApply, onClose }: FilterSheetProps) {
  const t = useTranslations("bookings.filters");
  const options = useFilterOptions();
  const titleId = useId();
  const statusLabel = useId();
  const paymentLabel = useId();
  const tripLabel = useId();
  const dateLabel = useId();
  const firstRef = useRef<HTMLButtonElement>(null);
  const [draft, setDraft] = useState(filters);
  const [trip, setTrip] = useState(selectedTrip);
  const set = (change: Partial<BookingFilters>) => {
    setDraft((d) => ({ ...d, ...change }));
  };
  const label = "text-sm font-semibold";

  return (
    <ModalDialog
      busy={false}
      onClose={onClose}
      initialFocusRef={firstRef}
      labelledBy={titleId}
      testId="booking-filter-sheet"
    >
      <h2 id={titleId} className="text-lg font-bold">
        {t("button")}
      </h2>
      <div className="flex flex-col gap-1.5">
        <span id={statusLabel} className={label}>
          {t("status")}
        </span>
        <Dropdown
          ref={firstRef}
          aria-labelledby={statusLabel}
          data-testid="booking-sheet-status"
          value={draft.status ?? ""}
          options={options.status}
          onChange={(v) => {
            set({ status: BOOKING_STATUSES.find((s) => s === v) ?? null });
          }}
          className="h-11 text-base"
        />
      </div>
      <div className="flex flex-col gap-1.5">
        <span id={paymentLabel} className={label}>
          {t("paymentStatus")}
        </span>
        <Dropdown
          aria-labelledby={paymentLabel}
          data-testid="booking-sheet-payment"
          value={draft.paymentStatus ?? ""}
          options={options.payment}
          onChange={(v) => {
            set({ paymentStatus: PAYMENT_STATUSES.find((s) => s === v) ?? null });
          }}
          className="h-11 text-base"
        />
      </div>
      <div className="flex flex-col gap-1.5">
        <span id={tripLabel} className={label}>
          {t("trip")}
        </span>
        <TripFilterPicker
          value={draft.tripId}
          selected={trip}
          defaultDate={draft.from ?? today}
          today={today}
          labelId={tripLabel}
          testId="booking-sheet-trip"
          className="w-full text-base"
          onChange={(picked) => {
            setTrip(picked);
            set({ tripId: picked?.id ?? null });
          }}
        />
      </div>
      <div className="flex flex-col gap-1.5">
        <span id={dateLabel} className={label}>
          {t("rangeLabel")}
        </span>
        <DateRangeField
          from={draft.from}
          to={draft.to}
          today={today}
          labelId={dateLabel}
          layout="sheet"
          testIdPrefix="booking-sheet-date"
          onChange={(range) => {
            set(range);
          }}
        />
      </div>
      <div className={cn(DIALOG_ACTIONS, "mt-2")}>
        <Button
          size="lg"
          data-testid="booking-sheet-apply"
          onClick={() => {
            const { status, paymentStatus, tripId, from, to } = draft;
            onApply({ status, paymentStatus, tripId, from, to }, trip);
          }}
        >
          {t("apply")}
        </Button>
        <button
          type="button"
          data-testid="booking-sheet-clear"
          className={buttonVariants({ intent: "ghost", size: "lg" })}
          onClick={() => {
            onApply(FILTERS_OFF, null);
          }}
        >
          {t("clear")}
        </button>
      </div>
    </ModalDialog>
  );
}
