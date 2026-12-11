import type { DateRange } from "../types";

export const dashboardKeys = {
  all: ["dashboard"] as const,
  summary: (r: DateRange) => [...dashboardKeys.all, "summary", r.from, r.to] as const,
  figures: () => [...dashboardKeys.all, "figures"] as const,
};
