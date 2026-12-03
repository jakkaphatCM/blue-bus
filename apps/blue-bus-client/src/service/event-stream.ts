import { apiBaseUrl } from "./api";

/**
 * Opens a Server-Sent Events stream on the API. The second network path next
 * to `api.ts`: EventSource cannot go through axios, so streams must stay
 * public (no Authorization header) and carry no user data.
 */
export function openEventStream(path: string): EventSource {
  return new EventSource(`${apiBaseUrl}${path}`);
}
