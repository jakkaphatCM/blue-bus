import { describe, expect, it } from "vitest";
import { orderHref, orderPayHref } from "./order-urls";

describe("order urls", () => {
  it("orderHref is the order page", () => {
    expect(orderHref("o1")).toBe("/orders/o1");
  });

  it("orderPayHref is the order's pay page", () => {
    expect(orderPayHref("o1")).toBe("/orders/o1/pay");
  });

  it("encodes the id", () => {
    expect(orderHref("o 1/x")).toBe("/orders/o%201%2Fx");
    expect(orderPayHref("o 1/x")).toBe("/orders/o%201%2Fx/pay");
  });
});
