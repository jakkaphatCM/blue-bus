import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it, vi } from "vitest";
import { busKeys } from "@/lib/catalogue-keys";
import en from "../../../../messages/en.json";
import th from "../../../../messages/th.json";
import type { BusList, BusListItem, BusListQuery } from "../types";
import { BusListPage } from "./bus-list-page";

vi.mock("next/navigation", () => ({ useRouter: () => ({ replace: vi.fn(), push: vi.fn() }) }));

// No DOM environment in this app: the page is rendered to static markup from a
// seeded cache.

const vip: BusListItem = {
  id: "b1",
  plate: "11-1101 กรุงเทพมหานคร",
  type: "vip",
  layout: "2-1",
  rowCount: 8,
  capacity: 24,
  status: "active",
  activeScheduleCount: 1,
  upcomingTripCount: 14,
};
const unused: BusListItem = {
  id: "b2",
  plate: "12-3456 เชียงใหม่",
  type: "standard",
  layout: "2-2",
  rowCount: 10,
  capacity: 40,
  status: "active",
  activeScheduleCount: 0,
  upcomingTripCount: 0,
};

const list: BusList = { items: [vip, unused], counts: { active: 29, inactive: 1 } };

function render(query: BusListQuery, data: BusList = list, locale: "th" | "en" = "th"): string {
  const client = new QueryClient();
  client.setQueryData(busKeys.list(query), data);
  return renderToStaticMarkup(
    <QueryClientProvider client={client}>
      <NextIntlClientProvider
        locale={locale}
        messages={locale === "th" ? th : en}
        timeZone="Asia/Bangkok"
      >
        <BusListPage query={query} />
      </NextIntlClientProvider>
    </QueryClientProvider>,
  );
}

function text(html: string): string {
  return html.replace(/<[^>]+>/g, " ").replace(/\s+/g, " ");
}

function tag(html: string, testId: string): string {
  return new RegExp(`<[a-z]+[^>]*data-testid="${testId}"[^>]*>`).exec(html)?.[0] ?? "";
}

function rows(html: string): string[] {
  return html.split('data-testid="bus-row"').slice(1);
}

describe("BusListPage", () => {
  it("counts each tab, keeping the type in the tab links", () => {
    const html = render({ q: "", status: "active", type: "vip" });
    expect(html).toMatch(/data-testid="bus-tab-active"[^>]*>เปิดใช้งาน \(29\)</);
    expect(html).toMatch(/data-testid="bus-tab-inactive"[^>]*>ปิดใช้งาน \(1\)</);
    expect(tag(html, "bus-tab-inactive")).toContain(
      'href="/admin/buses?status=inactive&amp;type=vip"',
    );
  });

  it("filters by type through the URL, marking the current chip", () => {
    const html = render({ q: "11", status: "active", type: "vip" });
    expect(tag(html, "bus-type-all")).toContain('href="/admin/buses?q=11"');
    expect(tag(html, "bus-type-standard")).toContain('href="/admin/buses?q=11&amp;type=standard"');
    expect(tag(html, "bus-type-vip")).toContain('aria-current="true"');
    expect(tag(html, "bus-type-all")).not.toContain("aria-current");
  });

  it("marks ทุกประเภท when no type is chosen", () => {
    const html = render({ q: "", status: "active" });
    expect(tag(html, "bus-type-all")).toContain('aria-current="true"');
  });

  it("lists plate, type, layout, seats and both counts, each row linking to its bus", () => {
    const [first] = rows(render({ q: "", status: "active" }));
    const row = text(first ?? "");
    expect(row).toContain("11-1101 กรุงเทพมหานคร");
    expect(row).toContain("VIP");
    expect(row).toContain("2-1 · 8 แถว");
    expect(row).toMatch(/ 24 1 14 /);
    expect(first).toContain('href="/admin/buses/b1"');
  });

  it("shows a card per bus below md, an unused bus said so", () => {
    const html = render({ q: "", status: "active" });
    const cards = html.split('data-testid="bus-card"').slice(1).map(text);
    expect(cards[0]).toContain("2-1 · 24 ที่นั่ง · ตารางเดินรถ 1 · เที่ยวที่จะออก 14");
    expect(cards[1]).toContain("2-2 · 40 ที่นั่ง · ยังไม่ได้ใช้งาน");
  });

  it("says no bus of this type when a type filter finds nothing", () => {
    const html = render(
      { q: "", status: "active", type: "vip" },
      {
        items: [],
        counts: { active: 0, inactive: 0 },
      },
    );
    expect(html).toMatch(/data-testid="bus-empty"[^>]*>ไม่มีรถประเภทนี้</);
  });

  it("counts the results in English", () => {
    expect(render({ q: "", status: "active" }, list, "en")).toMatch(
      /<p role="status"[^>]*>2 results<\/p>/,
    );
  });
});
