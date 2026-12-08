import { NextIntlClientProvider } from "next-intl";
import type { ReactNode } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import messages from "../../../../messages/th.json";
import { HoldNotices, MineText } from "./hold-notices";

function render(node: ReactNode): string {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={messages}>
      {node}
    </NextIntlClientProvider>,
  );
}

describe("MineText", () => {
  it("names one leg's held seats as before", () => {
    const html = render(<MineText seatNosByLeg={[["2A", "2B"]]} time="09:59" />);
    expect(html).toContain("คุณจองที่นั่ง 2A, 2B ไว้แล้ว");
  });

  it("names a round trip's held seats per leg", () => {
    const html = render(
      <MineText
        seatNosByLeg={[
          ["2C", "2D"],
          ["2A", "2B"],
        ]}
        time="09:59"
      />,
    );
    expect(html).toContain("คุณจองที่นั่ง ขาไป 2C, 2D · ขากลับ 2A, 2B ไว้แล้ว");
    expect(html).toContain('<span role="timer" class="tabular-nums">09:59</span>');
  });
});

describe("HoldNotices", () => {
  it("shows a leg's field code instead of the generic validation text", () => {
    const html = render(
      <HoldNotices
        mine={null}
        failedSeats={[]}
        errorCode="VALIDATION_FAILED"
        fieldError={{ code: "SEAT_COUNT_MISMATCH", params: { expected: 2 } }}
      />,
    );
    expect(html).toContain(messages.fieldErrors.SEAT_COUNT_MISMATCH);
    expect(html).not.toContain(messages.errors.VALIDATION_FAILED);
  });

  it("keeps the generic text without a field code", () => {
    const html = render(<HoldNotices mine={null} failedSeats={[]} errorCode="VALIDATION_FAILED" />);
    expect(html).toContain(messages.errors.VALIDATION_FAILED);
  });
});
