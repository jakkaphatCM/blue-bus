import { z } from "zod";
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

// What a stored draft must look like before the pages read it: every field
// the form and the expired view use, with its type. sessionStorage can hold
// anything (an older build's draft, a hand edit), and a missing string would
// throw while rendering.
const stationShape = z.object({
  id: z.string(),
  nameTh: z.string(),
  nameEn: z.string().nullable(),
  province: z.string(),
});

const holdShape = z.object({
  id: z.string(),
  expiresAt: z.string(),
  serverTime: z.string(),
  total: z.string(),
  legs: z
    .array(
      z.object({
        trip: z.object({
          id: z.string(),
          departureAt: z.string(),
          arrivalAt: z.string(),
          price: z.string(),
          busType: z.enum(["standard", "vip"]),
          layout: z.enum(["2-2", "2-1"]),
          origin: stationShape,
          destination: stationShape,
          seatsLeft: z.number(),
          capacity: z.number(),
        }),
        seatNos: z.array(z.string()),
        price: z.string(),
        subtotal: z.string(),
      }),
    )
    .min(1),
});

const draftShape = z.object({
  userId: z.string(),
  tripId: z.string(),
  savedAt: z.number(),
  hold: holdShape,
  values: z.object({
    passengers: z.array(
      z.object({
        fullName: z.string(),
        idType: z.enum(["national_id", "passport"]),
        idNumber: z.string(),
      }),
    ),
    contact: z.object({ phone: z.string(), email: z.string() }),
  }),
}) satisfies z.ZodType<CheckoutDraft>;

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
    const parsed = draftShape.safeParse(JSON.parse(raw));
    if (!parsed.success) return null;
    const draft = parsed.data;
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
