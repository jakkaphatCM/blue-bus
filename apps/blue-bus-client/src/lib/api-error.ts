import { isAxiosError } from "@/service/api";

export interface ApiFieldError {
  field: string;
  code: string;
  params?: Record<string, unknown>;
}

/**
 * The API's error envelope reduced to what the UI needs (D10): a stable code
 * to translate (`errors.<code>`) and per-field codes (`fieldErrors.<code>`).
 */
export interface ApiError {
  status: number;
  code: string;
  fields: ApiFieldError[];
}

const FALLBACK_CODE = "INTERNAL_SERVER_ERROR";

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function parseField(value: unknown): ApiFieldError | undefined {
  if (!isRecord(value) || typeof value.field !== "string" || typeof value.code !== "string") {
    return undefined;
  }
  return isRecord(value.params)
    ? { field: value.field, code: value.code, params: value.params }
    : { field: value.field, code: value.code };
}

/**
 * Turns anything thrown by an `api` call into an `ApiError`. A non-axios
 * error, a network failure or a response without the envelope (e.g. a proxy's
 * HTML 502) becomes `{ status: 0, code: "INTERNAL_SERVER_ERROR", fields: [] }`.
 */
export function parseApiError(error: unknown): ApiError {
  const fallback: ApiError = { status: 0, code: FALLBACK_CODE, fields: [] };
  if (!isAxiosError<unknown>(error) || !error.response) return fallback;

  const { status, data } = error.response;
  const body = isRecord(data) ? data.error : undefined;
  if (!isRecord(body) || typeof body.code !== "string" || body.code === "") return fallback;

  const fields = Array.isArray(body.fields)
    ? body.fields.map(parseField).filter((f): f is ApiFieldError => f !== undefined)
    : [];
  return { status, code: body.code, fields };
}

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

/**
 * The unavailable seats per leg of a `SEATS_UNAVAILABLE` answer: fields named
 * `legs[<i>].seatNos`, sorted by leg. Empty for any other error.
 */
export function unavailableSeatsByLeg(error: ApiError): { legIndex: number; seatNos: string[] }[] {
  if (error.code !== "SEATS_UNAVAILABLE") return [];
  const byLeg = new Map<number, string[]>();
  for (const field of error.fields) {
    const match = /^legs\[(\d+)\]\.seatNos$/.exec(field.field);
    const seatNos = field.params?.seatNos;
    if (!match || !Array.isArray(seatNos)) continue;
    const legIndex = Number(match[1]);
    const list = byLeg.get(legIndex) ?? [];
    for (const n of seatNos) {
      if (typeof n === "string" && !list.includes(n)) list.push(n);
    }
    byLeg.set(legIndex, list);
  }
  return [...byLeg]
    .map(([legIndex, seatNos]) => ({ legIndex, seatNos }))
    .sort((a, b) => a.legIndex - b.legIndex);
}

/**
 * The live pending order that blocks a new hold (B6): its ID and its
 * bookings' references in departure order.
 */
export interface PendingOrderRef {
  orderId: string;
  references: string[];
}

function orderRefFrom(error: ApiError, code: string): PendingOrderRef | null {
  if (error.code !== code) return null;
  const params = error.fields[0]?.params;
  const orderId = params?.orderId;
  const references: unknown = params?.references;
  if (typeof orderId !== "string" || orderId === "") return null;
  if (!Array.isArray(references) || references.length === 0) return null;
  const refs: string[] = [];
  for (const r of references) {
    if (typeof r !== "string" || r === "") return null;
    refs.push(r);
  }
  return { orderId, references: refs };
}

/**
 * The order a `PENDING_BOOKING_EXISTS` answer names
 * (`fields[0].params.orderId` and `.references`), or null for any other
 * error or a malformed answer.
 */
export function pendingOrderFrom(error: ApiError): PendingOrderRef | null {
  return orderRefFrom(error, "PENDING_BOOKING_EXISTS");
}

/**
 * The order a `PAYMENT_IN_PROGRESS` answer from `POST /holds` names (same
 * params), or null for any other error, the answer from `/payments` (no
 * fields) or a malformed one.
 */
export function paymentInProgressFrom(error: ApiError): PendingOrderRef | null {
  return orderRefFrom(error, "PAYMENT_IN_PROGRESS");
}
