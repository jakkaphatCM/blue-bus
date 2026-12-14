import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import { seatLayout } from "../utils/seat-layout";
import { SeatPreview } from "./seat-preview";

// No DOM environment in this app: the preview is rendered to static markup.

function render(): string {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
      <SeatPreview seats={seatLayout("2-1", 2)} layout="2-1" />
    </NextIntlClientProvider>,
  );
}

describe("SeatPreview", () => {
  it("draws the seats row by row, in order", () => {
    const seats = [...render().matchAll(/data-testid="seat-preview-seat"[^>]*>([^<]+)</g)].map(
      (m) => m[1],
    );
    expect(seats).toEqual(["1A", "1B", "1C", "2A", "2B", "2C"]);
  });

  it("puts one aisle in each row, after the second seat", () => {
    const html = render();
    expect(html.match(/data-testid="seat-preview-row"/g)).toHaveLength(2);
    expect(html.match(/data-testid="seat-preview-aisle"/g)).toHaveLength(2);
    expect(html.replace(/<[^>]+>/g, " ").replace(/\s+/g, " ")).toMatch(/1A 1B ทาง 1C 2A 2B 2C/);
  });

  it("marks the front of the bus on top", () => {
    const html = render();
    expect(html.indexOf("หน้ารถ")).toBeGreaterThan(-1);
    expect(html.indexOf("หน้ารถ")).toBeLessThan(html.indexOf("1A"));
  });
});
