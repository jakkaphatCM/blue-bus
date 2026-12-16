import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it, vi } from "vitest";
import { stationKeys } from "@/lib/catalogue-keys";
import th from "../../../../messages/th.json";
import type { CatalogueQuery, StationList } from "../types";
import { StationListPage } from "./station-list-page";

vi.mock("next/navigation", () => ({ useRouter: () => ({ replace: vi.fn(), push: vi.fn() }) }));

// No DOM environment in this app: the page is rendered to static markup from a
// seeded cache.

const query: CatalogueQuery = { q: "", status: "active" };
const list: StationList = {
  items: [
    {
      id: "s1",
      nameTh: "หมอชิต 2",
      nameEn: null,
      province: "กรุงเทพมหานคร",
      provinceEn: null,
      address: "a",
      status: "active",
      activeRouteCount: 0,
    },
  ],
  counts: { active: 1, inactive: 0 },
};

describe("StationListPage", () => {
  it("announces only a short result count, not the whole list", () => {
    const client = new QueryClient();
    client.setQueryData(stationKeys.list(query), list);
    const html = renderToStaticMarkup(
      <QueryClientProvider client={client}>
        <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
          <StationListPage query={query} />
        </NextIntlClientProvider>
      </QueryClientProvider>,
    );
    expect(html).not.toContain("aria-live");
    expect(html).toMatch(/<p role="status"[^>]*>1 รายการ<\/p>/);
  });
});
