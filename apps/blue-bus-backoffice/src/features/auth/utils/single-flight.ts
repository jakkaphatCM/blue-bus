export interface SingleFlightEntry<T> {
  promise: Promise<T>;
  /** Set once the promise resolves; until then the entry is in flight. */
  expiresAt?: number;
}

export interface KeyedSingleFlightOptions<T> {
  /** How long a resolved result is reused for the same key. */
  ttlMs: number;
  /** Clock in ms; injectable for tests. */
  now?: () => number;
  /** Backing map; pass a process-wide one to share it across module copies. */
  store?: Map<string, SingleFlightEntry<T>>;
}

/**
 * Wraps `fn` so concurrent calls with the same key share one in-flight
 * promise, and a call shortly after it resolved (within `ttlMs`) reuses the
 * result. A rejection is shared with the callers already waiting but is not
 * cached, so the next call tries again.
 */
export function createKeyedSingleFlight<T>(
  fn: (key: string) => Promise<T>,
  {
    ttlMs,
    now = Date.now,
    store = new Map<string, SingleFlightEntry<T>>(),
  }: KeyedSingleFlightOptions<T>,
): (key: string) => Promise<T> {
  function prune(at: number): void {
    for (const [key, entry] of store) {
      if (entry.expiresAt !== undefined && entry.expiresAt <= at) store.delete(key);
    }
  }

  return (key) => {
    prune(now());
    const existing = store.get(key);
    if (existing) return existing.promise;

    const entry: SingleFlightEntry<T> = {
      promise: fn(key).then(
        (value) => {
          entry.expiresAt = now() + ttlMs;
          return value;
        },
        (error: unknown) => {
          store.delete(key);
          throw error;
        },
      ),
    };
    store.set(key, entry);
    return entry.promise;
  };
}
