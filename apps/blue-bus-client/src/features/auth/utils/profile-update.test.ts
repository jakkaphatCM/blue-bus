import { describe, expect, it } from "vitest";
import type { AuthUser } from "../types";
import { applyProfileUpdate } from "./profile-update";

const user: AuthUser = {
  id: "U1",
  name: "Somchai",
  email: "a@b.c",
  role: "customer",
  hasPassword: true,
  phone: "0812345678",
  language: null,
};

describe("applyProfileUpdate", () => {
  it("takes name and language and keeps the rest", () => {
    expect(applyProfileUpdate(user, { name: "New", language: "en" })).toEqual({
      ...user,
      name: "New",
      language: "en",
    });
  });

  it("ignores role, id, empty name and unknown language", () => {
    expect(applyProfileUpdate(user, { role: "admin", id: "X", name: "", language: "fr" })).toEqual(
      user,
    );
  });

  it("ignores a non-object patch", () => {
    expect(applyProfileUpdate(user, "x")).toEqual(user);
    expect(applyProfileUpdate(user, null)).toEqual(user);
    expect(applyProfileUpdate(user, undefined)).toEqual(user);
  });

  it("trims the name and ignores one over 100 code points", () => {
    expect(applyProfileUpdate(user, { name: "  New  " }).name).toBe("New");
    expect(applyProfileUpdate(user, { name: "ก".repeat(100) }).name).toBe("ก".repeat(100));
    expect(applyProfileUpdate(user, { name: "ก".repeat(101) }).name).toBe(user.name);
    expect(applyProfileUpdate(user, { name: "😀".repeat(100) }).name).toBe("😀".repeat(100));
  });
});
