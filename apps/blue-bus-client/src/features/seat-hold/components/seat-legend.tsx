import { useTranslations } from "next-intl";
import { cn } from "@/lib/utils";
import { SEAT_SWATCH, type SeatLook } from "./seat-look";

const ITEMS: Exclude<SeatLook, "closed">[] = ["available", "selected", "held", "booked", "blocked"];

/** What each seat colour means: a wrapping line on mobile, a card from lg. */
export function SeatLegend() {
  const t = useTranslations("seats.legend");
  return (
    <ul
      aria-label={t("label")}
      className="flex flex-wrap gap-x-3.5 gap-y-1.5 text-caption text-neutral-foreground lg:grid lg:grid-cols-3 lg:gap-3 lg:rounded-card lg:border lg:border-line lg:bg-surface lg:px-5 lg:py-4 lg:text-sm"
    >
      {ITEMS.map((look) => (
        <li
          key={look}
          className={cn("flex items-center gap-1.5 lg:gap-2", look === "selected" && "lg:-order-1")}
        >
          <span
            aria-hidden="true"
            className={cn(
              "h-4 w-4.5 flex-none rounded border lg:h-6 lg:w-6.5 lg:rounded-md",
              SEAT_SWATCH[look],
            )}
          />
          {t(look)}
        </li>
      ))}
    </ul>
  );
}
