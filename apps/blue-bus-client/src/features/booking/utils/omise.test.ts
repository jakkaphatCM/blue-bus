// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { OmiseCardJs, OmiseCardSettings } from "./omise";

const SETTINGS: OmiseCardSettings = {
  publicKey: "pkey_test_1",
  locale: "th",
  frameLabel: "Blue Bus",
  submitLabel: "ชำระเงิน",
};

function stubCard(): OmiseCardJs {
  return { configure: vi.fn(), open: vi.fn() };
}

async function load() {
  vi.resetModules();
  return import("./omise");
}

function omiseScripts(): HTMLScriptElement[] {
  return [...document.querySelectorAll<HTMLScriptElement>("script")].filter(
    (s) => s.src === "https://cdn.omise.co/omise.js",
  );
}

beforeEach(() => {
  delete window.OmiseCard;
  for (const s of omiseScripts()) s.remove();
});
afterEach(() => {
  delete window.OmiseCard;
});

describe("loadOmiseCard", () => {
  it("injects the script once, then configures the card form for a card payment in THB", async () => {
    const { loadOmiseCard } = await load();
    const first = loadOmiseCard(SETTINGS);
    const second = loadOmiseCard(SETTINGS);
    const scripts = omiseScripts();
    expect(scripts).toHaveLength(1);
    const card = stubCard();
    window.OmiseCard = card;
    scripts[0]?.dispatchEvent(new Event("load"));
    await expect(first).resolves.toBe(card);
    await expect(second).resolves.toBe(card);
    expect(card.configure).toHaveBeenCalledTimes(1);
    expect(card.configure).toHaveBeenCalledWith({
      publicKey: "pkey_test_1",
      currency: "THB",
      locale: "th",
      frameLabel: "Blue Bus",
      submitLabel: "ชำระเงิน",
      defaultPaymentMethod: "credit_card",
    });
  });

  it("uses an OmiseCard already on the page without a second script", async () => {
    const { loadOmiseCard } = await load();
    const card = stubCard();
    window.OmiseCard = card;
    await expect(loadOmiseCard(SETTINGS)).resolves.toBe(card);
    expect(omiseScripts()).toHaveLength(0);
  });

  it("configures again only when the key or the language changes", async () => {
    const { loadOmiseCard } = await load();
    const card = stubCard();
    window.OmiseCard = card;
    await loadOmiseCard(SETTINGS);
    await loadOmiseCard(SETTINGS);
    expect(card.configure).toHaveBeenCalledTimes(1);
    await loadOmiseCard({ ...SETTINGS, locale: "en", submitLabel: "Pay" });
    expect(card.configure).toHaveBeenCalledTimes(2);
    expect(card.configure).toHaveBeenLastCalledWith(
      expect.objectContaining({ locale: "en", submitLabel: "Pay" }),
    );
  });

  it("rejects when the script fails, and tries again on the next call", async () => {
    const { loadOmiseCard } = await load();
    const failed = loadOmiseCard(SETTINGS);
    omiseScripts()[0]?.dispatchEvent(new Event("error"));
    await expect(failed).rejects.toThrow();
    expect(omiseScripts()).toHaveLength(0);
    void loadOmiseCard(SETTINGS).catch(() => undefined);
    expect(omiseScripts()).toHaveLength(1);
  });

  it("rejects when the script loads without OmiseCard", async () => {
    const { loadOmiseCard } = await load();
    const loaded = loadOmiseCard(SETTINGS);
    omiseScripts()[0]?.dispatchEvent(new Event("load"));
    await expect(loaded).rejects.toThrow();
  });
});

describe("toSatang", () => {
  it("turns the API's baht string into whole satang without floats", async () => {
    const { toSatang } = await load();
    expect(toSatang("1300.00")).toBe(130000);
    expect(toSatang("650.5")).toBe(65050);
    expect(toSatang("0.29")).toBe(29);
    expect(toSatang("1234567.89")).toBe(123456789);
    expect(toSatang("12")).toBe(1200);
  });

  it("refuses anything that is not a plain amount", async () => {
    const { toSatang } = await load();
    for (const bad of ["", "-1.00", "1.234", "1,300.00", "abc", "1e3"]) {
      expect(() => toSatang(bad), bad).toThrow();
    }
  });
});

describe("isCardToken", () => {
  it("accepts only a card token nonce", async () => {
    const { isCardToken } = await load();
    expect(isCardToken("tokn_test_5x")).toBe(true);
    expect(isCardToken("src_test_5x")).toBe(false);
    expect(isCardToken("")).toBe(false);
  });
});

describe("isTestPublicKey", () => {
  it("accepts only a test key", async () => {
    const { isTestPublicKey } = await load();
    expect(isTestPublicKey("pkey_test_5abc")).toBe(true);
    expect(isTestPublicKey("pkey_5abc")).toBe(false);
    expect(isTestPublicKey("")).toBe(false);
    expect(isTestPublicKey(undefined)).toBe(false);
  });
});
