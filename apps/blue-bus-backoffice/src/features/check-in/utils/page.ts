import type { CheckInVerdict } from "../types";
import type { CheckInWindow } from "./manifest";

export interface WindowControls {
  /** Row check-in buttons and the lookup card are rendered. */
  show: boolean;
  /** Rendered but not usable yet (before the window opens). */
  disabled: boolean;
}

/** Which check-in controls a window state offers; `canManage` is `can("manage", "CheckIn")`. */
export function controlsFor(window: CheckInWindow, canManage: boolean): WindowControls {
  if (!canManage || window === "closed" || window === "cancelled") {
    return { show: false, disabled: true };
  }
  return { show: true, disabled: window === "notYet" };
}

/** The booking reference is 6 characters; the API normalises case and padding. */
export function isReference(value: string): boolean {
  return value.trim().length === 6;
}

/** The verdict a row check-in must surface: the first result that is not a plain success. */
export function rowVerdict(results: CheckInVerdict[]): CheckInVerdict | null {
  return results.find((v) => v.outcome !== "checked_in") ?? null;
}
