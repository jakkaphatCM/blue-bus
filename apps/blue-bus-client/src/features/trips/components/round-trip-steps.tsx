"use client";

import { useTranslations } from "next-intl";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { formatClock, formatTripDate, formatTripDay } from "@/lib/bangkok-time";
import { cn } from "@/lib/utils";
import type { TripSummary } from "@/types/trip";

export interface RoundTripStepsProps {
  date: string;
  returnDate: string;
  /** The chosen outbound trip; null while step 1 is open. */
  outbound: TripSummary | null;
  /** Step 2 is open and no return is chosen yet: shows "choose 1 trip". */
  returnPending?: boolean;
}

/** The two-step bar: 1 outbound, 2 return. The open step carries `aria-current="step"`. */
export function RoundTripSteps({
  date,
  returnDate,
  outbound,
  returnPending = false,
}: RoundTripStepsProps) {
  const t = useTranslations("trips");
  const locale = useTimeLocale();
  const done = outbound !== null;
  const stepClass = (current: boolean) =>
    cn(
      "flex min-w-0 flex-1 items-center gap-2 rounded-field border px-3 py-2 text-caption",
      current
        ? "border-brand bg-brand-subtle text-brand-subtle-foreground"
        : "border-line bg-surface text-muted",
    );
  return (
    <ol
      aria-label={t("stepsLabel")}
      data-testid="round-trip-steps"
      className="flex items-stretch gap-2"
    >
      <li data-step="1" aria-current={done ? undefined : "step"} className={stepClass(!done)}>
        <span aria-hidden="true" className="font-bold">
          {done ? "✓" : "1"}
        </span>
        <span className="truncate font-semibold">
          {done
            ? `${t("stepOutbound", { date: formatTripDay(outbound.departureAt, locale) })} · ${formatClock(outbound.departureAt, locale)}`
            : t("stepOutbound", { date: formatTripDate(date, locale) })}
        </span>
      </li>
      <li data-step="2" aria-current={done ? "step" : undefined} className={stepClass(done)}>
        <span aria-hidden="true" className="font-bold">
          2
        </span>
        <span className="truncate font-semibold">
          {t("stepReturn", { date: formatTripDate(returnDate, locale) })}
          {done && returnPending ? ` · ${t("stepChooseOne")}` : ""}
        </span>
      </li>
    </ol>
  );
}
