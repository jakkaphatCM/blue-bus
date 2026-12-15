import type { FieldPath } from "react-hook-form";
import type { CountdownTone } from "@/lib/countdown";
import type { IdDocType } from "@/types/booking";
import type { Hold } from "@/types/hold";
import { fitDraftToSeats } from "./draft-storage";
import { normalizeIdNumber, normalizeName, type CheckoutValues } from "./passenger-schema";

export interface CheckoutViewInput {
  /** The session is known and signed in. */
  ready: boolean;
  /** GET /auth/me has settled (answered or failed): the form's starting phone is known. */
  profileSettled: boolean;
  /** GET /holds/current has answered (data in the cache). */
  holdLoaded: boolean;
  /** GET /holds/current failed and there is nothing cached. */
  holdFailed: boolean;
  /** GET /orders/current has settled (answered or failed). */
  orderLoaded: boolean;
  hasHold: boolean;
  /** The hold's countdown tone; null before the client clock starts. */
  holdTone: CountdownTone | null;
  /** The caller's pending order, from GET /orders/current. */
  pendingOrderId: string | null;
}

export type CheckoutView =
  | { kind: "loading" }
  | { kind: "error" }
  | { kind: "form" }
  | { kind: "redirect"; orderId: string }
  | { kind: "expired" };

/**
 * What `/booking` shows. A live hold always gets the form. Without one, a
 * pending order wins (Back from its pay page must not land on an empty form,
 * Review Focus 5); otherwise the B9 expired state, built from the draft.
 */
export function checkoutView(input: CheckoutViewInput): CheckoutView {
  if (!input.ready) return { kind: "loading" };
  if (input.holdFailed) return { kind: "error" };
  if (!input.holdLoaded) return { kind: "loading" };
  if (input.hasHold) {
    if (input.holdTone === null) return { kind: "loading" };
    if (input.holdTone !== "expired") {
      // The form takes its starting values once, so it must not mount before /me settles.
      return input.profileSettled ? { kind: "form" } : { kind: "loading" };
    }
  }
  if (!input.orderLoaded) return { kind: "loading" };
  if (input.pendingOrderId) return { kind: "redirect", orderId: input.pendingOrderId };
  return { kind: "expired" };
}

/**
 * The form's starting values: the draft fitted to the seats (the draft wins,
 * its phone too), or empty with the account email and the profile phone.
 */
export function initialCheckoutValues(
  draftValues: CheckoutValues | null,
  seatCount: number,
  email: string,
  phone: string,
): CheckoutValues {
  if (draftValues) return fitDraftToSeats(draftValues, seatCount);
  return fitDraftToSeats({ passengers: [], contact: { phone, email } }, seatCount);
}

type PassengerField = "fullName" | "idType" | "idNumber";

/** `passengers.{i}.{name}`, typed as the form path it is. */
export function passengerPath<K extends PassengerField>(
  index: number,
  name: K,
): `passengers.${number}.${K}` {
  return `passengers.${String(index)}.${name}` as `passengers.${number}.${K}`;
}

const PASSENGER_FIELD = /^passengers\[(\d+)\]\.(fullName|idType|idNumber)$/u;

/** The form path of an API `fields[].field`, or null when it names no single input. */
export function formFieldPath(apiField: string): FieldPath<CheckoutValues> | null {
  if (apiField === "contact.phone" || apiField === "contact.email") return apiField;
  const match = PASSENGER_FIELD.exec(apiField);
  if (!match) return null;
  const [, index = "0", name = "fullName"] = match;
  return passengerPath(Number(index), name as PassengerField);
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null;
}

function countErrors(node: unknown): number {
  if (!isRecord(node)) return 0;
  if (typeof node.type === "string") return 1;
  let total = 0;
  for (const [key, child] of Object.entries(node)) {
    if (key !== "ref") total += countErrors(child);
  }
  return total;
}

/** Field errors in a react-hook-form `errors` object; the root (server) error is not a field. */
export function countFieldErrors(errors: Record<string, unknown>): number {
  let total = 0;
  for (const [key, child] of Object.entries(errors)) {
    if (key !== "root") total += countErrors(child);
  }
  return total;
}

/** The last 4 characters of the number as the API will store it. */
export function idLast4(type: IdDocType, raw: string): string {
  return normalizeIdNumber(type, raw).slice(-4);
}

export interface ReviewPassenger {
  fullName: string;
  idType: IdDocType;
  last4: string;
  seatNos: string[];
}

/** The review list: passenger i takes seat i of each leg, numbers masked. */
export function reviewPassengers(hold: Hold, values: CheckoutValues): ReviewPassenger[] {
  return values.passengers.map((p, i) => ({
    fullName: normalizeName(p.fullName),
    idType: p.idType,
    last4: idLast4(p.idType, p.idNumber),
    seatNos: hold.legs.flatMap((leg) => {
      const seatNo = leg.seatNos[i];
      return seatNo === undefined ? [] : [seatNo];
    }),
  }));
}

export type StepFocus = { kind: "field"; path: FieldPath<CheckoutValues> } | { kind: "heading" };

/**
 * Where focus goes after the step changes: back on step 1 with fields the
 * server refused, the first of them; otherwise the new step's heading.
 */
export function focusAfterStepChange(
  step: 1 | 2,
  pendingField: FieldPath<CheckoutValues> | null,
): StepFocus {
  return step === 1 && pendingField ? { kind: "field", path: pendingField } : { kind: "heading" };
}

/** GET /auth/me has answered or failed, so the form's starting phone is known. */
export function isProfileSettled(query: { data: unknown; isError: boolean }): boolean {
  return query.data !== undefined || query.isError;
}
