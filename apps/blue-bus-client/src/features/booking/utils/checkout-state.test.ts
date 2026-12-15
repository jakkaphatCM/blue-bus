import { describe, expect, it } from "vitest";
import {
  checkoutView,
  isProfileSettled,
  countFieldErrors,
  focusAfterStepChange,
  formFieldPath,
  idLast4,
  initialCheckoutValues,
  passengerPath,
  reviewPassengers,
  type CheckoutViewInput,
} from "./checkout-state";
import { holdFixture, valuesFixture } from "./test-fixtures";

const base: CheckoutViewInput = {
  ready: true,
  holdLoaded: true,
  profileSettled: true,
  holdFailed: false,
  orderLoaded: true,
  hasHold: true,
  holdTone: "active",
  pendingOrderId: null,
};

describe("checkoutView", () => {
  it("waits for the session and the hold", () => {
    expect(checkoutView({ ...base, ready: false }).kind).toBe("loading");
    expect(checkoutView({ ...base, holdLoaded: false }).kind).toBe("loading");
  });

  it("shows an error when the hold could not be loaded", () => {
    expect(checkoutView({ ...base, holdLoaded: false, holdFailed: true }).kind).toBe("error");
  });

  it("waits for the clock before judging a hold", () => {
    expect(checkoutView({ ...base, holdTone: null }).kind).toBe("loading");
  });

  it("waits for the profile before the form, but not before other views", () => {
    expect(checkoutView({ ...base, profileSettled: false }).kind).toBe("loading");
    expect(
      checkoutView({ ...base, profileSettled: false, hasHold: false, pendingOrderId: "o1" }).kind,
    ).toBe("redirect");
  });

  it("shows the form for a live hold, also in its last minute", () => {
    expect(checkoutView(base).kind).toBe("form");
    expect(checkoutView({ ...base, holdTone: "lastMinute" }).kind).toBe("form");
  });

  it("keeps the form for a live hold even when an order is pending", () => {
    expect(checkoutView({ ...base, pendingOrderId: "o1" }).kind).toBe("form");
  });

  it("redirects to a pending order when there is no live hold", () => {
    expect(checkoutView({ ...base, hasHold: false, pendingOrderId: "o1" })).toEqual({
      kind: "redirect",
      orderId: "o1",
    });
    expect(checkoutView({ ...base, holdTone: "expired", pendingOrderId: "o1" })).toEqual({
      kind: "redirect",
      orderId: "o1",
    });
  });

  it("waits for the current order before showing the expired state", () => {
    expect(checkoutView({ ...base, hasHold: false, orderLoaded: false }).kind).toBe("loading");
  });

  it("shows the expired state when the hold ran out or is gone", () => {
    expect(checkoutView({ ...base, holdTone: "expired" }).kind).toBe("expired");
    expect(checkoutView({ ...base, hasHold: false, holdTone: null }).kind).toBe("expired");
  });
});

describe("initialCheckoutValues", () => {
  it("starts empty with the account email and one passenger per seat", () => {
    expect(initialCheckoutValues(null, 2, "me@example.com", "")).toEqual({
      passengers: [
        { fullName: "", idType: "national_id", idNumber: "" },
        { fullName: "", idType: "national_id", idNumber: "" },
      ],
      contact: { phone: "", email: "me@example.com" },
    });
  });

  it("fills the contact phone from the profile", () => {
    expect(initialCheckoutValues(null, 1, "a@b.c", "0812345678").contact.phone).toBe("0812345678");
  });

  it("lets the draft phone win over the profile phone", () => {
    const values = valuesFixture();
    expect(initialCheckoutValues(values, 1, "a@b.c", "0899999999").contact.phone).toBe(
      values.contact.phone,
    );
  });

  it("restores the draft fitted to the seat count", () => {
    const values = valuesFixture();
    const restored = initialCheckoutValues(values, 1, "other@example.com", "");
    expect(restored.passengers).toEqual([values.passengers[0]]);
    expect(restored.contact).toEqual(values.contact);
  });
});

describe("formFieldPath", () => {
  it("maps API passenger and contact fields to form paths", () => {
    expect(formFieldPath("passengers[1].fullName")).toBe("passengers.1.fullName");
    expect(formFieldPath("passengers[0].idNumber")).toBe("passengers.0.idNumber");
    expect(formFieldPath("passengers[0].idType")).toBe("passengers.0.idType");
    expect(formFieldPath("contact.phone")).toBe("contact.phone");
    expect(formFieldPath("contact.email")).toBe("contact.email");
  });

  it("has no form path for whole-list or unknown fields", () => {
    expect(formFieldPath("passengers")).toBeNull();
    expect(formFieldPath("holdId")).toBeNull();
    expect(formFieldPath("passengers[0].seats")).toBeNull();
  });
});

describe("countFieldErrors", () => {
  it("counts every field error, nested in lists, and skips the root error", () => {
    const errors = {
      root: { type: "server", message: "X" },
      passengers: [
        { fullName: { type: "custom", message: "REQUIRED" } },
        undefined,
        { fullName: { type: "custom", message: "INVALID_NAME" }, idNumber: { type: "custom" } },
      ],
      contact: { phone: { type: "custom", message: "INVALID_PHONE" } },
    };
    expect(countFieldErrors(errors)).toBe(4);
  });

  it("is zero without errors", () => {
    expect(countFieldErrors({})).toBe(0);
  });
});

describe("idLast4", () => {
  it("masks the normalized number", () => {
    expect(idLast4("national_id", "1-1037-01234-52-1")).toBe("4521");
    expect(idLast4("passport", "aa 1234567")).toBe("4567");
  });
});

describe("reviewPassengers", () => {
  it("pairs passenger i with seat i of each leg and masks the number", () => {
    expect(reviewPassengers(holdFixture("T1", ["6A", "6B"]), valuesFixture())).toEqual([
      { fullName: "Somchai Jaidee", idType: "national_id", last4: "4521", seatNos: ["6A"] },
      { fullName: "John O'Neil", idType: "passport", last4: "4567", seatNos: ["6B"] },
    ]);
  });
});

describe("passengerPath", () => {
  it("builds the form path of a passenger field", () => {
    expect(passengerPath(2, "idNumber")).toBe("passengers.2.idNumber");
  });
});

describe("focusAfterStepChange", () => {
  it("focuses the first refused field when returning to step 1", () => {
    expect(focusAfterStepChange(1, "passengers.0.idNumber")).toEqual({
      kind: "field",
      path: "passengers.0.idNumber",
    });
  });

  it("focuses the heading otherwise", () => {
    expect(focusAfterStepChange(1, null)).toEqual({ kind: "heading" });
    expect(focusAfterStepChange(2, "contact.phone")).toEqual({ kind: "heading" });
  });
});

describe("isProfileSettled", () => {
  it("is settled once the profile answered", () => {
    expect(isProfileSettled({ data: { phone: null }, isError: false })).toBe(true);
  });
  it("is settled when the request failed", () => {
    expect(isProfileSettled({ data: undefined, isError: true })).toBe(true);
  });
  it("is not settled while pending", () => {
    expect(isProfileSettled({ data: undefined, isError: false })).toBe(false);
  });
});
