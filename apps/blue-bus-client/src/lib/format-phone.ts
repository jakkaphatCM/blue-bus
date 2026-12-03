/**
 * A Thai phone number grouped for reading (display only; the API gets the
 * normalized digits). Spaces and dashes typed in are ignored: 10 digits read
 * 3-3-4 ("081 234 5678"), a 9-digit Bangkok number 2-3-4 ("02 123 4567").
 * Anything else comes back unchanged.
 */
export function formatPhone(raw: string): string {
  const digits = raw.replace(/[\s-]/gu, "");
  const match = /^(\d{3})(\d{3})(\d{4})$/u.exec(digits) ?? /^(02)(\d{3})(\d{4})$/u.exec(digits);
  return match ? match.slice(1).join(" ") : raw;
}
