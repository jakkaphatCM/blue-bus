import { afterEach, describe, expect, it } from "vitest";
import { CHECKOUT_DRAFT_KEY, clearCheckoutDraft } from "./checkout-draft-key";

afterEach(() => {
  Reflect.deleteProperty(globalThis, "sessionStorage");
});

describe("clearCheckoutDraft", () => {
  it("removes only the checkout draft", () => {
    const store = new Map([
      [CHECKOUT_DRAFT_KEY, "{}"],
      ["other", "kept"],
    ]);
    Object.defineProperty(globalThis, "sessionStorage", {
      value: { removeItem: (k: string) => void store.delete(k) },
      configurable: true,
    });
    clearCheckoutDraft();
    expect(store.has(CHECKOUT_DRAFT_KEY)).toBe(false);
    expect(store.get("other")).toBe("kept");
  });

  it("does not throw when storage is unavailable", () => {
    Object.defineProperty(globalThis, "sessionStorage", {
      get() {
        throw new Error("blocked");
      },
      configurable: true,
    });
    expect(() => {
      clearCheckoutDraft();
    }).not.toThrow();
  });
});
