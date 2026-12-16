import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { RouteListItem, RouteStationOption } from "../types";
import { CreateRouteFields, type CreateRouteValues } from "./create-route-dialog";

// No DOM environment in this app: the form is rendered to static markup with
// the picked values as props. The picker options (active stations only, by
// province, `stationLabel`) are `stationOptions` in utils/route-form.test.ts,
// and the page it opens after a create is `routeHref` there.

const station = (id: string, nameTh: string, province: string): RouteStationOption => ({
  id,
  nameTh,
  nameEn: null,
  province,
  provinceEn: null,
  address: "ถนน",
  status: "active",
  activeRouteCount: 0,
});

const ekkamai = station("s1", "เอกมัย", "กรุงเทพมหานคร");
const pattaya = station("s2", "พัทยา", "ชลบุรี");
const stations = [ekkamai, pattaya];

const reverse: RouteListItem = {
  id: "r9",
  origin: pattaya,
  destination: ekkamai,
  status: "active",
  usable: true,
  hasReverse: false,
  activeScheduleCount: 0,
  upcomingTripCount: 0,
};

function render(values: CreateRouteValues, routes: RouteListItem[] = []): string {
  return renderToStaticMarkup(
    <QueryClientProvider client={new QueryClient()}>
      <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
        <CreateRouteFields
          stations={stations}
          routes={routes}
          values={values}
          errors={{}}
          disabled={false}
          onChange={() => undefined}
        />
      </NextIntlClientProvider>
    </QueryClientProvider>,
  );
}

function tag(html: string, testId: string): string {
  return new RegExp(`<[a-z]+[^>]*data-testid="${testId}"[^>]*>`).exec(html)?.[0] ?? "";
}

describe("CreateRouteFields", () => {
  it("shows the picked stations with their provinces", () => {
    const html = render({ originId: "s1", destinationId: "s2", createReverse: true });
    expect(html).toMatch(/data-testid="route-origin"[^>]*>[\s\S]*?กรุงเทพมหานคร \(เอกมัย\)/);
    expect(html).toMatch(/data-testid="route-destination"[^>]*>[\s\S]*?ชลบุรี \(พัทยา\)/);
  });

  it("ticks สร้างขากลับด้วย by default and previews the return route", () => {
    const html = render({ originId: "s1", destinationId: "s2", createReverse: true });
    expect(html).toContain("สร้างขากลับด้วย");
    expect(tag(html, "route-create-reverse")).toContain('checked=""');
    expect(html.replace(/<[^>]+>/g, "")).toContain("ชลบุรี (พัทยา) → กรุงเทพมหานคร (เอกมัย)");
    expect(html).toContain('data-testid="route-arrow"');
    expect(html).not.toContain("มีขากลับแล้ว");
  });

  it("says มีขากลับแล้ว instead of the tick when the return route exists", () => {
    const html = render({ originId: "s1", destinationId: "s2", createReverse: true }, [reverse]);
    expect(html).toContain("มีขากลับแล้ว");
    expect(html).not.toContain('data-testid="route-create-reverse"');
  });

  it("flags the same station as origin and destination", () => {
    const html = render({ originId: "s1", destinationId: "s1", createReverse: true });
    expect(html).toMatch(
      /data-testid="field-error-destinationId"[^>]*>ต้นทางและปลายทางต้องไม่ใช่สถานีเดียวกัน</,
    );
  });

  it("flags a route that already exists", () => {
    const html = render({ originId: "s2", destinationId: "s1", createReverse: true }, [reverse]);
    expect(html).toMatch(/data-testid="field-error-destinationId"[^>]*>เส้นทางนี้มีอยู่แล้ว</);
  });

  it("shows no hint until both stations are picked", () => {
    const html = render({ originId: "s1", destinationId: "", createReverse: true });
    expect(html).not.toContain('data-testid="field-error-');
    expect(html).not.toContain("→");
  });
});
