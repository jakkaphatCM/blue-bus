"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { useId, useState } from "react";
import { cn } from "@/lib/utils";
import { filterProvinces, type ProvinceGroup } from "../utils/provinces";
import { SearchIcon } from "./icons";

/** ⚠ N: the province's slots that have days without a trip. */
export function WarningBadge({ count }: { count: number }) {
  const t = useTranslations("trips.schedules.province");
  return (
    <span
      title={t("warnings", { count })}
      className="inline-flex h-5 flex-none items-center rounded-full border border-warn-border bg-warn-subtle px-1.5 text-[11px] font-bold whitespace-nowrap text-warn-foreground"
    >
      <span aria-hidden="true">⚠ {count}</span>
      <span className="sr-only">{t("warnings", { count })}</span>
    </span>
  );
}

function ProvinceLink({
  group,
  selected,
  href,
  onPick,
}: {
  group: ProvinceGroup;
  selected: boolean;
  href: string;
  onPick?: () => void;
}) {
  const t = useTranslations("trips.schedules.province");
  const dim = group.slotCount === 0;
  return (
    <li>
      <Link
        href={href}
        scroll={false}
        aria-current={selected ? "true" : undefined}
        onClick={onPick}
        data-testid={`province-${group.province}`}
        className={cn(
          "flex min-h-touch items-center gap-1.5 border-b border-surface-sunken pr-3 pl-3.5 text-sm font-normal text-ink no-underline hover:bg-page hover:text-ink hover:no-underline",
          selected &&
            "bg-brand-subtle font-semibold text-brand-hover shadow-[inset_3px_0_0_var(--color-brand)] hover:bg-brand-subtle hover:text-brand-hover",
        )}
      >
        <span className={cn("min-w-0 flex-1", dim && !selected && "text-disabled")}>
          {group.province}
        </span>
        {group.warningCount > 0 ? <WarningBadge count={group.warningCount} /> : null}
        <span
          className={cn(
            "text-caption whitespace-nowrap text-muted tabular-nums",
            selected && "text-brand-hover",
            dim && !selected && "text-disabled",
          )}
        >
          {dim ? <span aria-label={t("noSlots")}>–</span> : t("slots", { count: group.slotCount })}
        </span>
      </Link>
    </li>
  );
}

export interface ProvinceListProps {
  pinned: ProvinceGroup[];
  rest: ProvinceGroup[];
  selected: string;
  hrefFor: (province: string) => string;
  /** Called after a province is chosen (the mobile select closes). */
  onPick?: () => void;
  /** Focus the search box on mount (the mobile select just opened). */
  autoFocusSearch?: boolean;
}

/**
 * The search box, then "ต้องตรวจสอบ" (provinces with ⚠, pinned) and
 * "ทั้งหมด (ก–ฮ)" in its own scroll area. The search filters both, client-side.
 */
export function ProvinceList({
  pinned,
  rest,
  selected,
  hrefFor,
  onPick,
  autoFocusSearch = false,
}: ProvinceListProps) {
  const t = useTranslations("trips.schedules.province");
  const searchId = useId();
  const [query, setQuery] = useState("");
  const shownPinned = filterProvinces(pinned, query);
  const shownRest = filterProvinces(rest, query);
  const section =
    "border-b border-surface-sunken bg-surface-muted px-3.5 pt-2 pb-1 text-xs font-semibold text-faint";
  return (
    <>
      <div className="border-b border-surface-sunken px-3 py-2.5">
        <label htmlFor={searchId} className="sr-only">
          {t("search")}
        </label>
        <div className="flex h-11 items-center gap-2 rounded-field border border-divider px-3 xl:h-10 focus-within:border-brand focus-within:outline-2 focus-within:outline-brand">
          <SearchIcon className="size-4 text-faint" />
          <input
            id={searchId}
            type="search"
            value={query}
            placeholder={t("search")}
            autoComplete="off"
            // The select's panel opens on a click that asks for this search.
            // eslint-disable-next-line jsx-a11y/no-autofocus
            autoFocus={autoFocusSearch}
            data-testid="province-search"
            onChange={(e) => {
              setQuery(e.target.value);
            }}
            className="min-w-0 flex-1 bg-transparent text-sm outline-none placeholder:text-faint"
          />
        </div>
      </div>
      {shownPinned.length > 0 ? (
        <>
          <p className={section}>{t("pinned")}</p>
          <ul data-testid="province-pinned">
            {shownPinned.map((g) => (
              <ProvinceLink
                key={g.province}
                group={g}
                selected={g.province === selected}
                href={hrefFor(g.province)}
                onPick={onPick}
              />
            ))}
          </ul>
        </>
      ) : null}
      {shownRest.length > 0 ? (
        <>
          <p className={section}>{t("all")}</p>
          <ul
            data-testid="province-rest"
            className="max-h-90 overflow-y-auto [&>li:last-child>a]:border-b-0"
          >
            {shownRest.map((g) => (
              <ProvinceLink
                key={g.province}
                group={g}
                selected={g.province === selected}
                href={hrefFor(g.province)}
                onPick={onPick}
              />
            ))}
          </ul>
        </>
      ) : null}
      {shownPinned.length === 0 && shownRest.length === 0 ? (
        <p className="px-3.5 py-4 text-sm text-faint">{t("noMatch")}</p>
      ) : null}
    </>
  );
}

/** T1 left panel "จังหวัดต้นทาง" (xl and up). */
export function ProvincePanel(props: Omit<ProvinceListProps, "onPick" | "autoFocusSearch">) {
  const t = useTranslations("trips.schedules.province");
  const headingId = useId();
  return (
    <nav
      aria-labelledby={headingId}
      data-testid="province-panel"
      className="w-59 flex-none overflow-hidden rounded-card border border-line bg-surface"
    >
      <h2
        id={headingId}
        className="border-b border-line bg-surface-muted px-3.5 py-3 text-caption font-semibold text-muted"
      >
        {t("label")}
      </h2>
      <ProvinceList {...props} />
    </nav>
  );
}
