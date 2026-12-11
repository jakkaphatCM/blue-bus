"use client";

import { useLocale } from "next-intl";
import { useCallback, useRef, useState } from "react";
import { downloadTicketsPdf } from "../api/bookings-api";
import type { TicketLang } from "../types";
import { pdfFilename, runOnce } from "../utils/pdf-download";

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
 * The booking's tickets as one PDF in the active language. A click while one
 * download runs is ignored (one request per click, like the client).
 */
export function useDownloadTickets(bookingId: string, reference: string) {
  const lang: TicketLang = useLocale() === "en" ? "en" : "th";
  const inFlight = useRef(false);
  const [busy, setBusy] = useState(false);
  const [failed, setFailed] = useState(false);
  const download = useCallback(() => {
    void runOnce(inFlight, async () => {
      setBusy(true);
      setFailed(false);
      try {
        saveBlob(await downloadTicketsPdf(bookingId, lang), pdfFilename(reference));
      } catch {
        setFailed(true);
      } finally {
        setBusy(false);
      }
    });
  }, [bookingId, reference, lang]);
  return { download, busy, failed };
}
