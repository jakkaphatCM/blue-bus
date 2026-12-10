import { describe, expect, it } from "vitest";
import th from "../../messages/th.json";
import { errorMessageKey, fieldErrorMessageKey, loginQueryNotice } from "./error-messages";

describe("errorMessageKey", () => {
  it("translates RATE_LIMITED (SEC-08)", () => {
    expect(errorMessageKey("RATE_LIMITED")).toBe("errors.RATE_LIMITED");
  });

  it("maps a known API code to its errors key", () => {
    expect(errorMessageKey("EMAIL_TAKEN")).toBe("errors.EMAIL_TAKEN");
  });

  it("knows the booking codes", () => {
    expect(errorMessageKey("HOLD_EXPIRED")).toBe("errors.HOLD_EXPIRED");
    expect(errorMessageKey("BOOKING_NOT_FOUND")).toBe("errors.BOOKING_NOT_FOUND");
    expect(errorMessageKey("PENDING_BOOKING_EXISTS")).toBe("errors.PENDING_BOOKING_EXISTS");
    expect(errorMessageKey("ORDER_NOT_FOUND")).toBe("errors.ORDER_NOT_FOUND");
  });

  it("knows the payment codes", () => {
    expect(errorMessageKey("BOOKING_NOT_PAYABLE")).toBe("errors.BOOKING_NOT_PAYABLE");
    expect(errorMessageKey("PAYMENT_IN_PROGRESS")).toBe("errors.PAYMENT_IN_PROGRESS");
    expect(errorMessageKey("INVALID_SIGNATURE")).toBe("errors.INVALID_SIGNATURE");
  });

  it("knows the cancellation codes", () => {
    for (const code of [
      "CANCELLATION_NOT_ALLOWED",
      "CANCELLATION_REQUIRES_REQUEST",
      "CANCELLATION_REQUEST_EXISTS",
      "CANCELLATION_REQUEST_NOT_PENDING",
      "CANCELLATION_REQUEST_NOT_FOUND",
    ]) {
      expect(errorMessageKey(code)).toBe(`errors.${code}`);
    }
  });

  it("maps an unknown code to the generic error", () => {
    expect(errorMessageKey("SOMETHING_NEW")).toBe("errors.INTERNAL_SERVER_ERROR");
  });
});

describe("fieldErrorMessageKey", () => {
  it("maps a known field code to its fieldErrors key", () => {
    expect(fieldErrorMessageKey("TOO_SHORT")).toBe("fieldErrors.TOO_SHORT");
  });

  it("knows the booking field codes", () => {
    for (const code of ["INVALID_NAME", "INVALID_PHONE", "INVALID_ID_NUMBER", "SEATS_MISMATCH"]) {
      expect(fieldErrorMessageKey(code)).toBe(`fieldErrors.${code}`);
    }
  });

  it("knows the return-date code, so the search form shows its own message", () => {
    const key = fieldErrorMessageKey("RETURN_BEFORE_DEPART");
    expect(key).toBe("fieldErrors.RETURN_BEFORE_DEPART");
    expect(th.fieldErrors.RETURN_BEFORE_DEPART).toBe("วันกลับต้องไม่ก่อนวันไป");
  });

  it("translates every field code that has a message", () => {
    for (const code of Object.keys(th.fieldErrors)) {
      expect(fieldErrorMessageKey(code)).toBe(`fieldErrors.${code}`);
    }
  });

  it("maps an unknown field code to INVALID_VALUE", () => {
    expect(fieldErrorMessageKey("weird")).toBe("fieldErrors.INVALID_VALUE");
  });
});

describe("loginQueryNotice", () => {
  it("shows nothing without query flags", () => {
    expect(loginQueryNotice({})).toBeUndefined();
  });

  it("treats denied Google consent as a cancellation", () => {
    expect(loginQueryNotice({ error: "OAuthCallbackError" })).toEqual({
      tone: "warn",
      key: "auth.google.denied",
    });
    expect(loginQueryNotice({ error: "AccessDenied" })).toEqual({
      tone: "warn",
      key: "auth.google.denied",
    });
  });

  it("shows the API message for a Google refusal code", () => {
    expect(loginQueryNotice({ error: "GOOGLE_NOT_ALLOWED_FOR_ROLE" })).toEqual({
      tone: "error",
      key: "errors.GOOGLE_NOT_ALLOWED_FOR_ROLE",
    });
  });

  it("never echoes an unknown error value", () => {
    expect(loginQueryNotice({ error: "<script>alert(1)</script>" })).toEqual({
      tone: "error",
      key: "errors.INTERNAL_SERVER_ERROR",
    });
  });

  it("shows the password-updated notice after a reset", () => {
    expect(loginQueryNotice({ reset: "1" })).toEqual({
      tone: "success",
      key: "auth.reset.success",
    });
  });
});
