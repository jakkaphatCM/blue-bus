/**
 * Where the booking feature keeps the checkout draft in sessionStorage. It
 * lives here, not in the feature, because sign-out must clear it too: the
 * draft carries full identity numbers and must not outlive the session.
 */
export const CHECKOUT_DRAFT_KEY = "bluebus.checkout-draft";

/** Removes the checkout draft; call before every sign-out. */
export function clearCheckoutDraft(): void {
  try {
    sessionStorage.removeItem(CHECKOUT_DRAFT_KEY);
  } catch {
    // Storage blocked (or no window): there is nothing to clear.
  }
}
