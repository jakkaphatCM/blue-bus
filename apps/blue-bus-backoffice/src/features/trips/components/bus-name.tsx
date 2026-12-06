import { useTranslations } from "next-intl";
import { cn } from "@/lib/utils";
import type { BusType } from "../types";
import { splitPlate } from "../utils/bus-label";

/**
 * A bus by its full plate (number bold, province smaller), then type and
 * seats: "**10-1003** กรุงเทพมหานคร · มาตรฐาน · 40 ที่". Never a short code.
 */
export function BusName({
  bus,
  className,
  plateOnly = false,
}: {
  bus: { plate: string; type: BusType; capacity: number };
  className?: string;
  /** Only the plate, for a sentence that names the bus. */
  plateOnly?: boolean;
}) {
  const t = useTranslations("trips.bus");
  const { number, province } = splitPlate(bus.plate);
  return (
    <span className={className}>
      <b className="font-bold">{number}</b>
      {province ? (
        <>
          {" "}
          <span className={cn("text-xs font-normal", !plateOnly && "text-faint")}>{province}</span>
        </>
      ) : null}
      {plateOnly ? null : (
        <>
          {" · "}
          {t(`type.${bus.type}`)}
          {" · "}
          {t("seats", { count: bus.capacity })}
        </>
      )}
    </span>
  );
}
