import { describe, expect, it } from "vitest";
import { checkImageFile } from "./bus-image-file";

function file(type: string, size: number): File {
  const f = new File([], "x", { type });
  Object.defineProperty(f, "size", { value: size });
  return f;
}

describe("checkImageFile", () => {
  it("accepts jpeg, png and webp up to 5 MiB", () => {
    expect(checkImageFile(file("image/jpeg", 1))).toBeNull();
    expect(checkImageFile(file("image/png", 5242880))).toBeNull();
    expect(checkImageFile(file("image/webp", 100))).toBeNull();
  });

  it("refuses one byte over 5 MiB", () => {
    expect(checkImageFile(file("image/png", 5242881))).toBe("TOO_LARGE");
  });

  it("refuses other types, and type wins over size", () => {
    expect(checkImageFile(file("image/gif", 10))).toBe("UNSUPPORTED_TYPE");
    expect(checkImageFile(file("image/gif", 5242881))).toBe("UNSUPPORTED_TYPE");
  });
});
