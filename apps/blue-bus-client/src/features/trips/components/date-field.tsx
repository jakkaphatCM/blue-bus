"use client";

import { useTranslations } from "next-intl";
import { useId, useRef, useState, type Ref } from "react";
import { PopoverSheet } from "@/components/popover-sheet";
import { formatDate, formatWeekday, isDateKey, type TimeLocale } from "@/lib/bangkok-time";
import { cn } from "@/lib/utils";
import { DatePicker } from "./date-picker";

/** The id of the return date trigger, so "change return date" can find it. */
export const RETURN_DATE_FIELD_ID = "search-return-date";

export interface DateFieldProps {
  kind: "depart" | "return";
  /** `YYYY-MM-DD`, "" when none. */
  value: string;
  /** Earliest selectable day (Bangkok today). */
  min: string;
  locale: TimeLocale;
  error?: string;
  onSelect: (dateKey: string) => void;
  onBlur: () => void;
  /** react-hook-form's ref, so a failed submit can focus the field. */
  ref?: Ref<HTMLButtonElement>;
}

/**
 * The mockup's date face as a button that opens the calendar: a popover
 * from lg, a bottom sheet below.
 */
export function DateField({
  kind,
  value,
  min,
  locale,
  error,
  onSelect,
  onBlur,
  ref,
}: DateFieldProps) {
  const t = useTranslations("search");
  const [open, setOpen] = useState(false);
  const triggerRef = useRef<HTMLButtonElement | null>(null);
  const dayRef = useRef<HTMLButtonElement | null>(null);
  const pickerId = useId();
  // A hand-edited url can carry "2026-13-45": show nothing rather than crash.
  const valid = isDateKey(value);
  const isReturn = kind === "return";
  const errorId = isReturn ? "search-return-date-error" : "search-date-error";
  return (
    <div className="flex min-w-0 flex-col gap-1">
      <div className="relative flex flex-col lg:flex-1">
        <button
          ref={(node) => {
            triggerRef.current = node;
            if (typeof ref === "function") ref(node);
            else if (ref) ref.current = node;
          }}
          type="button"
          onClick={() => {
            setOpen((o) => !o);
          }}
          onBlur={onBlur}
          id={isReturn ? RETURN_DATE_FIELD_ID : undefined}
          aria-label={
            isReturn
              ? valid
                ? t("returnDateAriaValue", { date: formatDate(value, locale) })
                : t("returnDateAria")
              : valid
                ? t("dateAriaValue", { date: formatDate(value, locale) })
                : t("dateAria")
          }
          aria-haspopup="dialog"
          aria-expanded={open}
          aria-controls={pickerId}
          aria-describedby={error ? errorId : undefined}
          data-testid={isReturn ? "search-return-date" : "search-date"}
          className={cn(
            "flex min-w-0 flex-col rounded-field bg-page px-3 py-2 text-left transition-colors hover:bg-neutral-subtle focus-visible:outline-2 focus-visible:outline-brand lg:flex-1 lg:px-3.5 lg:py-2.5",
            open && "outline-2 outline-brand",
            error && "outline-2 outline-danger-strong",
          )}
        >
          <span className="text-xs text-muted">{isReturn ? t("returnDate") : t("date")}</span>
          <span className="text-[1.0625rem] font-bold text-brand-subtle-foreground lg:text-xl">
            {valid ? formatDate(value, locale) : " "}
          </span>
          <span className="text-caption text-muted">
            {valid ? formatWeekday(value, locale) : " "}
          </span>
        </button>
        <PopoverSheet
          id={pickerId}
          open={open}
          onClose={() => {
            setOpen(false);
          }}
          triggerRef={triggerRef}
          initialFocusRef={dayRef}
          title={t("datePicker.title")}
          closeLabel={t("datePicker.close")}
          data-testid="date-picker"
          className="lg:w-85"
        >
          <DatePicker
            value={valid ? value : null}
            today={min}
            locale={locale}
            focusRef={dayRef}
            onSelect={(key) => {
              onSelect(key);
              setOpen(false);
            }}
          />
        </PopoverSheet>
      </div>
      {error ? (
        <p
          id={errorId}
          data-testid={isReturn ? "field-error-returnDate" : "field-error-date"}
          className="text-caption text-danger"
        >
          {error}
        </p>
      ) : null}
    </div>
  );
}
