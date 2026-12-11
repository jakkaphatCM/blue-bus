import type { Translate } from "./timetable";
import type { BusType } from "../types";

export { splitPlate } from "@/lib/bus-plate";

/** "10-1003 กรุงเทพมหานคร · มาตรฐาน · 40 ที่" (or "· Standard · 40 seats"), via `trips.bus.*`. */
export function busLabel(
  bus: { plate: string; type: BusType; capacity: number },
  t: Translate,
): string {
  return [
    bus.plate,
    t(`trips.bus.type.${bus.type}`),
    t("trips.bus.seats", { count: bus.capacity }),
  ].join(" · ");
}
