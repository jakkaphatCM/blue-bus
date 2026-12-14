import { describe, expect, it } from "vitest";
import { errorMessageKey, fieldErrorMessageKey, loginQueryNotice } from "./error-messages";

describe("errorMessageKey", () => {
  it("translates RATE_LIMITED (SEC-08)", () => {
    expect(errorMessageKey("RATE_LIMITED")).toBe("errors.RATE_LIMITED");
  });

  it("maps a known API code to its errors key", () => {
    expect(errorMessageKey("INVALID_CREDENTIALS")).toBe("errors.INVALID_CREDENTIALS");
  });

  it.each([
    "STAFF_NOT_FOUND",
    "STAFF_INACTIVE",
    "STATION_NOT_FOUND",
    "STATION_NOT_ASSIGNABLE",
    "TRIP_NOT_FOUND",
    "TRIP_NOT_ASSIGNABLE",
  ])("maps the staff assignment code %s to its errors key", (code) => {
    expect(errorMessageKey(code)).toBe(`errors.${code}`);
  });

  it("maps EMAIL_TAKEN (staff create)", () => {
    expect(errorMessageKey("EMAIL_TAKEN")).toBe("errors.EMAIL_TAKEN");
  });

  it.each([
    "STATION_NAME_TAKEN",
    "STATION_NOT_DEACTIVATABLE",
    "STATION_NOT_DELETABLE",
    "ROUTE_EXISTS",
    "ROUTE_STATION_INACTIVE",
    "ROUTE_NOT_DEACTIVATABLE",
    "ROUTE_NOT_DELETABLE",
    "ROUTE_STATIONS_LOCKED",
    "BUS_PLATE_TAKEN",
    "BUS_LAYOUT_LOCKED",
    "BUS_NOT_DELETABLE",
  ])("maps the catalogue code %s to its errors key", (code) => {
    expect(errorMessageKey(code)).toBe(`errors.${code}`);
  });

  it("maps an unknown code to the generic error", () => {
    expect(errorMessageKey("SOMETHING_NEW")).toBe("errors.INTERNAL_SERVER_ERROR");
  });
});

describe("fieldErrorMessageKey", () => {
  it("maps a known field code to its fieldErrors key", () => {
    expect(fieldErrorMessageKey("TOO_SHORT")).toBe("fieldErrors.TOO_SHORT");
  });

  it.each(["NAME_TAKEN", "ROUTE_EXISTS", "STATION_INACTIVE", "SAME_AS_ORIGIN", "PLATE_TAKEN"])(
    "maps the catalogue field code %s to its fieldErrors key",
    (code) => {
      expect(fieldErrorMessageKey(code)).toBe(`fieldErrors.${code}`);
    },
  );

  it("maps an unknown field code to INVALID_VALUE", () => {
    expect(fieldErrorMessageKey("weird")).toBe("fieldErrors.INVALID_VALUE");
  });
});

describe("loginQueryNotice", () => {
  it("shows nothing without query flags", () => {
    expect(loginQueryNotice({})).toBeUndefined();
  });

  it("shows the session-expired notice when the refresh token was refused", () => {
    expect(loginQueryNotice({ error: "REFRESH_TOKEN_INVALID" })).toEqual({
      tone: "warn",
      key: "auth.login.sessionExpired",
    });
  });

  it("shows the API message for a refused sign-in", () => {
    expect(loginQueryNotice({ error: "ACCOUNT_DISABLED" })).toEqual({
      tone: "error",
      key: "errors.ACCOUNT_DISABLED",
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
