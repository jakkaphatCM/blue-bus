import { describe, expect, it } from "vitest";
import { catalogueQueryHref, parseCatalogueQuery } from "./catalogue-query";

describe("parseCatalogueQuery", () => {
  it("defaults to the active tab and no search", () => {
    expect(parseCatalogueQuery({})).toEqual({ q: "", status: "active" });
  });

  it("keeps the inactive tab", () => {
    expect(parseCatalogueQuery({ status: "inactive" })).toEqual({ q: "", status: "inactive" });
  });

  it("reads an unknown status as active", () => {
    expect(parseCatalogueQuery({ status: "bogus" }).status).toBe("active");
  });

  it("trims the search", () => {
    expect(parseCatalogueQuery({ q: "  หมอชิต  " }).q).toBe("หมอชิต");
  });

  it("cuts a long search to 100 characters, counting code points", () => {
    const q = parseCatalogueQuery({ q: "ก".repeat(150) }).q;
    expect(Array.from(q)).toHaveLength(100);
    const emoji = parseCatalogueQuery({ q: "😀".repeat(101) }).q;
    expect(Array.from(emoji)).toHaveLength(100);
  });

  it("reads the bus type, leaving it out when absent or unknown", () => {
    expect(parseCatalogueQuery({ type: "vip" })).toEqual({ q: "", status: "active", type: "vip" });
    expect(parseCatalogueQuery({ type: "standard" }).type).toBe("standard");
    expect("type" in parseCatalogueQuery({})).toBe(false);
    expect("type" in parseCatalogueQuery({ type: "luxury" })).toBe(false);
  });
});

describe("catalogueQueryHref", () => {
  it("omits the defaults", () => {
    expect(catalogueQueryHref("/admin/stations", { q: "", status: "active" })).toBe(
      "/admin/stations",
    );
  });

  it("keeps the inactive tab and encodes a Thai search", () => {
    expect(catalogueQueryHref("/admin/routes", { q: "เชียงใหม่", status: "inactive" })).toBe(
      `/admin/routes?q=${encodeURIComponent("เชียงใหม่")}&status=inactive`,
    );
  });

  it("drops a search that is only spaces", () => {
    expect(catalogueQueryHref("/admin/stations", { q: "   ", status: "active" })).toBe(
      "/admin/stations",
    );
  });

  it("keeps the bus type next to the search and the tab", () => {
    expect(catalogueQueryHref("/admin/buses", { q: "11", status: "inactive", type: "vip" })).toBe(
      "/admin/buses?q=11&status=inactive&type=vip",
    );
    expect(catalogueQueryHref("/admin/buses", { q: "", status: "active", type: "standard" })).toBe(
      "/admin/buses?type=standard",
    );
  });
});
