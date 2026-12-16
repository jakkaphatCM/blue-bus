// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, cleanup, renderHook } from "@testing-library/react";
import type { ReactNode } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { useSetLanguage } from "./profile-api";

const { put } = vi.hoisted(() => ({ put: vi.fn() }));
vi.mock("@/service/api", () => ({ api: { put } }));
vi.mock("next-auth/react", () => ({ useSession: () => ({ data: null }) }));

afterEach(cleanup);

describe("useSetLanguage", () => {
  it("sends two quick saves in click order", async () => {
    const resolvers: (() => void)[] = [];
    put.mockImplementation(
      () =>
        new Promise((resolve) => {
          resolvers.push(() => {
            resolve({ data: { data: { item: { id: "u1", language: "th" } } } });
          });
        }),
    );
    const client = new QueryClient();
    const wrapper = ({ children }: { children: ReactNode }) => (
      <QueryClientProvider client={client}>{children}</QueryClientProvider>
    );
    const { result } = renderHook(() => useSetLanguage(), { wrapper });
    let first: Promise<unknown> = Promise.resolve();
    let second: Promise<unknown> = Promise.resolve();
    act(() => {
      first = result.current.mutateAsync("en");
      second = result.current.mutateAsync("th");
    });
    await vi.waitFor(() => {
      expect(put).toHaveBeenCalledTimes(1);
    });
    await act(async () => {
      resolvers[0]?.();
      await first;
    });
    await vi.waitFor(() => {
      expect(put).toHaveBeenCalledTimes(2);
    });
    expect(put.mock.calls.map((call) => (call[1] as { language: string }).language)).toEqual([
      "en",
      "th",
    ]);
    await act(async () => {
      resolvers[1]?.();
      await second;
    });
  });
});
