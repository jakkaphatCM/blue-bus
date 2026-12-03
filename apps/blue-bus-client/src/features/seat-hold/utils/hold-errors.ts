import type { ApiError } from "@/lib/api-error";

/**
 * The seats a `SEATS_UNAVAILABLE` answer names (`fields[].params.seatNos`,
 * one field per leg), without repeats. Empty for any other error.
 */
export function unavailableSeatsFrom(error: ApiError): string[] {
  if (error.code !== "SEATS_UNAVAILABLE") return [];
  const out: string[] = [];
  for (const field of error.fields) {
    const seatNos = field.params?.seatNos;
    if (!Array.isArray(seatNos)) continue;
    for (const n of seatNos) {
      if (typeof n === "string" && !out.includes(n)) out.push(n);
    }
  }
  return out;
}
