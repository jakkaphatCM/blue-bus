import { describe, expect, it } from "vitest";
import {
  parseApiError,
  paymentInProgressFrom,
  pendingOrderFrom,
  unavailableSeatsByLeg,
  unavailableSeatsFrom,
  type ApiError,
} from "@/lib/api-error";

// Shaped like an AxiosError: axios' own guard checks `isAxiosError === true`.
function axiosError(response?: { status: number; data: unknown }) {
  return { isAxiosError: true, name: "AxiosError", message: "Request failed", response };
}

const FALLBACK = { status: 0, code: "INTERNAL_SERVER_ERROR", fields: [] };

describe("parseApiError", () => {
  it("parses code and fields from the API envelope", () => {
    const error = axiosError({
      status: 422,
      data: {
        apiVersion: "1.0.0",
        error: {
          code: "VALIDATION_FAILED",
          message: "validation failed",
          fields: [
            { field: "password", code: "TOO_SHORT", params: { min: 8 } },
            { field: "email", code: "INVALID_EMAIL" },
          ],
        },
      },
    });

    expect(parseApiError(error)).toEqual({
      status: 422,
      code: "VALIDATION_FAILED",
      fields: [
        { field: "password", code: "TOO_SHORT", params: { min: 8 } },
        { field: "email", code: "INVALID_EMAIL" },
      ],
    });
  });

  it("returns an empty field list when the envelope has no fields", () => {
    const error = axiosError({
      status: 401,
      data: { apiVersion: "1.0.0", error: { code: "INVALID_CREDENTIALS" } },
    });

    expect(parseApiError(error)).toEqual({ status: 401, code: "INVALID_CREDENTIALS", fields: [] });
  });

  it("drops malformed field entries", () => {
    const error = axiosError({
      status: 422,
      data: {
        error: {
          code: "VALIDATION_FAILED",
          fields: [{ field: "name" }, "oops", { field: "name", code: "REQUIRED", params: "x" }],
        },
      },
    });

    expect(parseApiError(error).fields).toEqual([{ field: "name", code: "REQUIRED" }]);
  });

  it("falls back to INTERNAL_SERVER_ERROR for a network error", () => {
    expect(parseApiError(axiosError())).toEqual(FALLBACK);
  });

  it("falls back to INTERNAL_SERVER_ERROR when the response has no error envelope", () => {
    expect(parseApiError(axiosError({ status: 502, data: "<html>Bad Gateway</html>" }))).toEqual(
      FALLBACK,
    );
  });

  it("falls back to INTERNAL_SERVER_ERROR for a non-axios error", () => {
    expect(parseApiError(new Error("boom"))).toEqual(FALLBACK);
    expect(parseApiError(undefined)).toEqual(FALLBACK);
  });
});

describe("unavailableSeatsFrom", () => {
  it("collects unavailable seat numbers across legs", () => {
    const error: ApiError = {
      status: 409,
      code: "SEATS_UNAVAILABLE",
      fields: [
        {
          field: "legs[0].seatNos",
          code: "SEAT_UNAVAILABLE",
          params: { tripId: "T1", seatNos: ["6A", "6B"] },
        },
        {
          field: "legs[1].seatNos",
          code: "SEAT_UNAVAILABLE",
          params: { tripId: "T2", seatNos: ["6B", 7, "3C"] },
        },
        { field: "legs[1].seatNos", code: "SEAT_UNAVAILABLE" },
      ],
    };
    expect(unavailableSeatsFrom(error)).toEqual(["6A", "6B", "3C"]);
  });

  it("returns nothing for other error codes", () => {
    const error: ApiError = {
      status: 422,
      code: "VALIDATION_FAILED",
      fields: [{ field: "legs[0].seatNos", code: "SEAT_NOT_FOUND", params: { seatNos: ["99Z"] } }],
    };
    expect(unavailableSeatsFrom(error)).toEqual([]);
  });
});

describe("unavailableSeatsByLeg", () => {
  it("reads each leg's seats, sorted by leg", () => {
    const error: ApiError = {
      status: 409,
      code: "SEATS_UNAVAILABLE",
      fields: [
        { field: "legs[1].seatNos", code: "SEAT_UNAVAILABLE", params: { seatNos: ["2B"] } },
        { field: "legs[0].seatNos", code: "SEAT_UNAVAILABLE", params: { seatNos: ["2C"] } },
      ],
    };
    expect(unavailableSeatsByLeg(error)).toEqual([
      { legIndex: 0, seatNos: ["2C"] },
      { legIndex: 1, seatNos: ["2B"] },
    ]);
  });

  it("returns nothing for other error codes", () => {
    const error: ApiError = {
      status: 422,
      code: "VALIDATION_FAILED",
      fields: [{ field: "legs[0].seatNos", code: "SEAT_NOT_FOUND", params: { seatNos: ["99Z"] } }],
    };
    expect(unavailableSeatsByLeg(error)).toEqual([]);
  });
});

describe("pendingOrderFrom", () => {
  function pending(params?: Record<string, unknown>): ApiError {
    return {
      status: 409,
      code: "PENDING_BOOKING_EXISTS",
      fields: [
        params
          ? { field: "replaceOrderId", code: "PENDING_BOOKING_EXISTS", params }
          : { field: "replaceOrderId", code: "PENDING_BOOKING_EXISTS" },
      ],
    };
  }

  it("returns the blocking order's id and its bookings' references", () => {
    expect(pendingOrderFrom(pending({ orderId: "o1", references: ["AAAAAA", "BBBBBB"] }))).toEqual({
      orderId: "o1",
      references: ["AAAAAA", "BBBBBB"],
    });
  });

  it("returns null when the params are missing or malformed", () => {
    expect(pendingOrderFrom(pending())).toBeNull();
    expect(pendingOrderFrom(pending({ orderId: "o1" }))).toBeNull();
    expect(pendingOrderFrom(pending({ orderId: 7, references: ["AAAAAA"] }))).toBeNull();
    expect(pendingOrderFrom(pending({ orderId: "", references: ["AAAAAA"] }))).toBeNull();
    expect(pendingOrderFrom(pending({ orderId: "o1", references: [] }))).toBeNull();
    expect(pendingOrderFrom(pending({ orderId: "o1", references: "AAAAAA" }))).toBeNull();
    expect(pendingOrderFrom(pending({ orderId: "o1", references: ["AAAAAA", 7] }))).toBeNull();
    expect(pendingOrderFrom(pending({ orderId: "o1", references: ["AAAAAA", ""] }))).toBeNull();
    expect(
      pendingOrderFrom({ status: 409, code: "PENDING_BOOKING_EXISTS", fields: [] }),
    ).toBeNull();
  });

  it("returns null for any other error code", () => {
    const error: ApiError = {
      status: 409,
      code: "SEATS_UNAVAILABLE",
      fields: [
        { field: "replaceOrderId", code: "X", params: { orderId: "o1", references: ["R"] } },
      ],
    };
    expect(pendingOrderFrom(error)).toBeNull();
  });
});

describe("paymentInProgressFrom", () => {
  function inProgress(params?: Record<string, unknown>): ApiError {
    return {
      status: 409,
      code: "PAYMENT_IN_PROGRESS",
      fields: [
        params
          ? { field: "replaceOrderId", code: "PAYMENT_IN_PROGRESS", params }
          : { field: "replaceOrderId", code: "PAYMENT_IN_PROGRESS" },
      ],
    };
  }

  it("returns the order whose payment is in flight", () => {
    expect(
      paymentInProgressFrom(inProgress({ orderId: "o1", references: ["AAAAAA", "BBBBBB"] })),
    ).toEqual({ orderId: "o1", references: ["AAAAAA", "BBBBBB"] });
  });

  it("returns null for the /payments answer (no fields) and malformed params", () => {
    expect(
      paymentInProgressFrom({ status: 409, code: "PAYMENT_IN_PROGRESS", fields: [] }),
    ).toBeNull();
    expect(paymentInProgressFrom(inProgress({ orderId: "o1" }))).toBeNull();
    expect(paymentInProgressFrom(inProgress({ orderId: 7, references: ["R"] }))).toBeNull();
  });

  it("returns null for any other error code", () => {
    expect(
      paymentInProgressFrom({
        status: 409,
        code: "PENDING_BOOKING_EXISTS",
        fields: [{ field: "x", code: "x", params: { orderId: "o1", references: ["R"] } }],
      }),
    ).toBeNull();
  });
});
