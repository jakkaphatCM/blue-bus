import type { ApiError } from "@/lib/api-error";
import { errorMessageKey } from "@/lib/error-messages";

export interface DownloadState {
  busy: boolean;
  error: ApiError | null;
}

export interface DownloadSteps {
  fetchPdf: () => Promise<Blob>;
  save: (blob: Blob) => void;
  toError: (error: unknown) => Promise<ApiError>;
  onChange: (state: DownloadState) => void;
}

/**
 * One PDF download. `inFlight` is checked and set before anything awaits, so
 * a second call while one runs (a double click, a slow network) returns
 * false without a request (Review Focus 5).
 */
export async function runDownload(
  inFlight: { current: boolean },
  steps: DownloadSteps,
): Promise<boolean> {
  if (inFlight.current) return false;
  inFlight.current = true;
  steps.onChange({ busy: true, error: null });
  let error: ApiError | null = null;
  try {
    steps.save(await steps.fetchPdf());
  } catch (e) {
    error = await steps.toError(e);
  } finally {
    inFlight.current = false;
  }
  steps.onChange({ busy: false, error });
  return true;
}

/**
 * The API code to show for a failed download, or null when only the generic
 * "try again" hint fits (a network error, a 5xx, a code the UI does not know).
 * A `TICKETS_NOT_AVAILABLE` or `BOOKING_NOT_FOUND` keeps its own message.
 */
export function downloadErrorCode(error: ApiError): string | null {
  return errorMessageKey(error.code) === errorMessageKey("INTERNAL_SERVER_ERROR")
    ? null
    : error.code;
}
