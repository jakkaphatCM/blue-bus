import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it, vi } from "vitest";
import { routeKeys } from "@/lib/catalogue-keys";
import en from "../../../../messages/en.json";
import th from "../../../../messages/th.json";
import type { CatalogueQuery, RouteList, RouteListItem } from "../types";
import { RouteListPage } from "./route-list-page";

vi.mock("next/navigation", () => ({ useRouter: () => ({ replace: vi.fn(), push: vi.fn() }) }));

// No DOM environment in this app: the page is rendered to static markup from a
// seeded cache.

const item = (id: string, destination: string): RouteListItem => ({
  id,
  origin: {
    id: "s1",
    nameTh: "หมอชิต 2",
    nameEn: "Mo Chit 2",
    province: "กรุงเทพมหานคร",
    provinceEn: null,
    address: "a",
  },
  destination: {
    id: `d-${id}`,
    nameTh: destination,
    nameEn: null,
    province: "เชียงใหม่",
    provinceEn: null,
    address: "b",
  },
  status: "active",
  usable: true,
  hasReverse: false,
  activeScheduleCount: 0,
  upcomingTripCount: 0,
});

const query: CatalogueQuery = { q: "", status: "active" };
const list: RouteList = {
  items: [item("r1", "อาเขต"), item("r2", "ช้างเผือก")],
  counts: { active: 2, inactive: 0 },
};

function render(locale: "th" | "en" = "th"): string {
  const client = new QueryClient();
  client.setQueryData(routeKeys.list(query), list);
  return renderToStaticMarkup(
    <QueryClientProvider client={client}>
      <NextIntlClientProvider
        locale={locale}
        messages={locale === "th" ? th : en}
        timeZone="Asia/Bangkok"
      >
        <RouteListPage query={query} />
      </NextIntlClientProvider>
    </QueryClientProvider>,
  );
}

describe("RouteListPage", () => {
  it("names both ends in each row link", () => {
    expect(render()).toContain('aria-label="กรุงเทพมหานคร (หมอชิต 2) → เชียงใหม่ (อาเขต)"');
  });

  it("announces only a short result count, not the whole list", () => {
    const html = render();
    expect(html).not.toContain("aria-live");
    expect(html).toMatch(/<p role="status"[^>]*>2 รายการ<\/p>/);
    expect(html).toContain('aria-busy="false"');
  });

  it("counts the results in English", () => {
    expect(render("en")).toMatch(/<p role="status"[^>]*>2 results<\/p>/);
  });
});
