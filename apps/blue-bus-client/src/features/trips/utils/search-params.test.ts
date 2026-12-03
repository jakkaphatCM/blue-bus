import { describe, expect, it } from "vitest";
import { parseSearchParams, searchFormSchema, toSearchUrl } from "./search-params";

const TODAY = "2026-12-03";

describe("parseSearchParams", () => {
  it("parses complete criteria and clamps pax to 1..6", () => {
    const params = new URLSearchParams("from=S1&to=S2&date=2026-12-03&pax=9");
    const { criteria, complete } = parseSearchParams(params, TODAY);
    expect(criteria).toEqual({ from: "S1", to: "S2", date: "2026-12-03", pax: 6 });
    expect(complete).toEqual({ from: "S1", to: "S2", date: "2026-12-03", pax: 6 });
    expect(
      parseSearchParams(new URLSearchParams("from=S1&to=S2&date=2026-12-03&pax=0"), TODAY).complete
        ?.pax,
    ).toBe(1);
  });

  it("defaults pax to 1 when it is missing or not a number", () => {
    expect(
      parseSearchParams(new URLSearchParams("from=S1&to=S2&date=2026-12-03"), TODAY).complete?.pax,
    ).toBe(1);
    expect(
      parseSearchParams(new URLSearchParams("from=S1&to=S2&date=2026-12-03&pax=abc"), TODAY)
        .complete?.pax,
    ).toBe(1);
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
  const base = { from: "S1", to: "S2", date: TODAY, pax: 1 };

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
    const result = searchFormSchema(TODAY).safeParse({ from: "", to: "", date: "", pax: 1 });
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
    expect(toSearchUrl({ from: "S1", to: "S2", date: "2026-12-03", pax: 2 })).toBe(
      "/trips?from=S1&to=S2&date=2026-12-03&pax=2",
    );
  });
});
