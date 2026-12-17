// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { CardInput, OmiseJs, OmiseTokenResponse } from "./omise";

const CARD: CardInput = {
  name: "SOMCHAI JAIDEE",
  number: "4242424242424242",
  expirationMonth: 12,
  expirationYear: 2030,
  securityCode: "123",
};

function stubOmise(status: number, response: OmiseTokenResponse): OmiseJs {
  return {
    setPublicKey: vi.fn(),
    createToken: vi.fn<OmiseJs["createToken"]>((_type, _card, cb) => {
      cb(status, response);
    }),
  };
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
  delete window.Omise;
  for (const s of omiseScripts()) s.remove();
});
afterEach(() => {
  delete window.Omise;
});

describe("createCardToken", () => {
  it("resolves the token id on 200 and sends the card fields Omise expects", async () => {
    const { createCardToken } = await load();
    const omise = stubOmise(200, { object: "token", id: "tokn_test_x" });
    await expect(createCardToken(omise, CARD)).resolves.toBe("tokn_test_x");
    expect(omise.createToken).toHaveBeenCalledWith(
      "card",
      {
        name: "SOMCHAI JAIDEE",
        number: "4242424242424242",
        expiration_month: 12,
        expiration_year: 2030,
        security_code: "123",
      },
      expect.any(Function),
    );
  });

  it("rejects with the response code otherwise", async () => {
    const { createCardToken } = await load();
    const omise = stubOmise(400, { object: "error", code: "invalid_card", message: "x" });
    await expect(createCardToken(omise, CARD)).rejects.toMatchObject({ code: "invalid_card" });
  });

  it("rejects with an unknown code when the response names none", async () => {
    const { createCardToken } = await load();
    const omise = stubOmise(500, { object: "error" });
    await expect(createCardToken(omise, CARD)).rejects.toMatchObject({ code: "unknown" });
  });
});

describe("loadOmise", () => {
  it("injects the script once, then sets the public key", async () => {
    const { loadOmise } = await load();
    const first = loadOmise("pkey_test_1");
    const second = loadOmise("pkey_test_1");
    const scripts = omiseScripts();
    expect(scripts).toHaveLength(1);
    const omise = stubOmise(200, { object: "token", id: "t" });
    window.Omise = omise;
    scripts[0]?.dispatchEvent(new Event("load"));
    await expect(first).resolves.toBe(omise);
    await expect(second).resolves.toBe(omise);
    expect(omise.setPublicKey).toHaveBeenCalledWith("pkey_test_1");
  });

  it("uses an Omise already on the page without a second script", async () => {
    const { loadOmise } = await load();
    const omise = stubOmise(200, { object: "token", id: "t" });
    window.Omise = omise;
    await expect(loadOmise("pkey_test_2")).resolves.toBe(omise);
    expect(omiseScripts()).toHaveLength(0);
    expect(omise.setPublicKey).toHaveBeenCalledWith("pkey_test_2");
  });

  it("rejects when the script fails, and tries again on the next call", async () => {
    const { loadOmise } = await load();
    const failed = loadOmise("pkey_test_1");
    omiseScripts()[0]?.dispatchEvent(new Event("error"));
    await expect(failed).rejects.toThrow();
    expect(omiseScripts()).toHaveLength(0);
    void loadOmise("pkey_test_1").catch(() => undefined);
    expect(omiseScripts()).toHaveLength(1);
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
