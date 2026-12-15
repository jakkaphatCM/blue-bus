"use client";

import { useTranslations } from "next-intl";
import { useId, useState, type ReactNode } from "react";
import type { BusType } from "@/types/trip";
import { cn } from "@/lib/utils";
import {
  TIME_WINDOWS,
  type TimeWindow,
  type TripFacets,
  type TripFilters,
} from "../utils/trip-filters";

export interface FilterFieldsProps {
  filters: TripFilters;
  facets: TripFacets;
  onChange: (next: TripFilters) => void;
  /** `panel`: checkbox rows (sidebar, desktop side panel). `sheet`: toggle chips (mobile). */
  variant: "panel" | "sheet";
}

function toggle<T>(list: readonly T[], item: T, order: readonly T[]): T[] {
  const next = list.includes(item) ? list.filter((x) => x !== item) : [...list, item];
  return order.filter((x) => next.includes(x));
}

const FIELDSET = "m-0 flex min-w-0 flex-col gap-1.5 border-0 p-0";
const LEGEND = "mb-1 p-0 text-sm font-semibold text-ink";

function Group({ legend, children }: { legend: string; children: ReactNode }) {
  return (
    <fieldset className={FIELDSET}>
      <legend className={LEGEND}>{legend}</legend>
      {children}
    </fieldset>
  );
}

function CheckRow({
  testId,
  checked,
  onToggle,
  label,
  range,
  count,
}: {
  testId: string;
  checked: boolean;
  onToggle: () => void;
  label: string;
  range?: string;
  count: number;
}) {
  const t = useTranslations("trips.filters");
  return (
    <label
      className={cn(
        "flex min-h-touch cursor-pointer items-center justify-between gap-2 text-sm lg:min-h-0 lg:py-1",
        count === 0 && !checked && "text-muted",
      )}
    >
      <span className="flex items-center gap-2.5">
        <input
          type="checkbox"
          data-testid={testId}
          aria-label={t("optionLabel", { label: range ? `${label} ${range}` : label, count })}
          checked={checked}
          onChange={onToggle}
          className="size-4.5 flex-none accent-brand"
        />
        <span>
          {label}
          {range ? <span className="ml-1.5 text-xs text-muted">{range}</span> : null}
        </span>
      </span>
      <span className="text-xs text-muted">{count}</span>
    </label>
  );
}

function Chip({
  testId,
  pressed,
  onToggle,
  children,
  faint,
  name,
}: {
  testId: string;
  pressed: boolean;
  onToggle: () => void;
  children: ReactNode;
  faint: boolean;
  name: string;
}) {
  return (
    <button
      type="button"
      data-testid={testId}
      aria-label={name}
      aria-pressed={pressed}
      onClick={onToggle}
      className={cn(
        "inline-flex min-h-touch items-center justify-center rounded-full border px-3 text-sm focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand",
        pressed
          ? "border-brand bg-brand-subtle font-semibold text-brand"
          : "border-line-strong bg-surface text-ink",
        faint && !pressed && "text-muted",
      )}
    >
      {children}
    </button>
  );
}

/** A whole-baht input: the typed text is local, committed on blur or Enter. */
function PriceInput({
  value,
  onCommit,
  label,
  testId,
  placeholder,
}: {
  placeholder: number;
  value: number | null;
  onCommit: (next: number | null) => void;
  label: string;
  testId: string;
}) {
  const shown = value === null ? "" : String(value);
  const [text, setText] = useState(shown);
  const [seen, setSeen] = useState(shown);
  // The filters changed from outside (Clear, a URL change): show them.
  if (seen !== shown) {
    setSeen(shown);
    setText(shown);
  }

  const commit = () => {
    const raw = text.trim();
    if (raw === "") {
      setText("");
      if (value !== null) onCommit(null);
      return;
    }
    const n = Number(raw);
    if (!/^\d+$/.test(raw) || !Number.isSafeInteger(n)) {
      setText(shown);
      return;
    }
    setText(String(n));
    if (n !== value) onCommit(n);
  };

  return (
    <input
      type="text"
      inputMode="numeric"
      autoComplete="off"
      aria-label={label}
      placeholder={String(placeholder)}
      data-testid={testId}
      value={text}
      onChange={(e) => {
        setText(e.target.value);
      }}
      onBlur={commit}
      onKeyDown={(e) => {
        if (e.key === "Enter") {
          e.preventDefault();
          commit();
        }
      }}
      className="h-11 w-full min-w-0 rounded-field border border-line-strong bg-surface px-3 text-base text-ink focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand lg:h-10 lg:text-sm"
    />
  );
}

export function FilterFields({ filters, facets, onChange, variant }: FilterFieldsProps) {
  const t = useTranslations("trips.filters");
  const tType = useTranslations("common.busType");
  const sheet = variant === "sheet";
  const switchLabelId = useId();

  const toggleWindow = (w: TimeWindow) => {
    onChange({ ...filters, windows: toggle(filters.windows, w, TIME_WINDOWS) });
  };
  const busOrder = facets.busTypes.map((b) => b.type);
  const toggleBus = (type: BusType) => {
    onChange({ ...filters, busTypes: toggle(filters.busTypes, type, busOrder) });
  };

  return (
    <div className="flex flex-col gap-5">
      <Group legend={t("windows")}>
        <div className={sheet ? "grid grid-cols-2 gap-1.5" : "flex flex-col"}>
          {TIME_WINDOWS.map((w) => {
            const count = facets.windows[w];
            const pressed = filters.windows.includes(w);
            return sheet ? (
              <Chip
                key={w}
                testId={`filter-window-${w}`}
                pressed={pressed}
                onToggle={() => {
                  toggleWindow(w);
                }}
                faint={count === 0}
                name={t("optionLabel", { label: t(`window.${w}`), count })}
              >
                {t(`window.${w}`)} · {count}
              </Chip>
            ) : (
              <CheckRow
                key={w}
                testId={`filter-window-${w}`}
                checked={pressed}
                onToggle={() => {
                  toggleWindow(w);
                }}
                label={t(`window.${w}`)}
                range={t(`windowRange.${w}`)}
                count={count}
              />
            );
          })}
        </div>
      </Group>

      {facets.priceBounds ? (
        <Group legend={t("price")}>
          <div className="grid grid-cols-[1fr_auto_1fr] items-center gap-1.5">
            <PriceInput
              value={filters.minPrice}
              onCommit={(minPrice) => {
                onChange({ ...filters, minPrice });
              }}
              placeholder={facets.priceBounds.min}
              label={t("priceMin")}
              testId="filter-min-price"
            />
            <span className="text-xs text-muted">{t("priceTo")}</span>
            <PriceInput
              value={filters.maxPrice}
              onCommit={(maxPrice) => {
                onChange({ ...filters, maxPrice });
              }}
              placeholder={facets.priceBounds.max}
              label={t("priceMax")}
              testId="filter-max-price"
            />
          </div>
          <p className="m-0 text-xs text-muted">
            {t("priceBounds", { min: facets.priceBounds.min, max: facets.priceBounds.max })}
          </p>
        </Group>
      ) : null}

      {facets.busTypes.length >= 2 ? (
        <Group legend={t("busType")}>
          <div className={sheet ? "flex flex-wrap gap-1.5" : "flex flex-col"}>
            {facets.busTypes.map(({ type, count }) => {
              const pressed = filters.busTypes.includes(type);
              return sheet ? (
                <Chip
                  key={type}
                  testId={`filter-bus-${type}`}
                  pressed={pressed}
                  onToggle={() => {
                    toggleBus(type);
                  }}
                  faint={count === 0}
                  name={t("optionLabel", { label: tType(type), count })}
                >
                  {tType(type)} · {count}
                </Chip>
              ) : (
                <CheckRow
                  key={type}
                  testId={`filter-bus-${type}`}
                  checked={pressed}
                  onToggle={() => {
                    toggleBus(type);
                  }}
                  label={tType(type)}
                  count={count}
                />
              );
            })}
          </div>
        </Group>
      ) : null}

      <div className="flex items-center justify-between gap-3 border-t border-line pt-4">
        <span id={switchLabelId} className="text-sm">
          {t("available")}
        </span>
        <button
          type="button"
          role="switch"
          aria-checked={filters.availableOnly}
          aria-labelledby={switchLabelId}
          data-testid="filter-available"
          onClick={() => {
            onChange({ ...filters, availableOnly: !filters.availableOnly });
          }}
          className={cn(
            "relative h-6 w-11 flex-none rounded-full transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand motion-reduce:transition-none",
            filters.availableOnly ? "bg-brand" : "bg-line-strong",
          )}
        >
          <span
            aria-hidden="true"
            className={cn(
              "absolute top-0.5 left-0.5 size-5 rounded-full bg-surface shadow transition-transform motion-reduce:transition-none",
              filters.availableOnly && "translate-x-5",
            )}
          />
        </button>
      </div>
    </div>
  );
}
