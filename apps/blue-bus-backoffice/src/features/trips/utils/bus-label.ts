import type { Translate } from "./timetable";
import type { BusType } from "../types";

/** "10-1003 กรุงเทพมหานคร" → number "10-1003", province "กรุงเทพมหานคร" (split at the first space). */
export function splitPlate(plate: string): { number: string; province: string } {
  const i = plate.indexOf(" ");
  return i === -1
    ? { number: plate, province: "" }
    : { number: plate.slice(0, i), province: plate.slice(i + 1).trim() };
}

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
