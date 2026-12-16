"use client";

import { useTranslations } from "next-intl";
import { useId, useRef, useState, type Ref } from "react";
import { PopoverSheet } from "@/components/popover-sheet";
import type { TimeLocale } from "@/lib/bangkok-time";
import { provinceName, stationName } from "@/lib/station-name";
import { cn } from "@/lib/utils";
import type { Station } from "@/types/trip";
import { StationPicker } from "./station-picker";

export interface StationFieldProps {
  /** "from" or "to": picks the labels and the test ids. */
  kind: "from" | "to";
  stations: Station[];
  loading: boolean;
  /** The station list failed to load. */
  failed: boolean;
  locale: TimeLocale;
  /** Current station id, "" when none. */
  value: string;
  /** The station chosen on the other side, "" when none. */
  otherValue: string;
  error?: string;
  onSelect: (stationId: string) => void;
  onBlur: () => void;
  /** react-hook-form's ref, so a failed submit can focus the field. */
  ref?: Ref<HTMLButtonElement>;
}

/**
 * The mockup's field face (label, province, station) as a button that opens
 * the station picker: a popover from lg, a bottom sheet below. The province
 * is the title because station names do not repeat the city.
 */
export function StationField({
  kind,
  stations,
  loading,
  failed,
  locale,
  value,
  otherValue,
  error,
  onSelect,
  onBlur,
  ref,
}: StationFieldProps) {
  const t = useTranslations("search");
  const [open, setOpen] = useState(false);
  const triggerRef = useRef<HTMLButtonElement | null>(null);
  const inputRef = useRef<HTMLInputElement | null>(null);
  const pickerId = useId();
  const selected = stations.find((s) => s.id === value);
  const label = kind === "from" ? t("from") : t("to");
  const placeholder = kind === "from" ? t("pickFrom") : t("pickTo");
  const station = selected ? stationName(selected, locale) : undefined;
  const errorId = `search-${kind}-error`;
  const aria = selected
    ? t(kind === "from" ? "fromAria" : "toAria", {
        province: provinceName(selected, locale),
        station: stationName(selected, locale),
      })
    : placeholder;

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
          disabled={loading}
          aria-label={aria}
          aria-haspopup="dialog"
          aria-expanded={open}
          aria-controls={pickerId}
          aria-describedby={error ? errorId : undefined}
          data-testid={`search-${kind}`}
          className={cn(
            "flex min-w-0 flex-col rounded-field bg-page py-2 pr-14 pl-3 text-left transition-colors hover:bg-neutral-subtle focus-visible:outline-2 focus-visible:outline-brand disabled:cursor-not-allowed lg:flex-1 lg:px-3.5 lg:py-2.5",
            open && "outline-2 outline-brand",
            error && "outline-2 outline-danger-strong",
          )}
        >
          <span className="text-xs text-muted">{label}</span>
          <span className="truncate text-[1.0625rem] font-bold text-brand-subtle-foreground lg:text-xl">
            {(selected ? provinceName(selected, locale) : undefined) ??
              (loading ? t("loadingStations") : placeholder)}
          </span>
          <span className="truncate text-caption text-muted">{station ?? " "}</span>
        </button>
        <PopoverSheet
          id={pickerId}
          open={open}
          onClose={() => {
            setOpen(false);
          }}
          triggerRef={triggerRef}
          initialFocusRef={inputRef}
          title={kind === "from" ? t("stationPicker.titleFrom") : t("stationPicker.titleTo")}
          closeLabel={t("stationPicker.close")}
          data-testid={`station-picker-${kind}`}
          className="lg:w-[max(100%,22.5rem)]"
        >
          <StationPicker
            kind={kind}
            stations={stations}
            locale={locale}
            value={value}
            otherValue={otherValue}
            failed={failed}
            inputRef={inputRef}
            onSelect={(id) => {
              onSelect(id);
              setOpen(false);
            }}
          />
        </PopoverSheet>
      </div>
      {error ? (
        <p id={errorId} data-testid={`field-error-${kind}`} className="text-caption text-danger">
          {error}
        </p>
      ) : null}
    </div>
  );
}
