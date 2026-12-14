import { describe, expect, it } from "vitest";
import type { ApiError } from "@/lib/api-error";
import { BUS_SHOWN_FIELDS, busFormErrorFromApi, busFormSchema, busHref } from "./bus-form";

const valid = { plate: "11-1101", type: "vip", layout: "2-1", rowCount: 8 } as const;

describe("busFormSchema", () => {
  it("rejects a blank plate", () => {
    const r = busFormSchema.safeParse({ ...valid, plate: "  " });
    expect(r.success).toBe(false);
  });

  it("normalizes NBSP and runs of spaces", () => {
    const r = busFormSchema.safeParse({ ...valid, plate: "  11-1101  กรุงเทพ  " });
    expect(r.success && r.data.plate).toBe("11-1101 กรุงเทพ");
  });

  it("caps the plate at 50 code points", () => {
    expect(busFormSchema.safeParse({ ...valid, plate: "x".repeat(50) }).success).toBe(true);
    expect(busFormSchema.safeParse({ ...valid, plate: "x".repeat(51) }).success).toBe(false);
  });

  it("bounds the rows to 1..15", () => {
    expect(busFormSchema.safeParse({ ...valid, rowCount: 0 }).success).toBe(false);
    expect(busFormSchema.safeParse({ ...valid, rowCount: 16 }).success).toBe(false);
    expect(busFormSchema.safeParse({ ...valid, rowCount: 2.5 }).success).toBe(false);
    expect(busFormSchema.safeParse({ ...valid, rowCount: 15 }).success).toBe(true);
  });
});

const apiError = (code: string, fields: ApiError["fields"]): ApiError => ({
  status: 409,
  code,
  fields,
});

describe("busFormErrorFromApi", () => {
  it("puts BUS_PLATE_TAKEN under the plate", () => {
    expect(
      busFormErrorFromApi(
        apiError("BUS_PLATE_TAKEN", [{ field: "plate", code: "PLATE_TAKEN" }]),
        BUS_SHOWN_FIELDS.edit,
      ),
    ).toEqual({ fields: { plate: "PLATE_TAKEN" }, rootCode: null });
  });

  it("shows an error without a field in the alert", () => {
    expect(
      busFormErrorFromApi(
        apiError("BUS_LAYOUT_LOCKED", [{ field: "bus", code: "CATALOGUE_BLOCKED" }]),
        BUS_SHOWN_FIELDS.create,
      ),
    ).toEqual({ fields: {}, rootCode: "BUS_LAYOUT_LOCKED" });
  });

  it("puts a type error under the type in both modes", () => {
    const error = apiError("VALIDATION_FAILED", [{ field: "type", code: "INVALID_VALUE" }]);
    for (const shown of [BUS_SHOWN_FIELDS.create, BUS_SHOWN_FIELDS.edit]) {
      expect(busFormErrorFromApi(error, shown)).toEqual({
        fields: { type: "INVALID_VALUE" },
        rootCode: null,
      });
    }
  });

  it("sends an error on a field the mode does not render to the alert", () => {
    const layout = apiError("VALIDATION_FAILED", [{ field: "layout", code: "INVALID_VALUE" }]);
    expect(busFormErrorFromApi(layout, BUS_SHOWN_FIELDS.create)).toEqual({
      fields: {},
      rootCode: "VALIDATION_FAILED",
    });
    const rows = apiError("VALIDATION_FAILED", [{ field: "rowCount", code: "INVALID_VALUE" }]);
    expect(busFormErrorFromApi(rows, BUS_SHOWN_FIELDS.create)).toEqual({
      fields: { rowCount: "INVALID_VALUE" },
      rootCode: null,
    });
    expect(busFormErrorFromApi(rows, BUS_SHOWN_FIELDS.edit)).toEqual({
      fields: {},
      rootCode: "VALIDATION_FAILED",
    });
  });
});

describe("busHref", () => {
  it("links to the bus page by its encoded id", () => {
    expect(busHref("01HZ")).toBe("/admin/buses/01HZ");
    expect(busHref("a b")).toBe("/admin/buses/a%20b");
  });
});
