import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { StationDetail } from "../types";
import { StationFormDialog } from "./station-form-dialog";

// No DOM environment in this app: the dialog is rendered to static markup and
// read as text. Typing, submitting and the server's answers are covered by
// utils/station-form.test.ts (schema, province filter, submit errors).

const station: StationDetail = {
  id: "st1",
  nameTh: "หมอชิต 2",
  nameEn: "Mo Chit 2",
  province: "กรุงเทพมหานคร",
  provinceEn: null,
  address: "999 ถนนกำแพงเพชร 2 แขวงจตุจักร",
  status: "active",
  activeRouteCount: 0,
  routes: [],
  deactivate: { allowed: true, reason: null, activeRouteCount: 0 },
  delete: { allowed: true, reason: null, routeCount: 0, homeStaff: [] },
};

function render(s?: StationDetail): string {
  return renderToStaticMarkup(
    <QueryClientProvider client={new QueryClient()}>
      <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
        <StationFormDialog station={s} onClose={() => undefined} onSaved={() => undefined} />
      </NextIntlClientProvider>
    </QueryClientProvider>,
  );
}

function tag(html: string, testId: string): string {
  return new RegExp(`<[a-z]+[^>]*data-testid="${testId}"[^>]*>`).exec(html)?.[0] ?? "";
}

describe("StationFormDialog", () => {
  it("opens empty for a new station, the English name marked optional", () => {
    const html = render();
    expect(html).toContain(th.stations.form.createTitle);
    expect(html).toContain(th.stations.form.nameTh);
    expect(html).toContain(th.stations.form.optional);
    expect(tag(html, "station-name-th")).toContain('value=""');
    expect(tag(html, "station-province")).toContain('value=""');
    expect(html).not.toContain('data-testid="field-error-');
  });

  it("prefills every field of the station being edited", () => {
    const html = render(station);
    expect(html).toContain(th.stations.form.editTitle);
    expect(tag(html, "station-name-th")).toContain('value="หมอชิต 2"');
    expect(tag(html, "station-name-en")).toContain('value="Mo Chit 2"');
    expect(tag(html, "station-province")).toContain('value="กรุงเทพมหานคร"');
    expect(html).toMatch(/data-testid="station-address"[^>]*>999 ถนนกำแพงเพชร 2 แขวงจตุจักร</);
  });

  it("shows a province outside the list as the current value, without an error", () => {
    const html = render({ ...station, province: "เมืองพัทยา" });
    expect(tag(html, "station-province")).toContain('value="เมืองพัทยา"');
    expect(html).not.toContain('data-testid="field-error-province"');
  });
});
