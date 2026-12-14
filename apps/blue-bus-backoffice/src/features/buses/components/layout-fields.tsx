"use client";

import { useTranslations } from "next-intl";
import type { BusLayout } from "../types";
import { seatLayout } from "../utils/seat-layout";
import { SeatPreview } from "./seat-preview";

const LAYOUTS: readonly BusLayout[] = ["2-2", "2-1"];

/** The two layout radio cards (2-2 / 2-1) with their per-row hint; disable them through a fieldset. */
export function LayoutOptions({
  name,
  value,
  onChange,
  testIdPrefix,
}: {
  /** The radio group's name (a `useId`). */
  name: string;
  value: BusLayout;
  onChange: (layout: BusLayout) => void;
  /** Radios are `<prefix>-layout-2-2` / `-2-1`. */
  testIdPrefix: string;
}) {
  const t = useTranslations("buses.form");
  return (
    <div className="clear-left flex gap-2">
      {LAYOUTS.map((option) => (
        <label
          key={option}
          className="flex flex-1 cursor-pointer flex-col gap-0.5 rounded-field border border-line-strong bg-surface px-3 py-2.5 has-checked:border-2 has-checked:border-brand has-checked:bg-brand-subtle has-checked:px-2.75 has-checked:py-2.25 has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-brand"
        >
          <input
            type="radio"
            name={name}
            value={option}
            checked={value === option}
            data-testid={`${testIdPrefix}-layout-${option}`}
            onChange={() => {
              onChange(option);
            }}
            className="sr-only"
          />
          <span className="text-lead font-semibold tabular-nums">{option}</span>
          <span className="text-caption text-muted">{t(`layoutHint.${option}`)}</span>
        </label>
      ))}
    </div>
  );
}

/** The draft layout and its seat count, updated as the form changes. */
export function LayoutPreview({
  layout,
  rowCount,
  title,
  testIdPrefix,
}: {
  layout: BusLayout;
  rowCount: number;
  title: string;
  /** The panel is `<prefix>-preview`, the count `<prefix>-capacity`. */
  testIdPrefix: string;
}) {
  const t = useTranslations("buses.form");
  const seats = seatLayout(layout, rowCount);
  return (
    <div
      data-testid={`${testIdPrefix}-preview`}
      className="flex flex-wrap items-center justify-between gap-2 rounded-xl bg-surface-muted p-3 lg:w-55 lg:flex-none lg:flex-col lg:flex-nowrap lg:items-stretch lg:justify-start lg:gap-2.5 lg:self-start lg:p-3.5"
    >
      <span className="text-sm font-semibold">{title}</span>
      <p
        data-testid={`${testIdPrefix}-capacity`}
        aria-live="polite"
        className="order-2 text-sm lg:order-3 lg:text-center"
      >
        {t("total")} <b className="text-lg font-bold tabular-nums">{seats.length}</b>{" "}
        {t("seatsUnit")}
      </p>
      <div className="order-3 flex basis-full justify-center lg:order-2 lg:basis-auto">
        <SeatPreview seats={seats} layout={layout} size="sm" />
      </div>
    </div>
  );
}
