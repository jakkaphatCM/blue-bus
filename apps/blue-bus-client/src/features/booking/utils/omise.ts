// Omise.js (test mode only, design D3): the card is tokenized in the browser
// and only the one-time token goes to our API. This module is the only place
// that loads or calls Omise.js; card data never goes through axios.

export const OMISE_JS_URL = "https://cdn.omise.co/omise.js";

/** Card fields as the card form outputs them. */
export interface CardInput {
  name: string;
  /** Digits only. */
  number: string;
  expirationMonth: number;
  /** Four digits. */
  expirationYear: number;
  securityCode: string;
}

/** The fields `Omise.createToken("card", …)` takes. */
export interface OmiseCard {
  name: string;
  number: string;
  expiration_month: number;
  expiration_year: number;
  security_code: string;
}

/** What Omise.js answers: a token on 200, an error object otherwise. */
export interface OmiseTokenResponse {
  object?: string;
  id?: string;
  code?: string;
  message?: string;
}

/** The part of the global `Omise` this app uses. */
export interface OmiseJs {
  setPublicKey: (key: string) => void;
  createToken: (
    type: "card",
    card: OmiseCard,
    callback: (status: number, response: OmiseTokenResponse) => void,
  ) => void;
}

/** Why tokenizing failed: Omise's `response.code` (`unknown` when it names none). */
export class CardTokenError extends Error {
  readonly code: string;
  constructor(code: string) {
    super(`Omise card token refused: ${code}`);
    this.name = "CardTokenError";
    this.code = code;
  }
}

declare global {
  interface Window {
    Omise?: OmiseJs;
  }
}

/** Only a test key turns the card form on; going live means removing this check on purpose. */
export function isTestPublicKey(key: string | undefined): key is string {
  return key?.startsWith("pkey_test_") === true;
}

let loading: Promise<OmiseJs> | null = null;

function injectScript(): Promise<OmiseJs> {
  return new Promise((resolve, reject) => {
    const script = document.createElement("script");
    script.src = OMISE_JS_URL;
    script.async = true;
    script.addEventListener("load", () => {
      if (window.Omise) resolve(window.Omise);
      else reject(new Error("Omise.js loaded without defining Omise"));
    });
    script.addEventListener("error", () => {
      // Let the next call try again with a fresh tag.
      script.remove();
      reject(new Error("Omise.js failed to load"));
    });
    document.head.appendChild(script);
  });
}

/** Loads Omise.js once (one script tag for the page) and sets the public key. */
export async function loadOmise(publicKey: string): Promise<OmiseJs> {
  let omise = window.Omise;
  if (!omise) {
    loading ??= injectScript().catch((err: unknown) => {
      loading = null;
      throw err;
    });
    omise = await loading;
  }
  omise.setPublicKey(publicKey);
  return omise;
}

/** Tokenizes the card; rejects with a `CardTokenError`. */
export function createCardToken(omise: OmiseJs, card: CardInput): Promise<string> {
  return new Promise((resolve, reject) => {
    omise.createToken(
      "card",
      {
        name: card.name,
        number: card.number,
        expiration_month: card.expirationMonth,
        expiration_year: card.expirationYear,
        security_code: card.securityCode,
      },
      (status, response) => {
        if (status === 200 && response.id) {
          resolve(response.id);
          return;
        }
        reject(new CardTokenError(response.code ?? "unknown"));
      },
    );
  });
}
