import { useTranslations } from "next-intl";
import { cn } from "@/lib/utils";
import type { TripType } from "../utils/search-params";

/**
 * The mockup's 32px pill. The ::before extends the hit area to 44px tall
 * without changing the drawn size. Below 390px the padding tightens to fit
 * 360px screens.
 */
const PILL =
  "relative flex h-8 cursor-pointer items-center gap-1 rounded-full px-2.5 text-sm whitespace-nowrap before:absolute before:inset-x-0 before:-inset-y-1.5 before:content-[''] min-[390px]:gap-1.5 min-[390px]:px-3 lg:px-3.5";
const ACTIVE = "bg-brand-subtle font-semibold text-brand-subtle-foreground";

export interface TripTypeToggleProps {
  value: TripType;
  onChange: (next: TripType) => void;
}

/** Round trip / one way, in the mockup's order. */
export function TripTypeToggle({ value, onChange }: TripTypeToggleProps) {
  const t = useTranslations("search");
  const options: { type: TripType; label: string; testId: string }[] = [
    { type: "round", label: t("round"), testId: "trip-type-round" },
    { type: "one-way", label: t("oneWay"), testId: "trip-type-one-way" },
  ];
  return (
    <div
      role="radiogroup"
      aria-label={t("tripType")}
      className="flex shrink-0 items-center gap-0.5 rounded-full border border-divider p-0.5 min-[390px]:p-0.75"
    >
      {options.map((o) => (
        <label key={o.type} className={cn(PILL, value === o.type ? ACTIVE : "text-muted")}>
          <input
            type="radio"
            name="tripType"
            value={o.type}
            checked={value === o.type}
            onChange={() => {
              onChange(o.type);
            }}
            data-testid={o.testId}
            className="m-0 accent-brand"
          />
          {o.label}
        </label>
      ))}
    </div>
  );
}
