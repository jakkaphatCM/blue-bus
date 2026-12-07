import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { DatePicker } from "./date-picker";

describe("DatePicker", () => {
  it("is a closed dialog trigger around the caller's content", () => {
    const out = renderToStaticMarkup(
      <DatePicker
        value="2026-12-07"
        today="2026-12-07"
        onChange={() => undefined}
        locale="th"
        labels={{ dialog: "เลือกวันที่", prevMonth: "ก่อน", nextMonth: "ถัด", today: "วันนี้" }}
        data-testid="d"
        triggerClassName="on-trigger"
      >
        <span>จ. 7 ธ.ค. 2569</span>
      </DatePicker>,
    );
    expect(out).toMatch(/<button[^>]*aria-haspopup="dialog"/);
    expect(out).toMatch(/<button[^>]*aria-expanded="false"/);
    expect(out).toMatch(/<button[^>]*data-testid="d"/);
    expect(out).toMatch(/<button[^>]*class="on-trigger"/);
    expect(out).toContain("<span>จ. 7 ธ.ค. 2569</span>");
    // The calendar is rendered only while open.
    expect(out).not.toContain('role="dialog"');
  });
});
