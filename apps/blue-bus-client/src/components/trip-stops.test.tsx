import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import type { StationRef } from "@/types/trip";
import en from "../../messages/en.json";
import th from "../../messages/th.json";
import { TripStops, type TripStopsProps } from "./trip-stops";

const MOCHIT: StationRef = {
  id: "S1",
  nameTh: "หมอชิต 2",
  nameEn: "Mo Chit 2",
  province: "กรุงเทพมหานคร",
  provinceEn: null,
  address: "999 ถนนกำแพงเพชร 2 แขวงจตุจักร เขตจตุจักร",
};
const ARCADE: StationRef = {
  id: "S2",
  nameTh: "อาเขต",
  nameEn: null,
  province: "เชียงใหม่",
  provinceEn: null,
  address: "ถนนมหิดล ตำบลช้างคลาน อำเภอเมืองเชียงใหม่",
};

function render(props: Partial<TripStopsProps> & Pick<TripStopsProps, "variant">, locale = "th") {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale={locale} messages={locale === "en" ? en : th}>
      <TripStops origin={MOCHIT} destination={ARCADE} {...props} />
    </NextIntlClientProvider>,
  );
}

describe("TripStops both", () => {
  it("lists boarding and drop-off with each station's name and address", () => {
    const html = render({ variant: "both" });
    expect(html).toContain("ขึ้นรถ");
    expect(html).toContain("ลงรถ");
    expect(html).toContain("หมอชิต 2");
    expect(html).toContain(MOCHIT.address);
    expect(html).toContain("อาเขต");
    expect(html).toContain(ARCADE.address);
    expect(html.indexOf(MOCHIT.address)).toBeLessThan(html.indexOf(ARCADE.address));
  });

  it("uses English labels and the English station name, keeping the Thai address", () => {
    const html = render({ variant: "both" }, "en");
    expect(html).toContain("Boarding");
    expect(html).toContain("Drop-off");
    expect(html).toContain("Mo Chit 2");
    expect(html).not.toContain("หมอชิต 2");
    expect(html).toContain(MOCHIT.address);
    expect(html).toContain("อาเขต");
  });

  it("does not repeat the province, which the route line above already names", () => {
    expect(render({ variant: "both" })).not.toContain("กรุงเทพมหานคร");
  });

  it("joins name and address on one line when inline", () => {
    expect(render({ variant: "both", detail: "inline" })).toContain(`หมอชิต 2 · ${MOCHIT.address}`);
  });

  it("shows addresses only when the names are left out", () => {
    const html = render({ variant: "both", detail: "address" });
    expect(html).toContain(MOCHIT.address);
    expect(html).toContain(ARCADE.address);
    expect(html).not.toContain("หมอชิต 2<");
    expect(html).not.toContain("หมอชิต 2 ·");
  });
});

describe("TripStops boarding", () => {
  it("shows the boarding stop's name and address and leaves out the destination", () => {
    const html = render({ variant: "boarding" });
    expect(html).toContain("ขึ้นรถ");
    expect(html).toContain(`หมอชิต 2 · ${MOCHIT.address}`);
    expect(html).not.toContain("ลงรถ");
    expect(html).not.toContain("อาเขต");
    expect(html).not.toContain(ARCADE.address);
  });

  it("labels the stop in English", () => {
    const html = render({ variant: "boarding" }, "en");
    expect(html).toContain("Boarding");
    expect(html).toContain(`Mo Chit 2 · ${MOCHIT.address}`);
    expect(html).not.toContain("Drop-off");
  });
});

describe("TripStops columns", () => {
  it("labels the two columns as boarding and drop-off points", () => {
    const html = render({ variant: "columns" });
    expect(html).toContain("จุดขึ้นรถ");
    expect(html).toContain("จุดลงรถ");
    expect(html).toContain(MOCHIT.address);
    expect(html).toContain(ARCADE.address);
  });

  it("labels the columns in English", () => {
    const html = render({ variant: "columns" }, "en");
    expect(html).toContain("Boarding point");
    expect(html).toContain("Drop-off point");
    expect(html).toContain("Mo Chit 2");
  });
});

describe("TripStops without an address", () => {
  it("shows the name alone and no dangling separator", () => {
    const html = renderToStaticMarkup(
      <NextIntlClientProvider locale="th" messages={th}>
        <TripStops origin={{ ...MOCHIT, address: "" }} destination={ARCADE} variant="boarding" />
      </NextIntlClientProvider>,
    );
    expect(html).toContain("หมอชิต 2");
    expect(html).not.toContain("หมอชิต 2 ·");
  });
});
