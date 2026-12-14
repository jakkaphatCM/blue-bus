import { NextIntlClientProvider } from "next-intl";
import { type ReactNode } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import messages from "../../../../messages/th.json";
import { seatMap } from "../utils/test-fixtures";
import { TripDetails, TripInfoCard } from "./seat-page-parts";

const BOARDING_ADDRESS = "999 ถนนกำแพงเพชร 2 แขวงจตุจักร เขตจตุจักร";
const DROP_OFF_ADDRESS = "ถนนมหิดล ตำบลช้างคลาน อำเภอเมืองเชียงใหม่";

function render(node: ReactNode): string {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={messages} timeZone="Asia/Bangkok">
      {node}
    </NextIntlClientProvider>,
  );
}

describe("seat page trip cards", () => {
  it("lists both stops with their addresses in the desktop aside", () => {
    const html = render(<TripDetails map={seatMap()} />);
    expect(html).toContain(messages.common.stops.boarding);
    expect(html).toContain(messages.common.stops.dropOff);
    expect(html).toContain(BOARDING_ADDRESS);
    expect(html).toContain(DROP_OFF_ADDRESS);
  });

  it("shows only the boarding stop in the mobile card", () => {
    const html = render(<TripInfoCard map={seatMap()} />);
    expect(html).toContain(`หมอชิต 2 · ${BOARDING_ADDRESS}`);
    expect(html).not.toContain(`>${messages.common.stops.dropOff}<`);
    expect(html).not.toContain(DROP_OFF_ADDRESS);
  });
});
