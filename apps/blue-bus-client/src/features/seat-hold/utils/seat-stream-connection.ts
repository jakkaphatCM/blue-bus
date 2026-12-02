import type { SeatEvent } from "../types";
import { parseSeatEvent } from "./seat-events";
import { retryDelayMs } from "./stream-state";

/** `EventSource.CLOSED`; a literal so this module also runs where EventSource is missing. */
const CLOSED = 2;

/** The part of `EventSource` the connection uses. */
export interface StreamSource {
  readonly readyState: number;
  addEventListener(type: string, listener: (ev: MessageEvent<string>) => void): void;
  close(): void;
}

export interface SeatStreamHandlers {
  onOpen: () => void;
  onError: () => void;
  /** `ready` and `resync`: the map may have missed events, reload the snapshot. */
  onSnapshotNeeded: () => void;
  onSeat: (e: SeatEvent) => void;
}

/**
 * Keeps a seat stream open. While the browser retries on its own (an error
 * with readyState CONNECTING) nothing is done; once it gives up (CLOSED, e.g.
 * a 5xx answer) the stream is recreated after a backoff that resets on the
 * next `open`. Returns a dispose function that closes the stream and cancels
 * any pending retry; no handler runs after it.
 */
export function connectSeatStream(open: () => StreamSource, h: SeatStreamHandlers): () => void {
  let source: StreamSource | null = null;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let attempt = 0;
  let disposed = false;

  const connect = () => {
    timer = undefined;
    const s = open();
    source = s;
    s.addEventListener("open", () => {
      attempt = 0;
      h.onOpen();
    });
    s.addEventListener("ready", () => {
      h.onSnapshotNeeded();
    });
    s.addEventListener("resync", () => {
      h.onSnapshotNeeded();
    });
    s.addEventListener("seat", (ev) => {
      const e = parseSeatEvent(ev.data);
      if (e) h.onSeat(e);
    });
    s.addEventListener("error", () => {
      if (disposed) return;
      h.onError();
      if (s.readyState !== CLOSED) return;
      s.close();
      source = null;
      timer = setTimeout(connect, retryDelayMs(attempt));
      attempt += 1;
    });
  };

  connect();
  return () => {
    disposed = true;
    clearTimeout(timer);
    source?.close();
    source = null;
  };
}
