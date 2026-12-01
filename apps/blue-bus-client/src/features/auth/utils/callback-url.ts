// Any C0 control character or DEL. Browsers strip tab/CR/LF from URLs before
// resolving them, so "/\t/evil.com" would become the protocol-relative
// "//evil.com" (Review Focus 4).
const CONTROL_CHARS = /[\u0000-\u001f\u007f]/;
const PROBE_ORIGIN = "http://callback-url.invalid";

/**
 * Returns `raw` as a normalized same-origin path ("/trips/01J?seat=3") or
 * `fallback`. Rejected: absolute and protocol-relative URLs ("https://evil.com",
 * "//evil.com"), backslashes anywhere (browsers treat "/\evil.com" as
 * "//evil.com"), control characters, "javascript:", any value that does not
 * resolve to the same origin, and dot segments that normalize to a
 * protocol-relative path ("/.//evil.com", "/%2e//evil.com", "/a/..//evil.com").
 * The normalized path is returned, so what is checked is what is followed.
 */
export function safeCallbackUrl(raw: string | null | undefined, fallback: string): string {
  if (!raw?.startsWith("/") || raw.startsWith("//")) return fallback;
  if (raw.includes("\\") || CONTROL_CHARS.test(raw)) return fallback;
  try {
    const resolved = new URL(raw, PROBE_ORIGIN);
    if (resolved.origin !== PROBE_ORIGIN || resolved.pathname.startsWith("//")) return fallback;
    return `${resolved.pathname}${resolved.search}${resolved.hash}`;
  } catch {
    return fallback;
  }
}

/** `path` with `?callbackUrl=` appended when there is one to carry along. */
export function withCallbackUrl(path: string, callbackUrl: string | undefined): string {
  return callbackUrl ? `${path}?callbackUrl=${encodeURIComponent(callbackUrl)}` : path;
}
