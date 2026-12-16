import { z } from "zod";
import { CHECKOUT_DRAFT_KEY, clearCheckoutDraft } from "@/lib/checkout-draft-key";
import type { Hold, HoldLegInput } from "@/types/hold";
import type { CheckoutValues } from "./passenger-schema";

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

/** The match key of a hold's draft: its leg trip IDs joined by "+" ("A" one-way, "A+B" round trip). */
export function draftTripKey(hold: Hold): string {
  return hold.legs.map((leg) => leg.trip.id).join("+");
}

export function saveDraft(
  hold: Hold,
  values: CheckoutValues,
  userId: string,
  now = Date.now(),
): void {
  const tripId = draftTripKey(hold);
  if (!tripId || !userId) return;
  const draft: CheckoutDraft = { userId, tripId, hold, values, savedAt: now };
  try {
    sessionStorage.setItem(CHECKOUT_DRAFT_KEY, JSON.stringify(draft));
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
  provinceEn: z.string().nullable().default(null),
  // Drafts saved before stations carried an address still load.
  address: z.string().default(""),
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
  /** Only a draft for this trip key (`draftTripKey`); any when left out. */
  tripKey?: string;
  now?: number;
}

/**
 * The stored draft for this user (and trip, when given). A draft that is
 * malformed, older than 60 minutes or saved by another user is removed: it
 * can never be shown again and may hold someone's identity numbers. A valid
 * draft for another trip of the same user stays; it is only not returned.
 */
export function loadDraft({
  userId,
  tripKey,
  now = Date.now(),
}: LoadDraftOptions): CheckoutDraft | null {
  let raw: string | null;
  try {
    raw = sessionStorage.getItem(CHECKOUT_DRAFT_KEY);
  } catch {
    return null;
  }
  if (!raw) return null;
  let draft: CheckoutDraft;
  try {
    const parsed = draftShape.safeParse(JSON.parse(raw));
    if (!parsed.success) {
      clearDraft();
      return null;
    }
    draft = parsed.data;
  } catch {
    clearDraft();
    return null;
  }
  // No session user yet: nothing to compare with, so leave the draft alone.
  if (!userId) return null;
  if (draft.userId !== userId || now - draft.savedAt > MAX_AGE_MS) {
    clearDraft();
    return null;
  }
  if (tripKey !== undefined && draft.tripId !== tripKey) return null;
  return draft;
}

export function clearDraft(): void {
  clearCheckoutDraft();
}

/** Keeps passengers by position, drops extras, pads with empty ones; contact is kept. */
export function fitDraftToSeats(values: CheckoutValues, seatCount: number): CheckoutValues {
  const passengers = values.passengers.slice(0, seatCount);
  while (passengers.length < seatCount) {
    passengers.push({ fullName: "", idType: "national_id", idNumber: "" });
  }
  return { ...values, passengers };
}

/** The legs (trip and seats each) to hold again, from the draft's hold. */
export function reholdVariables(draft: CheckoutDraft): { legs: HoldLegInput[] } {
  return { legs: draft.hold.legs.map((leg) => ({ tripId: leg.trip.id, seatNos: leg.seatNos })) };
}
