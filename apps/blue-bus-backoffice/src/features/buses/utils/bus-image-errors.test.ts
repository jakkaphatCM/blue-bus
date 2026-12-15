import { describe, expect, it } from "vitest";
import { uploadFailureKey } from "./bus-image-errors";

describe("uploadFailureKey", () => {
  it("names each image error code", () => {
    for (const code of [
      "STORAGE_UNAVAILABLE",
      "BUS_IMAGE_INVALID",
      "BUS_IMAGE_LIMIT",
      "BUS_IMAGE_UPLOAD_NOT_FOUND",
      "BUS_IMAGE_NOT_FOUND",
    ]) {
      expect(uploadFailureKey({ status: 409, code, fields: [] })).toBe(`errors.${code}`);
    }
  });

  it("names the field code of a VALIDATION_FAILED", () => {
    expect(
      uploadFailureKey({
        status: 400,
        code: "VALIDATION_FAILED",
        fields: [{ field: "size", code: "TOO_LARGE" }],
      }),
    ).toBe("fieldErrors.TOO_LARGE");
  });

  it("falls back to the generic message for an unknown code", () => {
    expect(uploadFailureKey({ status: 0, code: "NOPE", fields: [] })).toBe(
      "errors.INTERNAL_SERVER_ERROR",
    );
  });
});
