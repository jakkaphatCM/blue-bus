import { MutationObserver, QueryClient } from "@tanstack/react-query";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { StaffMember } from "../types";
import { createStaff, setStaffPassword } from "./staff-api";
import { createStaffMutationOptions, setPasswordMutationOptions } from "./use-staff";

vi.mock("./staff-api", () => ({
  createStaff: vi.fn(),
  setStaffPassword: vi.fn(),
}));

const member: StaffMember = {
  id: "01HX",
  name: "A",
  email: "a@b.c",
  preset: "checker",
  status: "active",
  homeStations: [],
  upcomingTrips: 0,
};
const SECRET = "Kp7m-Qw4z-Tx9d";

describe("password mutations", () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });
  afterEach(() => {
    vi.useRealTimers();
  });

  it("drops a created staff password from the mutation cache once unobserved", async () => {
    vi.mocked(createStaff).mockResolvedValue(member);
    const client = new QueryClient();
    const observer = new MutationObserver(client, createStaffMutationOptions(client));
    const unsubscribe = observer.subscribe(() => undefined);
    await observer.mutate({ name: "A", email: "a@b.c", preset: "checker", password: SECRET });
    unsubscribe();
    await vi.advanceTimersByTimeAsync(1);
    expect(
      JSON.stringify(
        client
          .getMutationCache()
          .getAll()
          .map((m) => m.state.variables),
      ),
    ).not.toContain(SECRET);
    expect(client.getMutationCache().getAll()).toHaveLength(0);
  });

  it("drops a reset password from the mutation cache once unobserved", async () => {
    vi.mocked(setStaffPassword).mockResolvedValue(member);
    const client = new QueryClient();
    const observer = new MutationObserver(client, setPasswordMutationOptions(client, "01HX"));
    const unsubscribe = observer.subscribe(() => undefined);
    await observer.mutate(SECRET);
    unsubscribe();
    await vi.advanceTimersByTimeAsync(1);
    expect(client.getMutationCache().getAll()).toHaveLength(0);
  });
});
