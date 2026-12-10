import type { StaffStatus } from "../types";
import { NAME_MAX } from "./create-staff";

export type AccountAction = "deactivate" | "activate";

/** The one status change the card offers: deactivate an active member, activate an inactive one. */
export function accountActions(status: StaffStatus): AccountAction {
  return status === "active" ? "deactivate" : "activate";
}

export type NameCheck = { ok: true; name: string } | { ok: false; code: "REQUIRED" | "TOO_LONG" };

/** The API's name rule: trimmed, 1-100 characters (code points). */
export function validateStaffName(raw: string): NameCheck {
  const name = raw.trim();
  // eslint-disable-next-line @typescript-eslint/no-misused-spread -- code points on purpose
  const n = [...name].length;
  if (n === 0) return { ok: false, code: "REQUIRED" };
  if (n > NAME_MAX) return { ok: false, code: "TOO_LONG" };
  return { ok: true, name };
}
