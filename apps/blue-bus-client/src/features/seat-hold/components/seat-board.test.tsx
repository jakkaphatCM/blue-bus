import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import messages from "../../../../messages/th.json";
import { seatMap } from "../utils/test-fixtures";
import { EMPTY_SELECTION } from "../utils/selection";
import { SeatBoard, type RoundTripBoardSlots } from "./seat-board";

const ROUND: RoundTripBoardSlots = {
  leg: { label: "ขากลับ", tone: "return" },
  max: 2,
  fullText: "",
  notice: null,
  summary: <div data-testid="legs-card" />,
  footer: <div data-testid="round-footer" />,
  panel: { id: "seat-leg-panel-1", labelledBy: "seat-leg-tab-1" },
};

function render(round?: RoundTripBoardSlots): string {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={messages} timeZone="Asia/Bangkok">
      <SeatBoard
        map={seatMap()}
        own={new Set()}
        selection={EMPTY_SELECTION}
        lost={[]}
        fullTaps={0}
        notices={{ mine: null, failedSeats: [], errorCode: null, fieldError: null }}
        busy={false}
        onToggle={() => undefined}
        onContinue={() => undefined}
        round={round}
      />
    </NextIntlClientProvider>,
  );
}

/** The opening tag of the first element whose attributes match `re`. */
function tag(html: string, re: RegExp): string {
  return [...html.matchAll(/<[a-z]+\s[^>]*>/g)].map((m) => m[0]).find((t) => re.test(t)) ?? "";
}

describe("SeatBoard", () => {
  it("keeps the one-way grid and cell placement", () => {
    const html = render();
    expect(
      html.startsWith('<div class="flex flex-col gap-3 lg:grid lg:grid-cols-[auto_26.25rem]'),
    ).toBe(true);
    expect(html).not.toContain('role="tabpanel"');
    expect(tag(html, /<aside/)).toContain("lg:row-start-1");
    expect(tag(html, /<aside/)).not.toContain("lg:row-span-2");
    expect(tag(html, /fixed inset-x-0/)).toContain("lg:row-start-2");
  });

  it("lays a round-trip leg into the page grid, under the tabs, with the map column as the tabpanel", () => {
    const html = render(ROUND);
    // No box of its own: the pieces are cells of ROUND_BOARD_GRID.
    expect(html.startsWith('<div class="contents">')).toBe(true);
    const panel = tag(html, /role="tabpanel"/);
    expect(panel).toContain('id="seat-leg-panel-1"');
    expect(panel).toContain('aria-labelledby="seat-leg-tab-1"');
    expect(panel).toContain("lg:col-start-1");
    expect(panel).toContain("lg:row-start-2");
    // The aside starts in the tabs' row and spans the map's first row.
    const aside = tag(html, /<aside/);
    expect(aside).toContain("lg:row-start-1");
    expect(aside).toContain("lg:row-span-2");
    expect(tag(html, /fixed inset-x-0/)).toContain("lg:row-start-3");
    expect(html).toContain('data-testid="legs-card"');
    expect(html).toContain('data-testid="round-footer"');
  });
});
