import { stationLabel, type StationNameParts } from "@/lib/station-label";
import { cn } from "@/lib/utils";

type Locale = "th" | "en";

/**
 * The arrow between a route's two ends. Drawn as SVG because IBM Plex Sans
 * Thai has no "→" and the browser's fallback font draws a long one; screen
 * readers still read the "→" text.
 */
export function RouteArrow({ className }: { className?: string }) {
  return (
    <>
      <svg
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinecap="round"
        strokeLinejoin="round"
        aria-hidden="true"
        data-testid="route-arrow"
        className={cn("inline-block size-[1em] flex-none align-[-0.125em]", className)}
      >
        <path d="M5 12h14M13 6l6 6-6 6" />
      </svg>
      <span className="sr-only">→</span>
    </>
  );
}

/** `routeLabel` with the arrow icon: "กรุงเทพมหานคร (หมอชิต 2) → เชียงใหม่ (อาเขต)". */
export function RouteLabel({
  origin,
  destination,
  locale = "th",
}: {
  origin: StationNameParts;
  destination: StationNameParts;
  locale?: Locale;
}) {
  return (
    <>
      {stationLabel(origin, locale)} <RouteArrow /> {stationLabel(destination, locale)}
    </>
  );
}
