import { describe, expect, it } from "vitest";
import { focusFellOut } from "./focus-fallback";

const body = { isConnected: true };
const node = (isConnected: boolean) => ({ isConnected });

describe("focusFellOut", () => {
  it("is true when the last focused control is gone and focus sits on <body>", () => {
    expect(focusFellOut(node(false), body, body)).toBe(true);
  });

  it("is true when the last focused control is gone and nothing has focus", () => {
    expect(focusFellOut(node(false), null, body)).toBe(true);
  });

  it("is false while the control is still in the page", () => {
    expect(focusFellOut(node(true), body, body)).toBe(false);
  });

  it("is false when focus already moved somewhere else", () => {
    expect(focusFellOut(node(false), node(true), body)).toBe(false);
  });

  it("is false when nothing in the card had focus", () => {
    expect(focusFellOut(null, body, body)).toBe(false);
  });
});
