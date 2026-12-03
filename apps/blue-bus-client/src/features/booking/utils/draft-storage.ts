import type { Hold } from "@/types/hold";
import type { CheckoutValues } from "./passenger-schema";

const KEY = "bluebus.checkout-draft";
const MAX_AGE_MS = 60 * 60 * 1000;

/**
 * The checkout form kept in sessionStorage so it survives a reload, the hold
 * running out and re-picking seats. `hold` is the last hold seen (no personal
 * data): the expired state needs its trip card and seats. `userId` is the
 * signed-in user who typed it: the values carry full identity numbers, so a
 * draft left in the tab by someone else is never shown.
 */
export interface CheckoutDraft {
  userId: string;
  tripId: string;
  hold: Hold;
  values: CheckoutValues;
  savedAt: number;
}

export function saveDraft(
  hold: Hold,
  values: CheckoutValues,
  userId: string,
  now = Date.now(),
): void {
  const tripId = hold.legs[0]?.trip.id;
  if (!tripId || !userId) return;
  const draft: CheckoutDraft = { userId, tripId, hold, values, savedAt: now };
  try {
    sessionStorage.setItem(KEY, JSON.stringify(draft));
  } catch {
    // Storage full or blocked: the draft is a convenience only.
  }
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

/** Enough of the shape that the pages can read it without crashing. */
function isDraftShape(value: unknown): value is CheckoutDraft {
  if (!isRecord(value)) return false;
  const { userId, tripId, savedAt, hold, values } = value;
  if (typeof userId !== "string" || typeof tripId !== "string") return false;
  if (typeof savedAt !== "number") return false;
  if (!isRecord(hold) || typeof hold.id !== "string" || !Array.isArray(hold.legs)) return false;
  const legsOk = hold.legs.every(
    (leg) => isRecord(leg) && isRecord(leg.trip) && Array.isArray(leg.seatNos),
  );
  if (!legsOk) return false;
  if (!isRecord(values) || !Array.isArray(values.passengers) || !isRecord(values.contact)) {
    return false;
  }
  return values.passengers.every(isRecord);
}

export interface LoadDraftOptions {
  /** The signed-in user; a draft saved by anyone else is ignored. */
  userId: string;
  /** Only a draft for this trip; any trip when left out. */
  tripId?: string;
  now?: number;
}

export function loadDraft({
  userId,
  tripId,
  now = Date.now(),
}: LoadDraftOptions): CheckoutDraft | null {
  try {
    const raw = sessionStorage.getItem(KEY);
    if (!raw) return null;
    const draft: unknown = JSON.parse(raw);
    if (!isDraftShape(draft)) return null;
    if (!userId || draft.userId !== userId) return null;
    if (tripId !== undefined && draft.tripId !== tripId) return null;
    if (now - draft.savedAt > MAX_AGE_MS) return null;
    return draft;
  } catch {
    return null;
  }
}

export function clearDraft(): void {
  try {
    sessionStorage.removeItem(KEY);
  } catch {
    // ignore
  }
}

/** Keeps passengers by position, drops extras, pads with empty ones; contact is kept. */
export function fitDraftToSeats(values: CheckoutValues, seatCount: number): CheckoutValues {
  const passengers = values.passengers.slice(0, seatCount);
  while (passengers.length < seatCount) {
    passengers.push({ fullName: "", idType: "national_id", idNumber: "" });
  }
  return { ...values, passengers };
}

/** The trip and seats to hold again, from the first leg of the draft's hold. */
export function reholdVariables(draft: CheckoutDraft): { tripId: string; seatNos: string[] } {
  const leg = draft.hold.legs[0];
  return { tripId: leg?.trip.id ?? draft.tripId, seatNos: leg?.seatNos ?? [] };
}
