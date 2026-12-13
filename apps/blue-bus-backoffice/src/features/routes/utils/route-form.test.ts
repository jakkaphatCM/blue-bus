import { describe, expect, it } from "vitest";
import { routeFormState } from "./route-form";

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
