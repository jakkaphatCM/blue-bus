import { describe, expect, it } from "vitest";
import type { ApiError } from "@/lib/api-error";
import { createStaffSchema, createStaffSubmitErrors } from "./create-staff";

const apiError = (over: Partial<ApiError>): ApiError => ({
  status: 400,
  code: "VALIDATION_FAILED",
  fields: [],
  ...over,
});

describe("createStaffSubmitErrors", () => {
  it("puts EMAIL_TAKEN under the email field", () => {
    expect(createStaffSubmitErrors(apiError({ status: 409, code: "EMAIL_TAKEN" }))).toEqual({
      fields: { email: "EMAIL_TAKEN" },
      rootCode: null,
    });
  });

  it("maps every API field onto its form field, the preset included", () => {
    const result = createStaffSubmitErrors(
      apiError({
        fields: [
          { field: "name", code: "REQUIRED" },
          { field: "email", code: "INVALID_EMAIL" },
          { field: "password", code: "TOO_SHORT" },
          { field: "preset", code: "INVALID_VALUE" },
        ],
      }),
    );
    expect(result).toEqual({
      fields: {
        name: "REQUIRED",
        email: "INVALID_EMAIL",
        password: "TOO_SHORT",
        preset: "INVALID_VALUE",
      },
      rootCode: null,
    });
  });

  it("falls back to the top-level code for a field the form does not show", () => {
    const result = createStaffSubmitErrors(
      apiError({ fields: [{ field: "role", code: "INVALID_VALUE" }] }),
    );
    expect(result.rootCode).toBe("VALIDATION_FAILED");
  });

  it("keeps a plain failure as the top-level code", () => {
    expect(
      createStaffSubmitErrors(apiError({ status: 500, code: "INTERNAL_SERVER_ERROR" })),
    ).toEqual({ fields: {}, rootCode: "INTERNAL_SERVER_ERROR" });
  });
});

describe("createStaffSchema", () => {
  const valid = {
    name: "Preecha",
    email: "Preecha@BlueBus.local ",
    preset: "checker",
    password: "Kp7-mq4z-Tw9x",
  };

  it("accepts a valid form and normalises the email", () => {
    const parsed = createStaffSchema.safeParse(valid);
    expect(parsed.success).toBe(true);
    expect(parsed.data?.email).toBe("preecha@bluebus.local");
  });

  it("rejects an empty name, a long name, a bad email, a short or long password", () => {
    const issue = (over: object) => {
      const r = createStaffSchema.safeParse({ ...valid, ...over });
      return r.success ? null : r.error.issues[0]?.message;
    };
    expect(issue({ name: "  " })).toBe("REQUIRED");
    expect(issue({ name: "x".repeat(101) })).toBe("TOO_LONG");
    expect(issue({ email: "nope" })).toBe("INVALID_EMAIL");
    expect(issue({ password: "short" })).toBe("TOO_SHORT");
    expect(issue({ password: "x".repeat(129) })).toBe("TOO_LONG");
    expect(issue({ preset: "" })).toBe("REQUIRED");
  });
});
