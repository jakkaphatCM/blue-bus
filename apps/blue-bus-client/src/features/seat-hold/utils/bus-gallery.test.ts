import { describe, expect, it } from "vitest";
import { clampIndex, settleViewer, stepIndex, viewerKey, visibleImages } from "./bus-gallery";

const IMAGES = [
  { id: "a", url: "http://img.test/a.jpg" },
  { id: "b", url: "http://img.test/b.jpg" },
  { id: "c", url: "http://img.test/c.jpg" },
];

describe("visibleImages", () => {
  it("drops images whose url failed to load", () => {
    expect(visibleImages(IMAGES, new Set(["http://img.test/b.jpg"]))).toEqual([
      { id: "a", url: "http://img.test/a.jpg" },
      { id: "c", url: "http://img.test/c.jpg" },
    ]);
  });

  it("keeps the list as is when nothing failed", () => {
    expect(visibleImages(IMAGES, new Set())).toEqual(IMAGES);
  });

  it("is empty when every image failed", () => {
    expect(visibleImages(IMAGES, new Set(IMAGES.map((i) => i.url)))).toEqual([]);
  });

  it("judges by url, so a replaced photo with the same id shows again", () => {
    const replaced = [{ id: "a", url: "http://img.test/a-v2.jpg" }];
    expect(visibleImages(replaced, new Set(["http://img.test/a.jpg"]))).toEqual(replaced);
  });
});

describe("stepIndex", () => {
  it("moves right and left with the arrow keys", () => {
    expect(stepIndex(0, 3, "ArrowRight")).toBe(1);
    expect(stepIndex(2, 3, "ArrowLeft")).toBe(1);
  });

  it("stops at the ends instead of wrapping", () => {
    expect(stepIndex(2, 3, "ArrowRight")).toBeNull();
    expect(stepIndex(0, 3, "ArrowLeft")).toBeNull();
  });

  it("ignores other keys", () => {
    expect(stepIndex(1, 3, "Enter")).toBeNull();
    expect(stepIndex(1, 3, "ArrowUp")).toBeNull();
  });
});

describe("clampIndex", () => {
  it("keeps the index inside the list after an image drops out", () => {
    expect(clampIndex(2, 2)).toBe(1);
    expect(clampIndex(1, 3)).toBe(1);
    expect(clampIndex(-1, 3)).toBe(0);
  });
});

describe("viewerKey", () => {
  it("moves with the arrows and closes on Escape", () => {
    expect(viewerKey(0, 3, "ArrowRight")).toEqual({ kind: "move", index: 1 });
    expect(viewerKey(2, 3, "ArrowLeft")).toEqual({ kind: "move", index: 1 });
    expect(viewerKey(1, 3, "Escape")).toEqual({ kind: "close" });
  });

  it("keeps working from the ends: the other arrow still moves, the blocked one does nothing", () => {
    expect(viewerKey(2, 3, "ArrowRight")).toBeNull();
    expect(viewerKey(2, 3, "ArrowLeft")).toEqual({ kind: "move", index: 1 });
    expect(viewerKey(0, 3, "ArrowLeft")).toBeNull();
    expect(viewerKey(0, 3, "ArrowRight")).toEqual({ kind: "move", index: 1 });
  });

  it("ignores other keys", () => {
    expect(viewerKey(1, 3, "Tab")).toBeNull();
  });
});

describe("settleViewer", () => {
  it("closes the viewer for good once no image is left", () => {
    expect(settleViewer(1, 0)).toBeNull();
  });

  it("keeps a closed viewer closed", () => {
    expect(settleViewer(null, 0)).toBeNull();
    expect(settleViewer(null, 3)).toBeNull();
  });

  it("keeps an open viewer while images are left", () => {
    expect(settleViewer(2, 3)).toBe(2);
  });
});
