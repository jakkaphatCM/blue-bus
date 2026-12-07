import { z } from "zod";
import type { Schedule, ScheduleInput } from "../types";
import { toDuration } from "./timetable";

const TIME = /^([01]\d|2[0-3]):[0-5]\d$/;
// Fits numeric(10,2) like the API: at most 8 integer digits and 2 decimals, no sign.
const PRICE = /^\d{1,8}(\.\d{1,2})?$/;

// `abort` stops at the first failed check, so an empty field reads REQUIRED only.
const time = z.string().min(1, { error: "REQUIRED", abort: true }).regex(TIME, "INVALID_VALUE");

/**
 * The slot dialog's form, mirroring the API rules. Messages are codes the
 * dialog translates; the output adds `durationMinutes` (arrival ≤ departure
 * runs into the next day, arrival = departure is refused).
 */
export const slotFormSchema = z
  .object({
    departureTime: time,
    arrivalTime: time,
    weekdays: z.array(z.number().int().min(1).max(7)).min(1, "REQUIRED"),
    busId: z.string().min(1, "REQUIRED"),
    price: z
      .string()
      .trim()
      .min(1, { error: "REQUIRED", abort: true })
      .refine((p) => PRICE.test(p) && Number(p) > 0, "INVALID_PRICE"),
    active: z.boolean(),
  })
  .superRefine((v, ctx) => {
    if (
      TIME.test(v.departureTime) &&
      TIME.test(v.arrivalTime) &&
      v.departureTime === v.arrivalTime
    ) {
      ctx.addIssue({ code: "custom", path: ["arrivalTime"], message: "SAME_TIME" });
    }
  })
  .transform((v) => ({
    ...v,
    weekdays: [...new Set(v.weekdays)].sort((a, b) => a - b),
    durationMinutes: toDuration(v.departureTime, v.arrivalTime)?.minutes ?? 0,
  }));

export type SlotFormInput = z.input<typeof slotFormSchema>;
export type SlotFormOutput = z.output<typeof slotFormSchema>;
export type SlotFormField = keyof SlotFormInput;

export function slotFormDefaults(schedule?: Schedule): SlotFormInput {
  if (!schedule) {
    return { departureTime: "", arrivalTime: "", weekdays: [], busId: "", price: "", active: true };
  }
  return {
    departureTime: schedule.departureTime,
    arrivalTime: schedule.arrivalTime,
    weekdays: [...schedule.weekdays],
    busId: schedule.bus.id,
    price: schedule.price,
    active: schedule.active,
  };
}

/** The POST/PUT body; `routeId` only on create (PUT keeps the slot's route). */
export function toScheduleInput(values: SlotFormOutput, routeId?: string): ScheduleInput {
  return {
    ...(routeId ? { routeId } : {}),
    departureTime: values.departureTime,
    durationMinutes: values.durationMinutes,
    weekdays: values.weekdays,
    busId: values.busId,
    price: values.price,
    active: values.active,
  };
}

/** The full body of a slot with `active` flipped (the row switch). */
export function toggleInput(schedule: Schedule, active: boolean): ScheduleInput {
  return {
    departureTime: schedule.departureTime,
    durationMinutes: schedule.durationMinutes,
    weekdays: schedule.weekdays,
    busId: schedule.bus.id,
    price: schedule.price,
    active,
  };
}

/** The form field an API field error belongs under; null for a form-level error. */
export function slotFieldOf(apiField: string): SlotFormField | null {
  switch (apiField) {
    case "departureTime":
    case "arrivalTime":
    case "weekdays":
    case "busId":
    case "price":
      return apiField;
    case "durationMinutes":
      return "arrivalTime";
    default:
      return null;
  }
}
