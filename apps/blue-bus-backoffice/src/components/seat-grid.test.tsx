import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { SeatGrid, seatRows, type GridLayout, type GridSeat } from "./seat-grid";

const seat = (row: number, col: number): GridSeat => ({
  seatNo: `${String(row)}${"ABCD"[col] ?? "?"}`,
  row,
  col,
});

function map(rows: number, aisleAfterCol: number, cols: number, skip = ""): GridLayout<GridSeat> {
  const seats: GridSeat[] = [];
  for (let r = 1; r <= rows; r++)
    for (let c = 0; c < cols; c++) {
      const s = seat(r, c);
      if (s.seatNo !== skip) seats.push(s);
    }
  return { rows, aisleAfterCol, seats };
}

describe("seatRows", () => {
  it("splits a 2+1 layout at the aisle, front to back", () => {
    const rows = seatRows(map(8, 1, 3));
    expect(rows).toHaveLength(8);
    expect(rows.map((r) => r.no)).toEqual([1, 2, 3, 4, 5, 6, 7, 8]);
    expect(rows[0]?.left).toHaveLength(2);
    expect(rows[0]?.right).toHaveLength(1);
    expect(rows[0]?.right[0]?.seatNo).toBe("1C");
  });

  it("splits a 2+2 layout evenly", () => {
    const rows = seatRows(map(2, 1, 4));
    expect(rows[1]?.left.map((s) => s?.seatNo)).toEqual(["2A", "2B"]);
    expect(rows[1]?.right.map((s) => s?.seatNo)).toEqual(["2C", "2D"]);
  });

  it("leaves null where the layout has no seat", () => {
    const rows = seatRows(map(3, 1, 3, "2B"));
    expect(rows[1]?.left[1]).toBeNull();
    expect(rows[1]?.left[0]?.seatNo).toBe("2A");
  });
});

function draw(layout: GridLayout<GridSeat>): string {
  return renderToStaticMarkup(
    <SeatGrid
      layout={layout}
      label="ผังที่นั่ง"
      frontLabel="หน้ารถ"
      renderSeat={(s, cellClass) => (
        <b key={s.seatNo} data-seat={s.seatNo} className={cellClass}>
          {s.seatNo}
        </b>
      )}
    />,
  );
}

/** Seat numbers in drawing order, with "|" where the aisle is. */
function order(html: string): string[] {
  return [...html.matchAll(/data-seat="([^"]+)"|data-testid="seat-aisle"/g)].map(
    (m) => m[1] ?? "|",
  );
}

describe("SeatGrid", () => {
  it("SeatGrid draws a 2-2 row with the aisle", () => {
    const html = draw(map(1, 1, 4));
    expect(order(html)).toEqual(["1A", "1B", "|", "1C", "1D"]);
    expect(html).toContain('data-testid="seat-map-front"');
    expect(html).toContain("หน้ารถ");
    expect(html).toContain('aria-label="ผังที่นั่ง"');
  });

  it("SeatGrid draws a 2-1 row", () => {
    expect(order(draw(map(1, 1, 3)))).toEqual(["1A", "1B", "|", "1C"]);
  });

  it("missing positions render no seat", () => {
    const html = draw(map(2, 1, 3, "2B"));
    expect(order(html)).toEqual(["1A", "1B", "|", "1C", "2A", "|", "2C"]);
  });

  it("passes the size's cell class to each seat", () => {
    const regular = draw(map(1, 1, 3));
    const compact = renderToStaticMarkup(
      <SeatGrid
        layout={map(1, 1, 3)}
        label="l"
        frontLabel="f"
        size="compact"
        renderSeat={(s, cellClass) => (
          <b key={s.seatNo} data-seat={s.seatNo} className={cellClass} />
        )}
      />,
    );
    const cls = (html: string) => /data-seat="1A" class="([^"]+)"/.exec(html)?.[1];
    expect(cls(regular)).toBeTruthy();
    expect(cls(compact)).toBeTruthy();
    expect(cls(compact)).not.toBe(cls(regular));
  });
});
