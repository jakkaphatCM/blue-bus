"use client";

import { useTranslations } from "next-intl";
import { useTimeLocale } from "@/hooks/use-time-locale";
import type { TimeLocale } from "@/lib/bangkok-time";
import { stationName } from "@/lib/station-name";
import { cn } from "@/lib/utils";
import type { StationRef } from "@/types/trip";

export interface TripStopsProps {
  origin: StationRef;
  destination: StationRef;
  /**
   * `both`: a dotted list, boarding then drop-off. `boarding`: the boarding
   * stop alone (the seat page's mobile card). `columns`: "จุดขึ้นรถ" and
   * "จุดลงรถ" side by side (the booking page from lg).
   */
  variant: "both" | "boarding" | "columns";
  /**
   * How a `both` stop reads under its label: `full` puts the name and the
   * address on lines of their own, `inline` joins them with " · ", and
   * `address` leaves the name out (the route line above already names it).
   */
  detail?: "full" | "inline" | "address";
  className?: string;
}

/** "หมอชิต 2 · 999 ถนน…", or the name alone when the station has no address. */
function nameAndAddress(name: string, address: string): string {
  return address ? `${name} · ${address}` : name;
}

function Stop({
  label,
  station,
  end,
  detail,
  locale,
}: {
  label: string;
  station: StationRef;
  end: boolean;
  detail: NonNullable<TripStopsProps["detail"]>;
  locale: TimeLocale;
}) {
  const name = stationName(station, locale);
  let body;
  if (detail === "full") {
    body = (
      <>
        <span className="block font-semibold">{name}</span>
        {station.address ? (
          <span className="block text-caption text-muted">{station.address}</span>
        ) : null}
      </>
    );
  } else if (detail === "inline") {
    body = nameAndAddress(name, station.address);
  } else {
    body = station.address || name;
  }
  return (
    <div className="flex flex-col gap-0.5 leading-[1.45]">
      {/* The dot is the label's ::before, so the <div> holds only <dt>/<dd>. */}
      <dt
        className={cn(
          "relative pl-6 text-xs font-semibold text-faint before:absolute before:top-1 before:left-0 before:size-2.5 before:rounded-full before:border-2 before:border-brand before:content-['']",
          end && "before:bg-brand",
        )}
      >
        {label}
      </dt>
      <dd
        className={cn("min-w-0 pl-6 [overflow-wrap:anywhere]", detail !== "full" && "text-caption")}
      >
        {body}
      </dd>
    </div>
  );
}

/**
 * Where the trip boards and drops off: each station's own name (the route
 * line above already names the province) and its address. The address is
 * the operator's Thai text in every UI language.
 */
export function TripStops({
  origin,
  destination,
  variant,
  detail = "full",
  className,
}: TripStopsProps) {
  const t = useTranslations("common.stops");
  const locale = useTimeLocale();

  if (variant === "columns") {
    const column = (label: string, station: StationRef) => (
      <div className="flex min-w-0 flex-col gap-0.5">
        <dt className="text-muted">{label}</dt>
        <dd className="leading-[1.45] [overflow-wrap:anywhere]">
          <span className="block font-semibold">{stationName(station, locale)}</span>
          {station.address ? (
            <span className="block text-caption text-muted">{station.address}</span>
          ) : null}
        </dd>
      </div>
    );
    return (
      <dl className={cn("grid grid-cols-2 gap-3 text-sm", className)}>
        {column(t("boardingPoint"), origin)}
        {column(t("dropOffPoint"), destination)}
      </dl>
    );
  }

  return (
    <dl className={cn("flex flex-col gap-2 text-sm", className)}>
      <Stop
        label={t("boarding")}
        station={origin}
        end={false}
        detail={variant === "boarding" ? "inline" : detail}
        locale={locale}
      />
      {variant === "both" ? (
        <Stop label={t("dropOff")} station={destination} end detail={detail} locale={locale} />
      ) : null}
    </dl>
  );
}
