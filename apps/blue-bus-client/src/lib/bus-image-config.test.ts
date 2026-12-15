import { describe, expect, it } from "vitest";
import { busImagePattern } from "./bus-image-config";

describe("busImagePattern", () => {
  it("defaults to local MinIO in dev and allows its private address", () => {
    expect(busImagePattern(undefined, "development")).toEqual({
      remotePattern: { protocol: "http", hostname: "localhost", port: "9000", pathname: "/**" },
      allowLocalIP: true,
    });
  });

  it("allows a local store's address outside production (next dev E2E)", () => {
    expect(busImagePattern("http://127.0.0.1:9000", "test").allowLocalIP).toBe(true);
  });

  it("never allows a private address in a production build, even for a local origin", () => {
    expect(busImagePattern("http://localhost:9000", "production").allowLocalIP).toBe(false);
  });

  it("takes the production origin as given", () => {
    expect(busImagePattern("https://img.bluebus.example", "production")).toEqual({
      remotePattern: {
        protocol: "https",
        hostname: "img.bluebus.example",
        port: "",
        pathname: "/**",
      },
      allowLocalIP: false,
    });
  });

  it("refuses a production build without NEXT_PUBLIC_BUS_IMAGE_ORIGIN", () => {
    expect(() => busImagePattern(undefined, "production")).toThrow(/NEXT_PUBLIC_BUS_IMAGE_ORIGIN/);
    expect(() => busImagePattern("", "production")).toThrow(/NEXT_PUBLIC_BUS_IMAGE_ORIGIN/);
  });
});
