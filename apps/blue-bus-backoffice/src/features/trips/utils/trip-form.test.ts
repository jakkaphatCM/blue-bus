import { describe, expect, it } from "vitest";
import {
  editFieldOf,
  editFormDefaults,
  timeChangeWarning,
  toCreateTripInput,
  toEditTripInput,
  tripFieldOf,
  tripFormSchema,
  tripInstants,
} from "./trip-form";
import { tripView } from "./test-trip";

const today = "2026-12-06";
const base = {
  routeId: "r1",
  date: "2026-12-08",
  departureTime: "20:00",
  arrivalTime: "05:30",
  busId: "b1",
  price: "650.00",
};

describe("tripInstants", () => {
  it("builds +07:00 instants, arriving the next day when arrival is not after departure", () => {
    expect(tripInstants("2026-12-08", "20:00", "05:30")).toEqual({
      departureAt: "2026-12-08T20:00:00+07:00",
      arrivalAt: "2026-12-09T05:30:00+07:00",
      nextDay: true,
    });
    expect(tripInstants("2026-12-08", "08:00", "10:30")?.arrivalAt).toBe(
      "2026-12-08T10:30:00+07:00",
    );
  });
  it("is null for a partial or equal pair", () => {
    expect(tripInstants("", "08:00", "10:00")).toBeNull();
    expect(tripInstants("2026-12-08", "08:00", "")).toBeNull();
    expect(tripInstants("2026-12-08", "08:00", "08:00")).toBeNull();
  });
  it("rolls month ends", () => {
    expect(tripInstants("2026-12-31", "23:00", "02:00")?.arrivalAt).toBe(
      "2027-01-01T02:00:00+07:00",
    );
  });
});

describe("tripFormSchema", () => {
  const schema = tripFormSchema(today);
  it("turns a valid form into the POST body", () => {
    const out = schema.parse(base);
    expect(toCreateTripInput(out)).toEqual({
      routeId: "r1",
      busId: "b1",
      departureAt: "2026-12-08T20:00:00+07:00",
      arrivalAt: "2026-12-09T05:30:00+07:00",
      price: "650.00",
    });
  });
  it("refuses a day before today, but not today", () => {
    expect(schema.safeParse({ ...base, date: "2026-12-05" }).success).toBe(false);
    expect(schema.safeParse({ ...base, date: today }).success).toBe(true);
  });
  const code = (v: object) => {
    const r = schema.safeParse(v);
    return r.success ? null : r.error.issues.map((i) => `${String(i.path[0])}:${i.message}`);
  };
  it("names the missing fields", () => {
    expect(code({ ...base, routeId: "", busId: "", price: "" })).toEqual([
      "routeId:REQUIRED",
      "busId:REQUIRED",
      "price:REQUIRED",
    ]);
  });
  it("refuses equal times and a bad price", () => {
    expect(code({ ...base, arrivalTime: "20:00" })).toEqual(["arrivalTime:SAME_TIME"]);
    expect(code({ ...base, price: "0" })).toEqual(["price:INVALID_PRICE"]);
    expect(code({ ...base, price: "1.234" })).toEqual(["price:INVALID_PRICE"]);
  });
});

describe("tripFieldOf", () => {
  it("places API fields on the form's fields", () => {
    expect(tripFieldOf("departureAt")).toBe("departureTime");
    expect(tripFieldOf("arrivalAt")).toBe("arrivalTime");
    expect(tripFieldOf("price")).toBe("price");
    expect(tripFieldOf("nope")).toBeNull();
  });
});

describe("editFormDefaults", () => {
  it("fills the route, bus, Bangkok date, times and price from the trip", () => {
    expect(editFormDefaults(tripView(), "b1")).toEqual({
      routeId: "r1",
      date: "2026-12-07",
      departureTime: "08:00",
      arrivalTime: "20:00",
      busId: "b1",
      price: "1000.00",
    });
  });
  it("reads the date in Bangkok, not UTC", () => {
    const v = tripView({
      departureAt: "2026-12-06T18:30:00Z",
      arrivalAt: "2026-12-07T04:00:00Z",
    });
    const d = editFormDefaults(v, "b1");
    expect(d.date).toBe("2026-12-07");
    expect(d.departureTime).toBe("01:30");
  });
});

describe("toEditTripInput", () => {
  it("sends +07:00 instants like create", () => {
    const out = tripFormSchema("2026-12-06").parse({ ...base, date: "2026-12-07" });
    expect(toEditTripInput(out)).toEqual(toCreateTripInput(out));
    expect(toEditTripInput(out).departureAt).toBe("2026-12-07T20:00:00+07:00");
  });
});

describe("timeChangeWarning", () => {
  const view = tripView();
  const same = { date: "2026-12-07", departureTime: "08:00", arrivalTime: "20:00" };
  it("counts sold plus pending-payment seats when a time changed", () => {
    expect(timeChangeWarning(view, { ...same, departureTime: "09:30" })).toBe(20);
    expect(timeChangeWarning(view, { ...same, arrivalTime: "21:00" })).toBe(20);
  });
  it("is null when nothing moved or no one is booked", () => {
    expect(timeChangeWarning(view, same)).toBeNull();
    const none = tripView({ seats: { ...view.seats, sold: 0, pendingPayment: 0 } });
    expect(timeChangeWarning(none, { ...same, departureTime: "09:30" })).toBeNull();
  });
  it("is null while the times are incomplete", () => {
    expect(timeChangeWarning(view, { ...same, departureTime: "" })).toBeNull();
  });
});

describe("editFieldOf", () => {
  it("puts a moved day under the date and other time errors under the departure", () => {
    expect(editFieldOf("departureAt", "DATE_MOVE_LOCKED")).toBe("date");
    expect(editFieldOf("departureAt", "BEFORE_HOLD_DEADLINE")).toBe("departureTime");
    expect(editFieldOf("departureAt", "RETURN_ORDER")).toBe("departureTime");
    expect(editFieldOf("busId", "FIELD_LOCKED")).toBe("busId");
    expect(editFieldOf("other", "X")).toBeNull();
  });
});
