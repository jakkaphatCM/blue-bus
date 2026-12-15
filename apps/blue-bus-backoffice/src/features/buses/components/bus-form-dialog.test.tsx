import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { BusDetail } from "../types";
import type { BusFormValues } from "../utils/bus-form";
import { BusFormDialog } from "./bus-form-dialog";

// No DOM environment in this app: the dialog is rendered to static markup.
// The schema and the server's errors are covered by utils/bus-form.test.ts.

const bus: BusDetail = {
  id: "b1",
  plate: "11-1101 กรุงเทพมหานคร",
  type: "vip",
  layout: "2-1",
  rowCount: 8,
  capacity: 24,
  status: "active",
  seats: [],
  activeSchedules: [],
  upcomingTrips: [],
  layoutVerdict: { allowed: false, reason: "has_trips", tripCount: 3 },
  delete: { allowed: false, reason: "has_trips", tripCount: 3, scheduleCount: 1 },
  images: [],
  showImages: false,
};

function render(props: {
  mode: "create" | "edit";
  bus?: BusDetail;
  initial?: Partial<BusFormValues>;
}) {
  return renderToStaticMarkup(
    <QueryClientProvider client={new QueryClient()}>
      <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
        <BusFormDialog
          mode={props.mode}
          bus={props.bus}
          initialValues={props.initial}
          onClose={() => undefined}
          onSaved={() => undefined}
        />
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

describe("BusFormDialog (create)", () => {
  it("previews the layout and shows the live capacity", () => {
    const html = render({ mode: "create", initial: { layout: "2-1", rowCount: 8 } });
    expect(html).toContain(th.buses.form.createTitle);
    expect(text(html)).toContain("รวม 24 ที่นั่ง");
    expect(html.match(/data-testid="seat-preview-seat"/g)).toHaveLength(24);
    expect(tag(html, "bus-form-layout-2-1")).toContain('checked=""');
    expect(html).toMatch(/data-testid="bus-form-row-count"[^>]*>[\s\S]*?8 แถว/);
  });

  it("opens with an empty plate, a standard 2-2 bus of 10 rows", () => {
    const html = render({ mode: "create" });
    expect(tag(html, "bus-form-plate")).toContain('value=""');
    expect(tag(html, "bus-form-layout-2-2")).toContain('checked=""');
    expect(text(html)).toContain("รวม 40 ที่นั่ง");
    expect(html).not.toContain('data-testid="field-error-');
  });

  it("describes the row dropdown by its hint", () => {
    const html = render({ mode: "create" });
    expect(html).toMatch(/aria-describedby="bus-form-row-count-hint"/);
    expect(html).toMatch(/<p id="bus-form-row-count-hint"[^>]*>1–15 แถว<\/p>/);
  });
});

describe("BusFormDialog (edit)", () => {
  it("edits the plate and the type only", () => {
    const html = render({ mode: "edit", bus });
    expect(html).toContain(th.buses.form.editTitle);
    expect(tag(html, "bus-form-plate")).toContain('value="11-1101 กรุงเทพมหานคร"');
    expect(html).toContain('data-testid="bus-form-type"');
    expect(html).not.toContain('data-testid="bus-form-layout-2-2"');
    expect(html).not.toContain('data-testid="bus-form-row-count"');
    expect(html).not.toContain('data-testid="seat-preview"');
    expect(html).toContain(th.buses.form.save);
  });
});
