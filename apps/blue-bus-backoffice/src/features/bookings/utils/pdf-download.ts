/** The saved file's name: `bluebus-<reference>.pdf`, as in the client. */
export function pdfFilename(reference: string): string {
  return `bluebus-${reference}.pdf`;
}

/**
 * Runs `task` unless one is already in flight. The ref is set before the first
 * await, so a double click sends one request. Resolves true when it ran.
 */
export async function runOnce(
  inFlight: { current: boolean },
  task: () => Promise<void>,
): Promise<boolean> {
  if (inFlight.current) return false;
  inFlight.current = true;
  try {
    await task();
    return true;
  } finally {
    inFlight.current = false;
  }
}
