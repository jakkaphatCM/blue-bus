import { describe, expect, it } from "vitest";
import type { CatalogueStatus } from "@/lib/catalogue-query";
import {
  routeFormSchema,
  routeFormState,
  routeHref,
  schedulesHref,
  routeSubmitErrors,
  stationOptions,
  withCurrentEnds,
} from "./route-form";

const station = (id: string) => ({ id });
const route = (id: string, originId: string, destinationId: string) => ({
  id,
  origin: { id: originId },
  destination: { id: destinationId },
});

const stations = [station("a"), station("b"), station("c")];
const routes = [route("r1", "a", "b"), route("r2", "c", "a")];

describe("routeFormState", () => {
  it("flags the same station as origin and destination", () => {
    expect(routeFormState(stations, "a", "a", routes)).toEqual({
      sameStation: true,
      exists: false,
      reverseExists: false,
    });
  });

  it("flags a pair that already exists", () => {
    expect(routeFormState(stations, "a", "b", routes)).toEqual({
      sameStation: false,
      exists: true,
      reverseExists: false,
    });
  });

  it("flags an existing reverse", () => {
    expect(routeFormState(stations, "a", "c", routes)).toEqual({
      sameStation: false,
      exists: false,
      reverseExists: true,
    });
  });

  it("flags nothing for a new pair with no reverse", () => {
    expect(routeFormState(stations, "b", "c", routes)).toEqual({
      sameStation: false,
      exists: false,
      reverseExists: false,
    });
  });

  it("flags nothing until both stations are picked", () => {
    const none = { sameStation: false, exists: false, reverseExists: false };
    expect(routeFormState(stations, "a", null, routes)).toEqual(none);
    expect(routeFormState(stations, null, null, routes)).toEqual(none);
  });

  it("ignores a station that is not in the pickable list", () => {
    expect(routeFormState([station("a")], "a", "b", routes)).toEqual({
      sameStation: false,
      exists: false,
      reverseExists: false,
    });
  });

  it("does not count the route being edited as an existing pair", () => {
    expect(routeFormState(stations, "a", "b", routes, "r1").exists).toBe(false);
    expect(routeFormState(stations, "b", "a", routes, "r1").reverseExists).toBe(false);
  });
});

const ref = (id: string, nameTh: string, province: string, status: CatalogueStatus = "active") => ({
  id,
  nameTh,
  nameEn: null,
  province,
  provinceEn: null,
  address: "ถนน",
  status,
  activeRouteCount: 0,
});

describe("stationOptions in en", () => {
  it("groups under the English province and falls back to Thai without one", () => {
    const options = stationOptions(
      [
        { ...ref("s1", "อาเขต", "เชียงใหม่"), provinceEn: "Chiang Mai", nameEn: "Arcade" },
        ref("s2", "ก", "เมืองพัทยา"),
      ],
      "en",
    );
    expect(options.map((o) => [o.label, o.group])).toEqual([
      ["Chiang Mai (Arcade)", "Chiang Mai"],
      ["เมืองพัทยา (ก)", "เมืองพัทยา"],
    ]);
  });
});

describe("stationOptions", () => {
  it("lists the active stations only, by province then name, each labelled with its province", () => {
    const options = stationOptions(
      [
        ref("s1", "อาเขต", "เชียงใหม่"),
        ref("s2", "หมอชิต 2", "กรุงเทพมหานคร"),
        ref("s3", "เอกมัย", "กรุงเทพมหานคร"),
        ref("s4", "เก่า", "กรุงเทพมหานคร", "inactive"),
      ],
      "th",
    );
    expect(options).toEqual([
      { value: "s2", label: "กรุงเทพมหานคร (หมอชิต 2)", group: "กรุงเทพมหานคร" },
      { value: "s3", label: "กรุงเทพมหานคร (เอกมัย)", group: "กรุงเทพมหานคร" },
      { value: "s1", label: "เชียงใหม่ (อาเขต)", group: "เชียงใหม่" },
    ]);
  });
});

describe("routeFormSchema", () => {
  it("requires both stations", () => {
    const result = routeFormSchema.safeParse({ originId: "", destinationId: "" });
    expect(result.success).toBe(false);
    expect(result.error?.issues.map((i) => [i.path[0], i.message])).toEqual([
      ["originId", "REQUIRED"],
      ["destinationId", "REQUIRED"],
    ]);
  });
});

const apiError = (code: string, fields: { field: string; code: string }[]) => ({
  status: 409,
  code,

  fields,
});

describe("routeSubmitErrors", () => {
  it("puts ROUTE_EXISTS under the destination", () => {
    expect(
      routeSubmitErrors(
        apiError("ROUTE_EXISTS", [{ field: "destinationId", code: "ROUTE_EXISTS" }]),
      ),
    ).toEqual({ fields: { destinationId: "ROUTE_EXISTS" }, rootCode: null });
  });

  it("puts an inactive station under its picker", () => {
    expect(
      routeSubmitErrors(
        apiError("ROUTE_STATION_INACTIVE", [{ field: "originId", code: "STATION_INACTIVE" }]),
      ),
    ).toEqual({ fields: { originId: "STATION_INACTIVE" }, rootCode: null });
  });

  it("shows an error without a picker in the alert", () => {
    expect(
      routeSubmitErrors(
        apiError("ROUTE_STATIONS_LOCKED", [{ field: "route", code: "CATALOGUE_BLOCKED" }]),
      ),
    ).toEqual({ fields: {}, rootCode: "ROUTE_STATIONS_LOCKED" });
    expect(routeSubmitErrors({ ...apiError("NETWORK", []), status: 0 }).rootCode).toBe("NETWORK");
  });
});

describe("routeHref", () => {
  it("opens the new route's page", () => {
    expect(routeHref("01JROUTE")).toBe("/admin/routes/01JROUTE");
  });
});

describe("withCurrentEnds", () => {
  const arcade = ref("s1", "อาเขต", "เชียงใหม่");
  const moChit = ref("s2", "หมอชิต 2", "กรุงเทพมหานคร");
  const active = [arcade, moChit];
  const closedEnd = {
    id: "s9",
    nameTh: "เก่า",
    nameEn: null,
    province: "ลำปาง",
    provinceEn: null,
    address: "ถนน",
  };

  it("adds an inactive current end missing from the active list, flagged as the current value", () => {
    const list = withCurrentEnds(active, [moChit, closedEnd]);
    expect(list.map((s) => [s.id, s.status, s.current ?? false])).toEqual([
      ["s1", "active", false],
      ["s2", "active", false],
      ["s9", "inactive", true],
    ]);
  });

  it("keeps the active list as it is when both ends are active", () => {
    expect(withCurrentEnds(active, [arcade, moChit])).toEqual(active);
  });

  it("lets the duplicate check see the inactive current end", () => {
    const list = withCurrentEnds(active, [closedEnd, arcade]);
    expect(
      routeFormState(list, "s9", "s1", [route("r1", "s9", "s1"), route("r2", "s1", "s9")], "r1"),
    ).toEqual({ sameStation: false, exists: false, reverseExists: true });
  });

  it("is picked and labelled inactive in the options", () => {
    const options = stationOptions(withCurrentEnds(active, [closedEnd]), "th", "(ปิดใช้งาน)");
    expect(options).toContainEqual({
      value: "s9",
      label: "ลำปาง (เก่า) (ปิดใช้งาน)",
      group: "ลำปาง",
    });
  });
});

describe("schedulesHref", () => {
  it("opens the timetable at the route's origin province", () => {
    expect(schedulesHref("กรุงเทพมหานคร")).toBe(
      `/admin/schedules?province=${encodeURIComponent("กรุงเทพมหานคร")}`,
    );
  });
});
