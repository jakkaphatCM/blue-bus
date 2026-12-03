import { beforeEach, describe, expect, it } from "vitest";
import {
  clearDraft,
  fitDraftToSeats,
  loadDraft,
  reholdVariables,
  saveDraft,
} from "./draft-storage";
import { holdFixture, valuesFixture } from "./test-fixtures";

const store = new Map<string, string>();
const stub = {
  getItem: (k: string) => store.get(k) ?? null,
  setItem: (k: string, v: string) => void store.set(k, v),
  removeItem: (k: string) => void store.delete(k),
};

beforeEach(() => {
  store.clear();
  Object.defineProperty(globalThis, "sessionStorage", { value: stub, configurable: true });
});

const T0 = 1_000_000;
const HOUR = 60 * 60 * 1000;

describe("draft storage", () => {
  it("loads the saved values and hold for the same trip", () => {
    saveDraft(holdFixture("T1"), valuesFixture(), T0);
    const draft = loadDraft("T1", T0 + 1000);
    expect(draft?.values).toEqual(valuesFixture());
    expect(draft?.hold.id).toBe("H1");
    expect(draft?.tripId).toBe("T1");
  });

  it("ignores a draft for another trip", () => {
    saveDraft(holdFixture("T1"), valuesFixture(), T0);
    expect(loadDraft("T2", T0)).toBeNull();
  });

  it("ignores a draft older than 60 minutes", () => {
    saveDraft(holdFixture("T1"), valuesFixture(), T0);
    expect(loadDraft("T1", T0 + HOUR)).not.toBeNull();
    expect(loadDraft("T1", T0 + HOUR + 1)).toBeNull();
  });

  it("ignores invalid JSON", () => {
    store.set("bluebus.checkout-draft", "{nope");
    expect(loadDraft("T1", T0)).toBeNull();
  });

  it("clears the draft", () => {
    saveDraft(holdFixture("T1"), valuesFixture(), T0);
    clearDraft();
    expect(loadDraft("T1", T0)).toBeNull();
  });

  it("fits passengers to the seat count and keeps the contact", () => {
    const values = valuesFixture();
    const fewer = fitDraftToSeats(values, 1);
    expect(fewer.passengers).toEqual([values.passengers[0]]);
    const more = fitDraftToSeats(values, 3);
    expect(more.passengers).toHaveLength(3);
    expect(more.passengers[2]).toEqual({ fullName: "", idType: "national_id", idNumber: "" });
    expect(more.contact).toEqual(values.contact);
  });

  it("derives the re-hold from the first leg", () => {
    saveDraft(holdFixture("T1", ["2C", "2D"]), valuesFixture(), T0);
    const draft = loadDraft("T1", T0);
    expect(draft && reholdVariables(draft)).toEqual({ tripId: "T1", seatNos: ["2C", "2D"] });
  });
});
