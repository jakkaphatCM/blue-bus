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

  const IMAGES = [
    { id: "a", url: "http://localhost:9000/bluebus/buses/a.jpg" },
    { id: "b", url: "http://localhost:9000/bluebus/buses/b.jpg" },
  ];

  it("puts the gallery above the route title in the desktop aside", () => {
    const html = render(<TripDetails map={{ ...seatMap(), busImages: IMAGES }} />);
    const gallery = html.indexOf('data-gallery="large"');
    expect(gallery).toBeGreaterThan(-1);
    expect(gallery).toBeLessThan(html.indexOf("หมอชิต 2) →"));
  });

  it("puts the strip between the date line and the boarding stop in the mobile card", () => {
    const html = render(<TripInfoCard map={{ ...seatMap(), busImages: IMAGES }} />);
    const strip = html.indexOf('data-gallery="thumb"');
    expect(strip).toBeGreaterThan(html.indexOf("ที่นั่ง</span>"));
    expect(strip).toBeLessThan(html.indexOf(messages.common.stops.boarding));
  });

  it("adds no gallery when the bus has no images", () => {
    expect(render(<TripDetails map={seatMap()} />)).not.toContain("data-gallery");
    expect(render(<TripInfoCard map={seatMap()} />)).not.toContain("data-gallery");
  });
});
