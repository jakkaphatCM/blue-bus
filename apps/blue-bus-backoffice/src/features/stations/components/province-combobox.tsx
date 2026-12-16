"use client";

import { useLocale, useTranslations } from "next-intl";
import { useEffect, useId, useState, type KeyboardEvent } from "react";
import type { Locale } from "@/lib/format-date";
import { cn } from "@/lib/utils";
import { provinceLabel } from "../utils/provinces";
import { filterProvinces } from "../utils/station-form";

export interface ProvinceComboboxProps {
  id: string;
  label: string;
  /** The picked province ("" for none). */
  value: string;
  options: readonly string[];
  onChange: (province: string) => void;
  /** Already translated error text. */
  error?: string;
  disabled?: boolean;
}

/**
 * A text box that filters the province list as you type (ARIA combobox with a
 * listbox). The box shows the picked province while closed; leaving it with
 * text that is no province puts the picked one back.
 */
export function ProvinceCombobox({
  id,
  label,
  value,
  options,
  onChange,
  error,
  disabled,
}: ProvinceComboboxProps) {
  const t = useTranslations("stations.form");
  const locale = useLocale() as Locale;
  const listId = useId();
  const errorId = `${id}-error`;
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState<string | null>(null);
  const [active, setActive] = useState(-1);
  const matches = open ? filterProvinces(options, query ?? "", locale) : [];
  const optionId = (index: number) => `${listId}-${String(index)}`;
  // Keep the option the arrows reached in view.
  useEffect(() => {
    if (active >= 0) {
      document.getElementById(`${listId}-${String(active)}`)?.scrollIntoView({ block: "nearest" });
    }
  }, [active, listId]);

  const close = () => {
    setOpen(false);
    setQuery(null);
    setActive(-1);
  };
  const pick = (province: string) => {
    onChange(province);
    close();
  };

  const onKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
    switch (event.key) {
      case "ArrowDown":
        event.preventDefault();
        if (!open) setOpen(true);
        setActive((i) => Math.min(i + 1, matches.length - 1));
        break;
      case "ArrowUp":
        event.preventDefault();
        setActive((i) => Math.max(i - 1, 0));
        break;
      case "Enter": {
        const choice = matches[active] ?? (matches.length === 1 ? matches[0] : undefined);
        if (open && choice !== undefined) {
          event.preventDefault();
          pick(choice);
        }
        break;
      }
      case "Escape":
        if (open) {
          // Close the list only, not the dialog around it.
          event.preventDefault();
          event.stopPropagation();
          close();
        }
        break;
    }
  };

  return (
    <div className="relative flex flex-col gap-1.5">
      <label htmlFor={id} className="text-sm font-medium">
        {label}
      </label>
      <input
        id={id}
        data-testid={id}
        role="combobox"
        aria-expanded={open}
        aria-controls={listId}
        aria-autocomplete="list"
        aria-activedescendant={open && active >= 0 ? optionId(active) : undefined}
        aria-invalid={error ? true : undefined}
        aria-describedby={error ? errorId : undefined}
        autoComplete="off"
        placeholder={t("provincePlaceholder")}
        disabled={disabled}
        value={query ?? (value ? provinceLabel(value, locale) : "")}
        onFocus={() => {
          setOpen(true);
        }}
        onClick={() => {
          setOpen(true);
        }}
        onChange={(event) => {
          setQuery(event.target.value);
          setOpen(true);
          setActive(-1);
        }}
        onBlur={close}
        onKeyDown={onKeyDown}
        className={cn(
          "h-field rounded-field border border-line-strong bg-surface px-3.5 text-base text-ink placeholder:text-faint focus-visible:border-brand focus-visible:outline-2 focus-visible:outline-offset-0 focus-visible:outline-brand",
          error && "border-danger-strong",
        )}
      />
      {open ? (
        <div
          id={listId}
          role="listbox"
          aria-label={label}
          data-testid={`${id}-options`}
          className="absolute inset-x-0 top-full z-20 mt-1 max-h-64 overflow-y-auto rounded-field border border-line-strong bg-surface py-1 shadow-xl"
        >
          {matches.length === 0 ? (
            <div className="px-3.5 py-2.5 text-sm text-muted">{t("provinceEmpty")}</div>
          ) : (
            matches.map((province, index) => (
              <div
                key={province}
                id={optionId(index)}
                role="option"
                // Focus stays in the box (aria-activedescendant); -1 only satisfies the role.
                tabIndex={-1}
                aria-selected={province === value}
                // mousedown, not click: the input's blur would close the list first.
                onMouseDown={(event) => {
                  event.preventDefault();
                  pick(province);
                }}
                className={cn(
                  "flex min-h-11 cursor-pointer items-center px-3.5 text-base",
                  index === active && "bg-brand-subtle",
                  province === value && "font-semibold text-brand",
                )}
              >
                {provinceLabel(province, locale)}
              </div>
            ))
          )}
        </div>
      ) : null}
      {error ? (
        <p id={errorId} data-testid="field-error-province" className="text-caption text-danger">
          {error}
        </p>
      ) : null}
    </div>
  );
}
