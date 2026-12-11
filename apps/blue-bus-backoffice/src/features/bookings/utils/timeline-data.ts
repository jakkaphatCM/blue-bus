// Timeline `data` is Record<string, unknown> on the wire (keys depend on the
// kind). These readers narrow one key and answer null for a missing or
// mistyped value, so an unexpected payload never crashes the page.

export function str(data: Record<string, unknown>, key: string): string | null {
  const v = data[key];
  return typeof v === "string" && v !== "" ? v : null;
}

export function num(data: Record<string, unknown>, key: string): number | null {
  const v = data[key];
  return typeof v === "number" && Number.isFinite(v) ? v : null;
}

export function bool(data: Record<string, unknown>, key: string): boolean {
  return data[key] === true;
}

export function strList(data: Record<string, unknown>, key: string): string[] {
  const v = data[key];
  return Array.isArray(v) ? v.filter((x): x is string => typeof x === "string" && x !== "") : [];
}

/** `value` when it is one of `allowed`, else null. */
export function oneOf<T extends string>(value: string | null, allowed: readonly T[]): T | null {
  return value !== null && (allowed as readonly string[]).includes(value) ? (value as T) : null;
}
