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

const KEY = "bluebus.checkout-draft";
const T0 = 1_000_000;
const HOUR = 60 * 60 * 1000;
const U1 = "U1";

function storedDraft(): Record<string, unknown> {
  return JSON.parse(store.get(KEY) ?? "null") as Record<string, unknown>;
}

describe("draft storage", () => {
  it("loads the saved values and hold for the same trip", () => {
    saveDraft(holdFixture("T1"), valuesFixture(), U1, T0);
    const draft = loadDraft({ userId: U1, tripId: "T1", now: T0 + 1000 });
    expect(draft?.values).toEqual(valuesFixture());
    expect(draft?.hold.id).toBe("H1");
    expect(draft?.tripId).toBe("T1");
  });

  it("ignores a draft for another trip", () => {
    saveDraft(holdFixture("T1"), valuesFixture(), U1, T0);
    expect(loadDraft({ userId: U1, tripId: "T2", now: T0 })).toBeNull();
  });

  it("loads the draft of any trip when no trip is given", () => {
    saveDraft(holdFixture("T1"), valuesFixture(), U1, T0);
    expect(loadDraft({ userId: U1, now: T0 })?.tripId).toBe("T1");
  });

  it("ignores a draft saved by another user", () => {
    saveDraft(holdFixture("T1"), valuesFixture(), U1, T0);
    expect(loadDraft({ userId: "U2", tripId: "T1", now: T0 })).toBeNull();
    expect(loadDraft({ userId: "U2", now: T0 })).toBeNull();
  });

  it("ignores a draft without a user", () => {
    saveDraft(holdFixture("T1"), valuesFixture(), U1, T0);
    const draft = storedDraft();
    delete draft.userId;
    store.set(KEY, JSON.stringify(draft));
    expect(loadDraft({ userId: U1, tripId: "T1", now: T0 })).toBeNull();
  });

  it("ignores a draft older than 60 minutes", () => {
    saveDraft(holdFixture("T1"), valuesFixture(), U1, T0);
    expect(loadDraft({ userId: U1, tripId: "T1", now: T0 + HOUR })).not.toBeNull();
    expect(loadDraft({ userId: U1, tripId: "T1", now: T0 + HOUR + 1 })).toBeNull();
  });

  it("ignores invalid JSON", () => {
    store.set(KEY, "{nope");
    expect(loadDraft({ userId: U1, tripId: "T1", now: T0 })).toBeNull();
  });

  it("ignores a draft whose hold legs are not a list", () => {
    saveDraft(holdFixture("T1"), valuesFixture(), U1, T0);
    const draft = storedDraft();
    store.set(KEY, JSON.stringify({ ...draft, hold: { ...(draft.hold as object), legs: "x" } }));
    expect(loadDraft({ userId: U1, tripId: "T1", now: T0 })).toBeNull();
  });

  it("ignores a draft whose passengers are not a list", () => {
    saveDraft(holdFixture("T1"), valuesFixture(), U1, T0);
    const draft = storedDraft();
    const values = { ...(draft.values as object), passengers: { 0: "x" } };
    store.set(KEY, JSON.stringify({ ...draft, values }));
    expect(loadDraft({ userId: U1, tripId: "T1", now: T0 })).toBeNull();
  });

  it("ignores a draft without a contact", () => {
    saveDraft(holdFixture("T1"), valuesFixture(), U1, T0);
    const draft = storedDraft();
    const values = { ...(draft.values as object), contact: null };
    store.set(KEY, JSON.stringify({ ...draft, values }));
    expect(loadDraft({ userId: U1, tripId: "T1", now: T0 })).toBeNull();
  });

  it("ignores a draft with an empty passenger", () => {
    saveDraft(holdFixture("T1"), valuesFixture(), U1, T0);
    const draft = storedDraft();
    store.set(
      KEY,
      JSON.stringify({ ...draft, values: { ...(draft.values as object), passengers: [{}] } }),
    );
    expect(loadDraft({ userId: U1, tripId: "T1", now: T0 })).toBeNull();
  });

  it("ignores a draft with an empty contact", () => {
    saveDraft(holdFixture("T1"), valuesFixture(), U1, T0);
    const draft = storedDraft();
    store.set(
      KEY,
      JSON.stringify({ ...draft, values: { ...(draft.values as object), contact: {} } }),
    );
    expect(loadDraft({ userId: U1, tripId: "T1", now: T0 })).toBeNull();
  });

  it("ignores a draft whose trip lacks what the expired view reads", () => {
    saveDraft(holdFixture("T1"), valuesFixture(), U1, T0);
    const draft = storedDraft() as { hold: { legs: { trip: Record<string, unknown> }[] } };
    const trip = draft.hold.legs[0]?.trip;
    if (!trip) throw new Error("fixture has no leg");
    delete trip.origin;
    store.set(KEY, JSON.stringify(draft));
    expect(loadDraft({ userId: U1, tripId: "T1", now: T0 })).toBeNull();
  });

  it("ignores a draft with an unknown document type", () => {
    saveDraft(holdFixture("T1"), valuesFixture(), U1, T0);
    const draft = storedDraft() as { values: { passengers: Record<string, unknown>[] } };
    const first = draft.values.passengers[0];
    if (!first) throw new Error("fixture has no passenger");
    first.idType = "driving_licence";
    store.set(KEY, JSON.stringify(draft));
    expect(loadDraft({ userId: U1, tripId: "T1", now: T0 })).toBeNull();
  });

  it("ignores a stored value that is not an object", () => {
    store.set(KEY, "42");
    expect(loadDraft({ userId: U1, now: T0 })).toBeNull();
  });

  it("clears the draft", () => {
    saveDraft(holdFixture("T1"), valuesFixture(), U1, T0);
    clearDraft();
    expect(loadDraft({ userId: U1, tripId: "T1", now: T0 })).toBeNull();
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
    saveDraft(holdFixture("T1", ["2C", "2D"]), valuesFixture(), U1, T0);
    const draft = loadDraft({ userId: U1, tripId: "T1", now: T0 });
    expect(draft && reholdVariables(draft)).toEqual({ tripId: "T1", seatNos: ["2C", "2D"] });
  });
});
