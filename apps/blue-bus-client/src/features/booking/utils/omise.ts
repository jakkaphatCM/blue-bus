// Omise.js (test mode only): the pay button opens Omise's pre-built card form
// (OmiseCard). The card fields live in Omise's iframe, so card data never
// touches this app's code; only the one-time token comes back and goes to our
// API. This module is the only place that loads or calls Omise.js.

export const OMISE_JS_URL = "https://cdn.omise.co/omise.js";

/** The card form's settings that depend on the page (`OmiseCard.configure`). */
export interface OmiseCardSettings {
  publicKey: string;
  locale: "th" | "en";
  /** Shop name at the top of the form. */
  frameLabel: string;
  /** The form's submit button. */
  submitLabel: string;
}

/** `OmiseCard.open` options this app uses. */
export interface OmiseCardOpenOptions {
  /** Satang. */
  amount: number;
  currency: "THB";
  defaultPaymentMethod: "credit_card";
  /** A card token (`tokn_…`) or a source id. */
  onCreateTokenSuccess: (nonce: string) => void;
  onFormClosed: () => void;
}

/** The part of the global `OmiseCard` this app uses. */
export interface OmiseCardJs {
  configure: (
    config: OmiseCardSettings & { currency: "THB"; defaultPaymentMethod: "credit_card" },
  ) => void;
  open: (options: OmiseCardOpenOptions) => void;
}

declare global {
  interface Window {
    OmiseCard?: OmiseCardJs;
  }
}

/** Only a test key turns card payment on; going live means removing this check on purpose. */
export function isTestPublicKey(key: string | undefined): key is string {
  return key?.startsWith("pkey_test_") === true;
}

/** Whether OmiseCard's nonce is a card token (anything else is a source). */
export function isCardToken(nonce: string): boolean {
  return nonce.startsWith("tokn_");
}

const AMOUNT = /^(\d+)(?:\.(\d{1,2}))?$/u;

/** The API's baht string (`"1300.00"`) as whole satang, without floating point. */
export function toSatang(amount: string): number {
  const m = AMOUNT.exec(amount);
  if (!m) throw new Error(`not a baht amount: ${amount}`);
  const satang = Number(m[1]) * 100 + Number((m[2] ?? "").padEnd(2, "0"));
  if (!Number.isSafeInteger(satang)) throw new Error(`amount too large: ${amount}`);
  return satang;
}

let loading: Promise<OmiseCardJs> | null = null;
// The OmiseCard last configured, and with what: configure once per settings.
let configured: { card: OmiseCardJs; key: string } | null = null;

function injectScript(): Promise<OmiseCardJs> {
  return new Promise((resolve, reject) => {
    const script = document.createElement("script");
    script.src = OMISE_JS_URL;
    script.async = true;
    script.addEventListener("load", () => {
      if (window.OmiseCard) resolve(window.OmiseCard);
      else reject(new Error("Omise.js loaded without defining OmiseCard"));
    });
    script.addEventListener("error", () => {
      // Let the next call try again with a fresh tag.
      script.remove();
      reject(new Error("Omise.js failed to load"));
    });
    document.head.appendChild(script);
  });
}

/** Loads Omise.js once (one script tag for the page). */
export async function loadOmiseScript(): Promise<OmiseCardJs> {
  const ready = window.OmiseCard;
  if (ready) return ready;
  loading ??= injectScript().catch((err: unknown) => {
    loading = null;
    throw err;
  });
  return loading;
}

/** Loads Omise.js and configures OmiseCard for card payments in THB (again only when a setting changed). */
export async function loadOmiseCard(settings: OmiseCardSettings): Promise<OmiseCardJs> {
  const card = await loadOmiseScript();
  const key = JSON.stringify(settings);
  if (configured?.card !== card || configured.key !== key) {
    card.configure({ ...settings, currency: "THB", defaultPaymentMethod: "credit_card" });
    configured = { card, key };
  }
  return card;
}
