// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { NextIntlClientProvider } from "next-intl";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { Station } from "@/types/trip";
import messages from "../../../../messages/th.json";
import { HomeSearch } from "./home-search";

const mocks = vi.hoisted(() => ({ fetchStations: vi.fn<() => Promise<Station[]>>() }));

vi.mock("next/navigation", () => ({ useRouter: () => ({ push: vi.fn() }) }));
vi.mock("../api/stations-api", () => ({ fetchStations: mocks.fetchStations }));

const MOCHIT: Station = {
  id: "BKK",
  nameTh: "หมอชิต 2",
  nameEn: "Mo Chit 2",
  province: "กรุงเทพมหานคร",
  provinceEn: "Bangkok",
};
const ARCADE: Station = {
  id: "CNX",
  nameTh: "อาเขต",
  nameEn: "Arcade",
  province: "เชียงใหม่",
  provinceEn: "Chiang Mai",
};

function renderHome(initial?: { from?: string; to?: string }) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <NextIntlClientProvider locale="th" messages={messages}>
        <HomeSearch initial={initial} />
      </NextIntlClientProvider>
    </QueryClientProvider>,
  );
}

describe("home destinations", () => {
  beforeEach(() => {
    mocks.fetchStations.mockResolvedValue([MOCHIT, ARCADE]);
  });
  afterEach(() => {
    cleanup();
    vi.clearAllMocks();
  });

  it("fills the destination and moves focus to the missing origin", async () => {
    renderHome();
    await userEvent.click(await screen.findByTestId("destination-CNX"));
    expect(screen.getByTestId("search-to").textContent).toContain("เชียงใหม่");
    expect(document.activeElement).toBe(screen.getByTestId("search-from"));
  });

  it("keeps a chosen origin and moves focus to the date", async () => {
    renderHome({ from: "BKK" });
    await userEvent.click(await screen.findByTestId("destination-CNX"));
    expect(screen.getByTestId("search-from").textContent).toContain("กรุงเทพมหานคร");
    expect(document.activeElement).toBe(screen.getByTestId("search-date"));
  });

  it("frees the origin when the same station is picked as the destination", async () => {
    renderHome({ from: "CNX" });
    await userEvent.click(await screen.findByTestId("destination-CNX"));
    expect(screen.getByTestId("search-from").textContent).toContain("เลือกต้นทาง");
    expect(screen.getByTestId("search-to").textContent).toContain("เชียงใหม่");
  });

  it("leaves the error to the form when the stations fail to load", async () => {
    mocks.fetchStations.mockRejectedValue(new Error("down"));
    renderHome();
    expect(await screen.findByTestId("stations-error")).toBeTruthy();
    expect(screen.queryByRole("heading", { name: "อยากไปที่ไหน" })).toBeNull();
  });
});
