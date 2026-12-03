import { useTranslations } from "next-intl";
import { type ChangeEventHandler, type FocusEventHandler, type Ref } from "react";
import type { TimeLocale } from "@/lib/bangkok-time";
import { cn } from "@/lib/utils";
import type { Station } from "@/types/trip";

export interface StationFieldProps {
  /** "from" or "to": picks the labels and the test ids. */
  kind: "from" | "to";
  stations: Station[];
  loading: boolean;
  locale: TimeLocale;
  /** Current station id, "" when none. */
  value: string;
  error?: string;
  name: string;
  onChange: ChangeEventHandler<HTMLSelectElement>;
  onBlur: FocusEventHandler<HTMLSelectElement>;
  ref?: Ref<HTMLSelectElement>;
}

export function stationName(station: Station, locale: TimeLocale): string {
  return locale === "en" && station.nameEn ? station.nameEn : station.nameTh;
}

/**
 * The mockup's field face (label, name, province) with a native `<select>`
 * laid invisibly over it (H21): the system picker does the choosing.
 */
export function StationField({
  kind,
  stations,
  loading,
  locale,
  value,
  error,
  name,
  onChange,
  onBlur,
  ref,
}: StationFieldProps) {
  const t = useTranslations("search");
  const selected = stations.find((s) => s.id === value);
  const label = kind === "from" ? t("from") : t("to");
  const display = selected ? stationName(selected, locale) : undefined;
  const errorId = `search-${kind}-error`;
  const aria = display
    ? kind === "from"
      ? t("fromAria", { name: display })
      : t("toAria", { name: display })
    : kind === "from"
      ? t("pickFrom")
      : t("pickTo");
  return (
    <div className="flex min-w-0 flex-col gap-1">
      <div
        className={cn(
          "relative flex flex-col rounded-field bg-page py-2 pr-14 pl-3 focus-within:outline-2 focus-within:outline-brand lg:flex-1 lg:px-3.5 lg:py-2.5",
          error && "outline-2 outline-danger-strong",
        )}
      >
        <span className="text-xs text-muted">{label}</span>
        <span className="truncate text-[17px] font-bold text-brand-subtle-foreground lg:text-xl">
          {display ??
            (loading ? t("loadingStations") : kind === "from" ? t("pickFrom") : t("pickTo"))}
        </span>
        <span className="truncate text-caption text-muted">{selected?.province ?? "\u00a0"}</span>
        <select
          ref={ref}
          name={name}
          value={value}
          onChange={onChange}
          onBlur={onBlur}
          disabled={loading}
          aria-label={aria}
          aria-invalid={error ? true : undefined}
          aria-describedby={error ? errorId : undefined}
          data-testid={`search-${kind}`}
          className="absolute inset-0 h-full w-full cursor-pointer opacity-0 disabled:cursor-not-allowed"
        >
          <option value="">{kind === "from" ? t("pickFrom") : t("pickTo")}</option>
          {stations.map((s) => (
            <option key={s.id} value={s.id}>
              {stationName(s, locale)} · {s.province}
            </option>
          ))}
        </select>
      </div>
      {error ? (
        <p id={errorId} data-testid={`field-error-${kind}`} className="text-caption text-danger">
          {error}
        </p>
      ) : null}
    </div>
  );
}
