import { useTranslations } from "next-intl";
import { type ChangeEventHandler, type FocusEventHandler, type Ref } from "react";
import { formatDate, formatWeekday, isDateKey, type TimeLocale } from "@/lib/bangkok-time";
import { cn } from "@/lib/utils";

export interface DateFieldProps {
  /** `YYYY-MM-DD`, "" when none. */
  value: string;
  /** Earliest selectable day (Bangkok today). */
  min: string;
  locale: TimeLocale;
  error?: string;
  name: string;
  onChange: ChangeEventHandler<HTMLInputElement>;
  onBlur: FocusEventHandler<HTMLInputElement>;
  ref?: Ref<HTMLInputElement>;
}

/** The mockup's date face over a native `<input type="date">` (H21). */
export function DateField({
  value,
  min,
  locale,
  error,
  name,
  onChange,
  onBlur,
  ref,
}: DateFieldProps) {
  const t = useTranslations("search");
  // A hand-edited url can carry "2026-13-45": show nothing rather than crash.
  const valid = isDateKey(value);
  return (
    <div className="flex min-w-0 flex-col gap-1">
      <div
        className={cn(
          "relative flex flex-col rounded-field bg-page px-3 py-2 focus-within:outline-2 focus-within:outline-brand lg:flex-1 lg:px-3.5 lg:py-2.5",
          error && "outline-2 outline-danger-strong",
        )}
      >
        <span className="text-xs text-muted">{t("date")}</span>
        <span className="text-[17px] font-bold text-brand-subtle-foreground lg:text-xl">
          {valid ? formatDate(value, locale) : "\u00a0"}
        </span>
        <span className="text-caption text-muted">
          {valid ? formatWeekday(value, locale) : "\u00a0"}
        </span>
        <input
          ref={ref}
          type="date"
          name={name}
          value={value}
          min={min}
          onChange={onChange}
          onBlur={onBlur}
          onClick={(e) => {
            // Chrome opens its calendar only from the icon; open it on any click.
            try {
              e.currentTarget.showPicker();
            } catch {
              // Not supported or not allowed: the field stays typeable.
            }
          }}
          aria-label={t("dateAria")}
          aria-invalid={error ? true : undefined}
          aria-describedby={error ? "search-date-error" : undefined}
          data-testid="search-date"
          className="absolute inset-0 h-full w-full cursor-pointer opacity-0"
        />
      </div>
      {error ? (
        <p
          id="search-date-error"
          data-testid="field-error-date"
          className="text-caption text-danger"
        >
          {error}
        </p>
      ) : null}
    </div>
  );
}
