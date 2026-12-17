import { describe, expect, it } from "vitest";
import { manifest, manifestRow, manifestRows } from "./test-check-in";
import { remaining } from "./manifest";
import { seatCounts, seatInfos } from "./seats";

describe("seatInfos", () => {
  it("empty seat without rows", () => {
    const info = seatInfos(manifest()).get("3A");
    expect(info?.look).toBe("empty");
    expect(info?.rows).toEqual([]);
  });

  it("active row without check-in is notArrived", () => {
    expect(seatInfos(manifest()).get("1C")?.look).toBe("notArrived");
  });

  it("active row with check-in is checkedIn", () => {
    const info = seatInfos(manifest()).get("1A");
    expect(info?.look).toBe("checkedIn");
    expect(info?.cancelledLater).toBe(false);
  });

  it("only cancelled-later rows read checkedIn with cancelledLater true", () => {
    const info = seatInfos(manifest()).get("10A");
    expect(info?.look).toBe("checkedIn");
    expect(info?.cancelledLater).toBe(true);
  });

  it("seatLooks: active row decides, card lists both", () => {
    const active = manifestRow({
      ticketId: "01NEW",
      seatNo: "3A",
      checkIn: null,
      bookingReference: "NEW001",
    });
    const old = manifestRow({ ticketId: "01OLD", seatNo: "3A", bookingCancelled: true });
    const info = seatInfos(manifest({ rows: [old, active] })).get("3A");
    expect(info?.look).toBe("notArrived");
    expect(info?.rows).toHaveLength(2);
    expect(info?.rows[0]).toBe(active);
  });

  it("has every layout seat", () => {
    expect(seatInfos(manifest()).size).toBe(40);
  });
});

describe("seatCounts", () => {
  it("counts by seat", () => {
    expect(seatCounts(seatInfos(manifest()))).toEqual({ arrived: 4, notArrived: 2, empty: 34 });
  });

  it("seatCounts: row outside the layout still counts", () => {
    const rows = [
      ...manifestRows(),
      manifestRow({ ticketId: "01X", seatNo: "99Z", checkIn: null }),
    ];
    expect(seatCounts(seatInfos(manifest({ rows })))).toEqual({
      arrived: 4,
      notArrived: 3,
      empty: 34,
    });
  });

  it("notArrived equals remaining(manifest)", () => {
    const m = manifest();
    expect(seatCounts(seatInfos(m)).notArrived).toBe(remaining(m));
  });
});
