import { describe, expect, it } from "vitest";
import { schedulesHref } from "./view-switch";

describe("schedulesHref", () => {
  it("carries the destination only with an origin province", () => {
    expect(schedulesHref({ province: "กรุงเทพมหานคร", to: "ภูเก็ต" })).toBe(
      `/admin/schedules?province=${encodeURIComponent("กรุงเทพมหานคร")}&to=${encodeURIComponent("ภูเก็ต")}`,
    );
    expect(schedulesHref({ to: "ภูเก็ต" })).toBe("/admin/schedules");
    expect(schedulesHref({ view: "buses" })).toBe("/admin/schedules?view=buses");
  });
});
