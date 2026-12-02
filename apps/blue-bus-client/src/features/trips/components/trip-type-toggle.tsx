import { useTranslations } from "next-intl";
import { cn } from "@/lib/utils";

const PILL = "flex min-h-touch items-center gap-1.5 rounded-full px-3.5 text-sm lg:min-h-8";

/**
 * One way / round trip. Round trip is drawn but disabled (H21): there is no
 * return-date field until return booking exists.
 */
export function TripTypeToggle() {
  const t = useTranslations("search");
  return (
    <div className="flex flex-col gap-1">
      <div
        role="radiogroup"
        aria-label={t("tripType")}
        className="flex items-center gap-0.5 rounded-full border border-divider p-0.75"
      >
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
      </div>
      <p id="trip-type-round-hint" className="sr-only">
        {t("roundSoon")}
      </p>
    </div>
  );
}
