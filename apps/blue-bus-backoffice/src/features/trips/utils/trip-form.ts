import { z } from "zod";
import { formatTime } from "@/lib/format-date";
import type { ApiError } from "@/lib/api-error";
import type { CreateTripInput, EditTripInput, SeatCounts, TripOpsView } from "../types";
import { shiftDate, todayInBangkok } from "./trip-list";
import { toDuration, type Translate } from "./timetable";
import { holdDeadlineTime } from "./trip-ops";

const TIME = /^([01]\d|2[0-3]):[0-5]\d$/;
const DATE = /^\d{4}-\d{2}-\d{2}$/;
// Fits numeric(10,2) like the API: at most 8 integer digits and 2 decimals, no sign.
const PRICE = /^\d{1,8}(\.\d{1,2})?$/;

const time = z.string().min(1, { error: "REQUIRED", abort: true }).regex(TIME, "INVALID_VALUE");

/**
 * The one-off trip form. Messages are codes the dialog translates. `today` is
 * the Asia/Bangkok date: a departure day before it is DATE_IN_PAST at once (a
 * time already gone today is the API's call).
 */
export function tripFormSchema(today: string) {
  return z
    .object({
      routeId: z.string().min(1, "REQUIRED"),
      date: z
        .string()
        .min(1, { error: "REQUIRED", abort: true })
        .regex(DATE, { error: "INVALID_VALUE", abort: true })
        .refine((d) => d >= today, "DATE_IN_PAST"),
      departureTime: time,
      arrivalTime: time,
      busId: z.string().min(1, "REQUIRED"),
      price: z
        .string()
        .trim()
        .min(1, { error: "REQUIRED", abort: true })
        .refine((p) => PRICE.test(p) && Number(p) > 0, "INVALID_PRICE"),
    })
    .superRefine((v, ctx) => {
      if (TIME.test(v.departureTime) && v.departureTime === v.arrivalTime) {
        ctx.addIssue({ code: "custom", path: ["arrivalTime"], message: "SAME_TIME" });
      }
    });
}

export type TripFormInput = z.input<ReturnType<typeof tripFormSchema>>;
export type TripFormOutput = z.output<ReturnType<typeof tripFormSchema>>;
export type TripFormField = keyof TripFormInput;

export const tripFormDefaults = (today: string): TripFormInput => ({
  routeId: "",
  date: today,
  departureTime: "",
  arrivalTime: "",
  busId: "",
  price: "",
});

export interface TripInstants {
  departureAt: string;
  arrivalAt: string;
  /** Arrival is on the day after the departure day ("+1 วัน"). */
  nextDay: boolean;
}

/**
 * RFC 3339 instants (+07:00) from the departure day and two wall-clock times;
 * an arrival at or before the departure time is the next day. Null while the
 * inputs are incomplete or the times are equal.
 */
export function tripInstants(date: string, dep: string, arr: string): TripInstants | null {
  if (!DATE.test(date)) return null;
  const run = toDuration(dep, arr);
  if (!run) return null;
  const arrivalDate = run.nextDay ? shiftDate(date, 1) : date;
  return {
    departureAt: `${date}T${dep}:00+07:00`,
    arrivalAt: `${arrivalDate}T${arr}:00+07:00`,
    nextDay: run.nextDay,
  };
}

export function toCreateTripInput(values: TripFormOutput): CreateTripInput {
  const instants = tripInstants(values.date, values.departureTime, values.arrivalTime);
  return {
    routeId: values.routeId,
    busId: values.busId,
    departureAt: instants?.departureAt ?? "",
    arrivalAt: instants?.arrivalAt ?? "",
    price: values.price,
  };
}

/** The form field an API field error belongs under; null for a form-level error. */
export function tripFieldOf(apiField: string): TripFormField | null {
  switch (apiField) {
    case "routeId":
    case "busId":
    case "price":
      return apiField;
    case "departureAt":
      return "departureTime";
    case "arrivalAt":
      return "arrivalTime";
    default:
      return null;
  }
}

/** The edit form's start values: the trip as it is now (`busId` comes from the bus list, the trip names only a plate). */
export function editFormDefaults(v: TripOpsView, busId: string): TripFormInput {
  return {
    routeId: v.routeId,
    date: todayInBangkok(new Date(v.departureAt)),
    departureTime: formatTime(v.departureAt),
    arrivalTime: formatTime(v.arrivalAt),
    busId,
    price: v.price,
  };
}

/** Body of PATCH `/admin/trips/:tripId`: the same fields as create, all required. */
export function toEditTripInput(values: TripFormOutput): EditTripInput {
  return toCreateTripInput(values);
}

/**
 * How many seats (sold plus awaiting payment) the time change touches, when the form
 * moves the departure or arrival; null when no time changed or no seat is booked.
 * A seat count, not a booking count: one booking holds several seats.
 */
export function timeChangeSeats(
  v: Pick<TripOpsView, "departureAt" | "arrivalAt" | "seats">,
  values: Pick<TripFormInput, "date" | "departureTime" | "arrivalTime">,
): number | null {
  const count = v.seats.sold + v.seats.pendingPayment;
  if (count === 0) return null;
  const next = tripInstants(values.date, values.departureTime, values.arrivalTime);
  if (!next) return null;
  const moved =
    Date.parse(next.departureAt) !== Date.parse(v.departureAt) ||
    Date.parse(next.arrivalAt) !== Date.parse(v.arrivalAt);
  return moved ? count : null;
}

/** How many blocked seats a bus change clears (a new bus rebuilds the seat map); 0 while the bus stays. */
export function blockedSeatsDropped(
  seats: Pick<SeatCounts, "blocked">,
  busChanged: boolean,
): number {
  return busChanged ? seats.blocked : 0;
}

/**
 * The edit form field an API field error belongs under: a refused move to
 * another day sits under the date, every other `departureAt` error under the
 * departure time.
 */
export function editFieldOf(apiField: string, code: string): TripFormField | null {
  if (apiField === "departureAt" && code === "DATE_MOVE_LOCKED") return "date";
  return tripFieldOf(apiField);
}

/** Top-level API codes shown under the field they are about. */
export const TRIP_CODE_FIELD: Readonly<Record<string, TripFormField>> = {
  TRIP_BUS_OVERLAP: "busId",
  BUS_INACTIVE: "busId",
  BUS_NOT_FOUND: "busId",
  ROUTE_INACTIVE: "routeId",
  ROUTE_NOT_FOUND: "routeId",
};
/** Codes that mean a list under a field was stale; it has refetched. */
export const STALE_BUS = new Set(["TRIP_BUS_OVERLAP", "BUS_INACTIVE", "BUS_NOT_FOUND"]);
export const STALE_ROUTE = new Set(["ROUTE_INACTIVE", "ROUTE_NOT_FOUND"]);

/** Where a failed write's error goes: under fields, else the one named by its code, else the form. */
export interface TripErrorPlacement {
  fields: { field: TripFormField; code: string; params?: Record<string, unknown> }[];
  /** An API code for the form-level alert, when nothing could be placed. */
  formCode: string | null;
}

export function placeTripError(
  error: Pick<ApiError, "code" | "fields">,
  fieldOf: (apiField: string, code: string) => TripFormField | null,
): TripErrorPlacement {
  const fields: TripErrorPlacement["fields"] = [];
  for (const f of error.fields) {
    const field = fieldOf(f.field, f.code);
    if (field) fields.push({ field, code: f.code, params: f.params });
  }
  if (fields.length > 0) return { fields, formCode: null };
  const target = TRIP_CODE_FIELD[error.code];
  if (target) return { fields: [{ field: target, code: error.code }], formCode: null };
  return { fields: [], formCode: error.code };
}

/** Translators and key builders the field text needs (the auth feature's, injected so this stays pure). */
export interface TripFieldText {
  /** `trips.list.dialog.*`. */
  dialog: Translate;
  /** The root catalog. */
  root: Translate;
  errorKey: (code: string) => string;
  fieldKey: (code: string) => string;
}

/** The text under a form field for a form (zod) or API code; `params` are the API field error's. */
export function tripFieldText(
  field: TripFormField,
  code: string | undefined,
  tr: TripFieldText,
  params?: Record<string, unknown>,
): string | undefined {
  if (!code) return undefined;
  if (code === "REQUIRED") {
    if (field === "routeId") return tr.dialog("routeRequired");
    if (field === "busId") return tr.dialog("busRequired");
  }
  if (code === "SAME_TIME") return tr.dialog("sameTime");
  if (code === "INVALID_PRICE" || (field === "price" && code === "INVALID_VALUE")) {
    return tr.dialog("invalidPrice");
  }
  if (code === "BEFORE_HOLD_DEADLINE") {
    const deadline = params?.deadline;
    return tr.root(tr.fieldKey(code), {
      time: typeof deadline === "string" ? holdDeadlineTime(deadline) : "",
    });
  }
  if (code in TRIP_CODE_FIELD) return tr.root(tr.errorKey(code));
  return tr.root(tr.fieldKey(code));
}

/** The edit's client-side refusal: a moved day on a trip whose `locks.dateMove` is set (the API says the same). */
export function editClientError(
  v: Pick<TripOpsView, "locks">,
  initialDate: string,
  values: Pick<TripFormInput, "date">,
): { field: TripFormField; code: string } | null {
  return v.locks.dateMove && values.date !== initialDate
    ? { field: "date", code: "DATE_MOVE_LOCKED" }
    : null;
}

/** The trip's bus id: the trip names its bus only by plate, so look it up in the (unfiltered) bus list; null when absent. */
export function resolveBusId(
  buses: readonly { id: string; plate: string }[],
  plate: string,
): string | null {
  return buses.find((b) => b.plate === plate)?.id ?? null;
}
