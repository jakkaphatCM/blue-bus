"use client";

import { useCallback, useRef, useState } from "react";
import { useTimeLocale } from "@/hooks/use-time-locale";
import type { ApiError } from "@/lib/api-error";
import type { Booking } from "@/types/booking";
import { downloadTicketsPdf } from "../api/bookings-api";
import { pdfErrorFrom, pdfFilename } from "../utils/ticket-view";
import { runDownload, type DownloadState } from "../utils/tickets-download";

// Long enough for the browser to start reading the file after the click.
const REVOKE_AFTER_MS = 10_000;

/** Saves a Blob under `filename` through a temporary `<a download>`. */
function saveBlob(blob: Blob, filename: string): void {
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = filename;
  a.rel = "noopener";
  a.style.display = "none";
  document.body.append(a);
  a.click();
  a.remove();
  window.setTimeout(() => {
    URL.revokeObjectURL(url);
  }, REVOKE_AFTER_MS);
}

/**
 * The booking's tickets as one PDF (`bluebus-<reference>.pdf`) in the active
 * language. A call while one runs is ignored: the ref guards it before the
 * first await, so a double click sends one request (Review Focus 5).
 */
export interface TicketsDownloadState {
  download: () => void;
  busy: boolean;
  error: ApiError | null;
}

export function useDownloadTickets(booking: Booking): TicketsDownloadState {
  const locale = useTimeLocale();
  const inFlight = useRef(false);
  const [state, setState] = useState<DownloadState>({ busy: false, error: null });
  const { id, reference } = booking;
  const download = useCallback(() => {
    void runDownload(inFlight, {
      fetchPdf: () => downloadTicketsPdf(id, locale),
      save: (blob) => {
        saveBlob(blob, pdfFilename(reference));
      },
      toError: pdfErrorFrom,
      onChange: setState,
    });
  }, [id, reference, locale]);
  return { download, busy: state.busy, error: state.error };
}
