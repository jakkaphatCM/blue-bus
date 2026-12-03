import type { Hold } from "@/types/hold";
import type { CheckoutValues } from "./passenger-schema";

const KEY = "bluebus.checkout-draft";
const MAX_AGE_MS = 60 * 60 * 1000;

/**
 * The checkout form kept in sessionStorage so it survives a reload, the hold
 * running out and re-picking seats. `hold` is the last hold seen (no personal
 * data): the expired state needs its trip card and seats.
 */
export interface CheckoutDraft {
  tripId: string;
  hold: Hold;
  values: CheckoutValues;
  savedAt: number;
}

export function saveDraft(hold: Hold, values: CheckoutValues, now = Date.now()): void {
  const tripId = hold.legs[0]?.trip.id;
  if (!tripId) return;
  const draft: CheckoutDraft = { tripId, hold, values, savedAt: now };
  try {
    sessionStorage.setItem(KEY, JSON.stringify(draft));
  } catch {
    // Storage full or blocked: the draft is a convenience only.
  }
}

export function loadDraft(tripId: string, now = Date.now()): CheckoutDraft | null {
  try {
    const raw = sessionStorage.getItem(KEY);
    if (!raw) return null;
    const draft = JSON.parse(raw) as Partial<CheckoutDraft> | null;
    if (draft?.tripId !== tripId) return null;
    if (typeof draft.savedAt !== "number" || now - draft.savedAt > MAX_AGE_MS) return null;
    if (!draft.hold || !draft.values) return null;
    return draft as CheckoutDraft;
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
