import { describe, expect, it } from "vitest";
import type { ApiError } from "@/lib/api-error";
import type { StationDetail } from "../types";
import { provinceLabel } from "./provinces";
import {
  filterProvinces,
  provinceOptions,
  stationFormDefaults,
  stationFormSchema,
  stationSubmitErrors,
  stationUpdateBody,
} from "./station-form";

const station: StationDetail = {
  id: "st1",
  nameTh: "หมอชิต 2",
  nameEn: "Mo Chit 2",
  province: "กรุงเทพมหานคร",
  provinceEn: "Bangkok",
  address: "999 ถนนกำแพงเพชร 2",
  status: "active",
  activeRouteCount: 0,
  routes: [],
  deactivate: { allowed: true, reason: null, activeRouteCount: 0 },
  delete: { allowed: true, reason: null, routeCount: 0, homeStaff: [] },
};

function issues(values: Record<string, string>, currentProvince?: string) {
  const result = stationFormSchema(currentProvince).safeParse(values);
  if (result.success) return {};
  return Object.fromEntries(result.error.issues.map((i) => [String(i.path[0]), i.message]));
}

describe("stationFormSchema", () => {
  it("requires the Thai name, the province and the address, but not the English name", () => {
    expect(issues({ nameTh: "  ", nameEn: "", province: "", address: " " })).toEqual({
      nameTh: "REQUIRED",
      province: "REQUIRED",
      address: "REQUIRED",
    });
  });

  it("caps the names at 100 and the address at 500 characters, counting code points", () => {
    expect(
      issues({
        nameTh: "ก".repeat(101),
        nameEn: "M".repeat(101),
        province: "ชลบุรี",
        address: "😀".repeat(501),
      }),
    ).toEqual({ nameTh: "TOO_LONG", nameEn: "TOO_LONG", address: "TOO_LONG" });
    expect(
      issues({
        nameTh: "ก".repeat(100),
        nameEn: "",
        province: "ชลบุรี",
        address: "😀".repeat(500),
      }),
    ).toEqual({});
  });

  it("refuses a province outside the list", () => {
    expect(issues({ nameTh: "พัทยา", nameEn: "", province: "พัทยา", address: "x" })).toEqual({
      province: "INVALID_VALUE",
    });
  });

  it("accepts the station's own province even when it is outside the list", () => {
    expect(
      issues({ nameTh: "พัทยา", nameEn: "", province: "เมืองพัทยา", address: "x" }, "เมืองพัทยา"),
    ).toEqual({});
  });

  it("trims every field", () => {
    const parsed = stationFormSchema().parse({
      nameTh: " พัทยา ",
      nameEn: " Pattaya ",
      province: "ชลบุรี",
      address: " ถนนสุขุมวิท ",
    });
    expect(parsed).toEqual({
      nameTh: "พัทยา",
      nameEn: "Pattaya",
      province: "ชลบุรี",
      address: "ถนนสุขุมวิท",
    });
  });
});

describe("filterProvinces", () => {
  it("keeps the provinces that contain the typed text", () => {
    expect(filterProvinces(["เชียงใหม่", "เชียงราย", "ชลบุรี"], " เชียง ")).toEqual([
      "เชียงใหม่",
      "เชียงราย",
    ]);
  });

  it("keeps every province when nothing is typed", () => {
    expect(filterProvinces(["เชียงใหม่", "ชลบุรี"], "")).toEqual(["เชียงใหม่", "ชลบุรี"]);
  });
});

describe("provinceOptions", () => {
  it("is the 77 provinces", () => {
    expect(provinceOptions()).toHaveLength(77);
    expect(provinceOptions("ชลบุรี")).toHaveLength(77);
  });

  it("puts a current province outside the list first", () => {
    const options = provinceOptions("เมืองพัทยา");
    expect(options[0]).toBe("เมืองพัทยา");
    expect(options).toHaveLength(78);
  });

  it("sorts English by the English name, Thai unchanged", () => {
    const en = provinceOptions(undefined, "en").map((p) => provinceLabel(p, "en"));
    expect(en).toEqual([...en].sort((a, b) => a.localeCompare(b, "en")));
    expect(en[0]).toBe("Amnat Charoen");
    const th = provinceOptions(undefined, "th");
    expect(th[0]).toBe("กรุงเทพมหานคร");
    expect(th[1]).toBe("กระบี่");
  });

  it("keeps a legacy current province first in English too", () => {
    expect(provinceOptions("เมืองพัทยา", "en")[0]).toBe("เมืองพัทยา");
  });
});

describe("stationFormDefaults", () => {
  it("is empty for a new station", () => {
    expect(stationFormDefaults()).toEqual({ nameTh: "", nameEn: "", province: "", address: "" });
  });

  it("prefills an existing station, a missing English name as empty", () => {
    expect(stationFormDefaults({ ...station, nameEn: null })).toEqual({
      nameTh: "หมอชิต 2",
      nameEn: "",
      province: "กรุงเทพมหานคร",
      address: "999 ถนนกำแพงเพชร 2",
    });
  });
});

describe("stationUpdateBody", () => {
  const same = {
    nameTh: "หมอชิต 2",
    nameEn: "Mo Chit 2",
    province: "กรุงเทพมหานคร",
    address: "999 ถนนกำแพงเพชร 2",
  };

  it("is empty when nothing changed", () => {
    expect(stationUpdateBody(station, same)).toEqual({});
  });

  it("sends only the changed fields", () => {
    expect(stationUpdateBody(station, { ...same, address: "ถนนใหม่" })).toEqual({
      address: "ถนนใหม่",
    });
  });

  it("clears the English name with null", () => {
    expect(stationUpdateBody(station, { ...same, nameEn: "" })).toEqual({ nameEn: null });
    expect(stationUpdateBody({ ...station, nameEn: null }, { ...same, nameEn: "" })).toEqual({});
  });
});

describe("stationSubmitErrors", () => {
  it("puts STATION_NAME_TAKEN under the named field", () => {
    const error: ApiError = {
      status: 409,
      code: "STATION_NAME_TAKEN",
      fields: [{ field: "nameEn", code: "NAME_TAKEN" }],
    };
    expect(stationSubmitErrors(error)).toEqual({
      fields: { nameEn: "NAME_TAKEN" },
      rootCode: null,
    });
  });

  it("puts validation errors under their fields", () => {
    const error: ApiError = {
      status: 400,
      code: "VALIDATION_FAILED",
      fields: [
        { field: "province", code: "INVALID_VALUE" },
        { field: "address", code: "TOO_LONG", params: { max: 500 } },
      ],
    };
    expect(stationSubmitErrors(error)).toEqual({
      fields: { province: "INVALID_VALUE", address: "TOO_LONG" },
      rootCode: null,
    });
  });

  it("shows any other error in the dialog's alert", () => {
    expect(stationSubmitErrors({ status: 404, code: "STATION_NOT_FOUND", fields: [] })).toEqual({
      fields: {},
      rootCode: "STATION_NOT_FOUND",
    });
    expect(stationSubmitErrors({ status: 0, code: "INTERNAL_SERVER_ERROR", fields: [] })).toEqual({
      fields: {},
      rootCode: "INTERNAL_SERVER_ERROR",
    });
  });
});
