import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { RouteArrow, RouteLabel } from "./route-arrow";

const bkk = {
  id: "s1",
  nameTh: "หมอชิต 2",
  nameEn: "Mo Chit 2",
  province: "กรุงเทพมหานคร",
  provinceEn: null,
};
const cnx = { id: "s2", nameTh: "อาเขต", nameEn: "Arcade", province: "เชียงใหม่", provinceEn: null };

describe("RouteArrow", () => {
  it("draws a decorative icon and keeps the arrow as text for screen readers", () => {
    const html = renderToStaticMarkup(<RouteArrow />);
    expect(html).toMatch(/<svg[^>]*aria-hidden="true"/);
    expect(html).toContain('<span class="sr-only">→</span>');
  });
});

describe("RouteLabel", () => {
  it("names both ends with their provinces around the arrow icon", () => {
    const html = renderToStaticMarkup(<RouteLabel origin={bkk} destination={cnx} locale="en" />);
    expect(html).toMatch(/^กรุงเทพมหานคร \(Mo Chit 2\) <svg/);
    expect(html.replace(/<[^>]+>/g, "")).toBe("กรุงเทพมหานคร (Mo Chit 2) → เชียงใหม่ (Arcade)");
  });
});
