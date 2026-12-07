import { QueryClient } from "@tanstack/react-query";
import { describe, expect, it } from "vitest";
import { forgetDeletedTrip } from "./forget-deleted-trip";
import { tripsKeys } from "./keys";

describe("forgetDeletedTrip", () => {
  it("drops the trip's own queries and invalidates the rest", async () => {
    const qc = new QueryClient();
    const day = tripsKeys.day({ date: "2026-12-07" });
    qc.setQueryData(tripsKeys.detail("t1"), { id: "t1" });
    qc.setQueryData(tripsKeys.cancelPreview("t1"), { paid: 0 });
    qc.setQueryData(tripsKeys.detail("t2"), { id: "t2" });
    qc.setQueryData(day, []);

    await forgetDeletedTrip(qc, "t1");

    expect(qc.getQueryData(tripsKeys.detail("t1"))).toBeUndefined();
    expect(qc.getQueryData(tripsKeys.cancelPreview("t1"))).toBeUndefined();
    expect(qc.getQueryData(tripsKeys.detail("t2"))).toEqual({ id: "t2" });
    expect(qc.getQueryState(day)?.isInvalidated).toBe(true);
  });
});
