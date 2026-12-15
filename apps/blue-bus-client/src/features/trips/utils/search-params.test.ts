import { describe, expect, it } from "vitest";
import {
  defaultReturnDate,
  followReturnDate,
  parseSearchParams,
  returnErrorResolved,
  searchFormSchema,
  queryString,
  toSearchUrl,
  withOut,
} from "./search-params";

const TODAY = "2026-12-03";

describe("parseSearchParams", () => {
  it("parses complete criteria", () => {
    const params = new URLSearchParams("from=S1&to=S2&date=2026-12-03");
    const { criteria, complete } = parseSearchParams(params, TODAY);
    expect(criteria).toEqual({ from: "S1", to: "S2", date: "2026-12-03" });
    expect(complete).toEqual({ from: "S1", to: "S2", date: "2026-12-03" });
  });

  it("ignores a legacy pax param, so old links still work", () => {
    const params = new URLSearchParams("from=S1&to=S2&date=2026-12-03&pax=3");
    const { criteria, complete } = parseSearchParams(params, TODAY);
    expect(criteria).toEqual({ from: "S1", to: "S2", date: "2026-12-03" });
    expect(complete).toEqual({ from: "S1", to: "S2", date: "2026-12-03" });
  });

  it("is incomplete when a field is missing, equal or in the past", () => {
    expect(
      parseSearchParams(new URLSearchParams("from=S1&date=2026-12-03"), TODAY).complete,
    ).toBeNull();
    expect(
      parseSearchParams(new URLSearchParams("from=S1&to=S1&date=2026-12-03"), TODAY).complete,
    ).toBeNull();
    expect(
      parseSearchParams(new URLSearchParams("from=S1&to=S2&date=2026-12-02"), TODAY).complete,
    ).toBeNull();
    expect(
      parseSearchParams(new URLSearchParams("from=S1&to=S2&date=soon"), TODAY).complete,
    ).toBeNull();
  });

  it("is incomplete when the date matches the pattern but is not a real day", () => {
    expect(
      parseSearchParams(new URLSearchParams("from=S1&to=S2&date=2026-13-45"), TODAY).complete,
    ).toBeNull();
    expect(
      parseSearchParams(new URLSearchParams("from=S1&to=S2&date=2027-02-30"), TODAY).complete,
    ).toBeNull();
  });
});

describe("searchFormSchema", () => {
  const base = { from: "S1", to: "S2", date: TODAY };

  it("rejects the same origin and destination on the destination field", () => {
    const result = searchFormSchema(TODAY).safeParse({ ...base, to: "S1" });
    expect(result.success).toBe(false);
    const issue = result.error?.issues[0];
    expect(issue?.path).toEqual(["to"]);
    expect(issue?.message).toBe("SAME_AS_ORIGIN");
  });

  it("rejects a date before today in Bangkok", () => {
    const result = searchFormSchema(TODAY).safeParse({ ...base, date: "2026-12-02" });
    expect(result.error?.issues[0]?.path).toEqual(["date"]);
    expect(result.error?.issues[0]?.message).toBe("DATE_IN_PAST");
  });

  it("rejects a date key that is not a real day as an invalid value", () => {
    const result = searchFormSchema(TODAY).safeParse({ ...base, date: "2026-13-45" });
    expect(result.error?.issues[0]?.path).toEqual(["date"]);
    expect(result.error?.issues[0]?.message).toBe("INVALID_VALUE");
  });

  it("requires from, to and date", () => {
    const result = searchFormSchema(TODAY).safeParse({ from: "", to: "", date: "" });
    const issues = result.error?.issues.map((i) => [i.path[0], i.message]);
    expect(issues).toEqual([
      ["from", "REQUIRED"],
      ["to", "REQUIRED"],
      ["date", "REQUIRED"],
    ]);
  });

  it("accepts valid criteria", () => {
    expect(searchFormSchema(TODAY).safeParse(base).success).toBe(true);
  });
});

describe("toSearchUrl", () => {
  it("builds the results url from criteria", () => {
    expect(toSearchUrl({ from: "S1", to: "S2", date: "2026-12-03" })).toBe(
      "/trips?from=S1&to=S2&date=2026-12-03",
    );
  });
});

describe("round trip search", () => {
  const round = { from: "S1", to: "S2", date: "2026-12-11", tripType: "round" as const };
  const issuesOf = (value: object) =>
    searchFormSchema("2026-12-08")
      .safeParse(value)
      .error?.issues.map((i) => [i.path[0], i.message]);

  it("requires a return date for a round trip", () => {
    expect(issuesOf({ ...round, returnDate: "" })).toEqual([["returnDate", "REQUIRED"]]);
  });

  it("rejects a return date that is not a real day", () => {
    expect(issuesOf({ ...round, returnDate: "2026-13-45" })).toEqual([
      ["returnDate", "INVALID_VALUE"],
    ]);
  });

  it("rejects a return before the departure and accepts the same day", () => {
    expect(issuesOf({ ...round, returnDate: "2026-12-09" })).toEqual([
      ["returnDate", "RETURN_BEFORE_DEPART"],
    ]);
    expect(issuesOf({ ...round, returnDate: "2026-12-11" })).toBeUndefined();
  });

  it("ignores the return date for a one-way trip", () => {
    for (const returnDate of ["", "2026-12-01", "junk"]) {
      expect(issuesOf({ ...round, tripType: "one-way", returnDate })).toBeUndefined();
    }
  });

  it("reads return and out from the url", () => {
    const p = new URLSearchParams("from=a&to=b&date=2026-12-11&return=2026-12-13&out=T1");
    const r = parseSearchParams(p, "2026-12-08");
    expect(r.complete).toEqual({
      from: "a",
      to: "b",
      date: "2026-12-11",
      returnDate: "2026-12-13",
    });
    expect(r.outId).toBe("T1");
  });

  it("is incomplete when return is before date, and keeps it for the form", () => {
    const p = new URLSearchParams("from=a&to=b&date=2026-12-11&return=2026-12-09");
    const r = parseSearchParams(p, "2026-12-08");
    expect(r.complete).toBeNull();
    expect(r.criteria.returnDate).toBe("2026-12-09");
  });

  it("ignores out without return", () => {
    const p = new URLSearchParams("from=a&to=b&date=2026-12-11&out=T1");
    expect(parseSearchParams(p, "2026-12-08").outId).toBeNull();
  });

  it("writes return and out into the url, and nothing for one-way", () => {
    const url = toSearchUrl(
      { from: "a", to: "b", date: "2026-12-11", returnDate: "2026-12-13" },
      "T1",
    );
    expect(url).toContain("return=2026-12-13");
    expect(url).toContain("out=T1");
    expect(toSearchUrl({ from: "S1", to: "S2", date: "2026-12-03" })).toBe(
      "/trips?from=S1&to=S2&date=2026-12-03",
    );
  });
});

describe("returnErrorResolved", () => {
  it("ends a stale before-departure error once departure is on or before the return", () => {
    expect(returnErrorResolved("2026-12-10", "2026-12-12", "RETURN_BEFORE_DEPART")).toBe(true);
    expect(returnErrorResolved("2026-12-12", "2026-12-12", "RETURN_BEFORE_DEPART")).toBe(true);
  });

  it("keeps it while departure is still after the return", () => {
    expect(returnErrorResolved("2026-12-13", "2026-12-12", "RETURN_BEFORE_DEPART")).toBe(false);
  });

  it("never ends another error, or with no return date", () => {
    expect(returnErrorResolved("2026-12-10", "2026-12-12", "REQUIRED")).toBe(false);
    expect(returnErrorResolved("2026-12-10", "", "RETURN_BEFORE_DEPART")).toBe(false);
    expect(returnErrorResolved("2026-12-10", "2026-12-12", undefined)).toBe(false);
  });
});

describe("defaultReturnDate", () => {
  it("is the day after the departure date", () => {
    expect(defaultReturnDate("2026-12-08", TODAY)).toBe("2026-12-09");
  });

  it("crosses a month and a year", () => {
    expect(defaultReturnDate("2026-12-31", TODAY)).toBe("2027-01-01");
  });

  it("falls back to the day after today when the departure date is empty or invalid", () => {
    expect(defaultReturnDate("", TODAY)).toBe("2026-12-04");
    expect(defaultReturnDate("2026-13-45", TODAY)).toBe("2026-12-04");
  });
});

describe("followReturnDate", () => {
  it("fills an empty return with the day after the new departure", () => {
    expect(followReturnDate("2026-12-08", "2026-12-10", "", TODAY)).toBe("2026-12-11");
  });

  it("moves a return still at the prefilled day after the old departure", () => {
    expect(followReturnDate("2026-12-08", "2026-12-10", "2026-12-09", TODAY)).toBe("2026-12-11");
  });

  it("keeps a return the user picked", () => {
    expect(followReturnDate("2026-12-08", "2026-12-10", "2026-12-15", TODAY)).toBeNull();
    expect(followReturnDate("2026-12-08", "2026-12-20", "2026-12-15", TODAY)).toBeNull();
  });
});

describe("withOut", () => {
  const params = () =>
    new URLSearchParams("from=A&to=B&date=D&return=R&sort=price-asc&rtime=night");
  it("withOut keeps filter params", () => {
    const url = withOut(params(), "T1");
    expect(url.startsWith("/trips?")).toBe(true);
    const next = new URLSearchParams(url.slice("/trips?".length));
    expect(next.get("out")).toBe("T1");
    expect(next.get("sort")).toBe("price-asc");
    expect(next.get("rtime")).toBe("night");
    expect(next.get("from")).toBe("A");
  });
  it("removes out with null and keeps the rest", () => {
    const url = withOut(new URLSearchParams(`${params().toString()}&out=T1`), null);
    const next = new URLSearchParams(url.slice("/trips?".length));
    expect(next.has("out")).toBe(false);
    expect(next.get("sort")).toBe("price-asc");
    expect(next.get("rtime")).toBe("night");
    expect(next.get("return")).toBe("R");
  });
  it("does not change the params it was given", () => {
    const given = params();
    withOut(given, "T1");
    expect(given.has("out")).toBe(false);
  });
});

describe("queryString", () => {
  it("writes list commas unencoded and keeps other encoding", () => {
    const p = new URLSearchParams();
    p.set("time", "morning,evening");
    p.set("q", "a b&c");
    expect(queryString(p)).toBe("time=morning,evening&q=a+b%26c");
  });
  it("withOut keeps the comma readable", () => {
    expect(withOut(new URLSearchParams("time=morning,evening"), "T1")).toBe(
      "/trips?time=morning,evening&out=T1",
    );
  });
});
