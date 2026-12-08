import { describe, expect, it } from "vitest";
import { labelLegSeats } from "./leg-seats";

const format = (leg: string, seatNo: string) => `${leg}:${seatNo}`;

describe("labelLegSeats", () => {
  it("leaves one leg's seat bare", () => {
    expect(labelLegSeats(["10C"], format)).toEqual(["10C"]);
    expect(labelLegSeats([], format)).toEqual([]);
  });
  it("names the leg of each seat on a round trip, outbound first", () => {
    expect(labelLegSeats(["10C", "10C"], format)).toEqual(["outbound:10C", "return:10C"]);
  });
});
