import { useTranslations } from "next-intl";
import { cn } from "@/lib/utils";

/**
 * The mockup's 32px pill. The ::before extends the hit area to 44px tall
 * without changing the drawn size. Below 390px the padding tightens so the
 * toggle and the pax pill still share one line at 360px.
 */
const PILL =
  "relative flex h-8 items-center gap-1 rounded-full px-2.5 text-sm whitespace-nowrap before:absolute before:inset-x-0 before:-inset-y-1.5 before:content-[''] min-[390px]:gap-1.5 min-[390px]:px-3 lg:px-3.5";

/**
 * Round trip / one way, in the mockup's order. Round trip is drawn but
 * disabled (H21): there is no return-date field until return booking exists.
 */
export function TripTypeToggle() {
  const t = useTranslations("search");
  return (
    <div className="flex shrink-0 flex-col gap-1">
      <div
        role="radiogroup"
        aria-label={t("tripType")}
        className="flex items-center gap-0.5 rounded-full border border-divider p-0.5 min-[390px]:p-0.75"
      >
        <label className={cn(PILL, "cursor-not-allowed text-muted")} title={t("roundSoon")}>
          <input
            type="radio"
            name="tripType"
            value="round"
            disabled
            aria-describedby="trip-type-round-hint"
            className="m-0 accent-brand"
          />
          {t("round")}
        </label>
        <label className={cn(PILL, "bg-brand-subtle font-semibold text-brand-subtle-foreground")}>
          <input
            type="radio"
            name="tripType"
            value="one-way"
            checked
            readOnly
            className="m-0 accent-brand"
          />
          {t("oneWay")}
        </label>
      </div>
      <p id="trip-type-round-hint" className="sr-only">
        {t("roundSoon")}
      </p>
    </div>
  );
}
