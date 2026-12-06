import type { BusType } from "../types";

/** "10-1003 กรุงเทพมหานคร" → number "10-1003", province "กรุงเทพมหานคร" (split at the first space). */
export function splitPlate(plate: string): { number: string; province: string } {
  const i = plate.indexOf(" ");
  return i === -1
    ? { number: plate, province: "" }
    : { number: plate.slice(0, i), province: plate.slice(i + 1).trim() };
}

const TYPE_LABEL: Record<BusType, string> = { standard: "มาตรฐาน", vip: "VIP" };

/** "10-1003 กรุงเทพมหานคร · VIP · 30 ที่นั่ง" */
export function busLabel(bus: { plate: string; type: BusType; capacity: number }): string {
  return `${bus.plate} · ${TYPE_LABEL[bus.type]} · ${String(bus.capacity)} ที่นั่ง`;
}
