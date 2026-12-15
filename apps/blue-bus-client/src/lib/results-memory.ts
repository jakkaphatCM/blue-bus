export const RESULTS_MEMORY_KEY = "bluebus.results-url";

const SEARCH_KEYS = ["from", "to", "date", "return", "out"] as const;

function defaultStorage(): Storage | null {
  try {
    return typeof sessionStorage === "undefined" ? null : sessionStorage;
  } catch {
    return null;
  }
}

/** Remembers the last results url (`/trips?…`) so seat page back links keep its filters. */
export function rememberResultsUrl(url: string, storage?: Storage | null): void {
  if (!url.startsWith("/trips?")) return;
  try {
    const store = storage === undefined ? defaultStorage() : storage;
    store?.setItem(RESULTS_MEMORY_KEY, url);
  } catch {
    // Storage may be unavailable or full: the back link just loses its filters.
  }
}

function searchOf(url: string): string[] | null {
  try {
    const params = new URL(url, "http://x").searchParams;
    return SEARCH_KEYS.map((k) => params.get(k) ?? "\u0000");
  } catch {
    return null;
  }
}

/** The remembered url when it is the same search as `fallback`, otherwise `fallback`. */
export function recallResultsUrl(fallback: string, storage?: Storage | null): string {
  try {
    const store = storage === undefined ? defaultStorage() : storage;
    const stored = store?.getItem(RESULTS_MEMORY_KEY);
    if (!stored?.startsWith("/trips?")) return fallback;
    const a = searchOf(stored);
    const b = searchOf(fallback);
    if (!a || !b) return fallback;
    if (a.some((v, i) => v !== b[i])) return fallback;
    return stored;
  } catch {
    return fallback;
  }
}
