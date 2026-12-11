import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { Dashboard } from "../types";
import { CheckInCard } from "./check-in-card";

const render = (checkInToday: Dashboard["checkInToday"]) =>
  renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
      <CheckInCard checkInToday={checkInToday} />
    </NextIntlClientProvider>,
  );

const textOf = (html: string) =>
  html
    .replace(/<[^>]*>/g, "")
    .replace(/\s+/g, " ")
    .trim();

describe("CheckInCard", () => {
  it("shows checked-in over expected passengers, the share and today's trip count", () => {
    const html = render({ checkedIn: 212, expected: 486, trips: 34 });
    const text = textOf(html);
    expect(html).toContain('data-testid="dashboard-checkin"');
    expect(text).toContain("เช็กอินวันนี้");
    expect(text).toContain("212 / 486 คน");
    expect(text).toContain("44%");
    expect(text).toContain("34 เที่ยวที่ออกวันนี้ (ไม่รวมที่ยกเลิก)");
  });

  it("has no link", () => {
    expect(render({ checkedIn: 212, expected: 486, trips: 34 })).not.toContain("<a");
  });

  it("says there are no trips today instead of the counts", () => {
    const text = textOf(render({ checkedIn: 0, expected: 0, trips: 0 }));
    expect(text).toContain("วันนี้ไม่มีเที่ยวรถ");
    expect(text).not.toContain("คน");
  });

  it("shows 0 / 0 and 0% when today's trips have no passengers yet", () => {
    const text = textOf(render({ checkedIn: 0, expected: 0, trips: 2 }));
    expect(text).toContain("0 / 0 คน");
    expect(text).toContain("0%");
  });
});
